// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package clober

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

// IBookManagerBookKey is an auto generated low-level Go binding around an user-defined struct.
type IBookManagerBookKey struct {
	Base        common.Address
	UnitSize    uint64
	Quote       common.Address
	MakerPolicy *big.Int
	Hooks       common.Address
	TakerPolicy *big.Int
}

// IControllerCancelOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerCancelOrderParams struct {
	Id              *big.Int
	LeftQuoteAmount *big.Int
	HookData        []byte
}

// IControllerClaimOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerClaimOrderParams struct {
	Id       *big.Int
	HookData []byte
}

// IControllerERC20PermitParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerERC20PermitParams struct {
	Token        common.Address
	PermitAmount *big.Int
	Signature    IControllerPermitSignature
}

// IControllerERC721PermitParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerERC721PermitParams struct {
	TokenId   *big.Int
	Signature IControllerPermitSignature
}

// IControllerLimitOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerLimitOrderParams struct {
	TakeBookId   *big.Int
	MakeBookId   *big.Int
	LimitPrice   *big.Int
	Tick         *big.Int
	QuoteAmount  *big.Int
	TakeHookData []byte
	MakeHookData []byte
}

// IControllerMakeOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerMakeOrderParams struct {
	Id          *big.Int
	Tick        *big.Int
	QuoteAmount *big.Int
	HookData    []byte
}

// IControllerOpenBookParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerOpenBookParams struct {
	Key      IBookManagerBookKey
	HookData []byte
}

// IControllerPermitSignature is an auto generated low-level Go binding around an user-defined struct.
type IControllerPermitSignature struct {
	Deadline *big.Int
	V        uint8
	R        [32]byte
	S        [32]byte
}

// IControllerSpendOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerSpendOrderParams struct {
	Id             *big.Int
	LimitPrice     *big.Int
	BaseAmount     *big.Int
	MinQuoteAmount *big.Int
	HookData       []byte
}

// IControllerTakeOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IControllerTakeOrderParams struct {
	Id            *big.Int
	LimitPrice    *big.Int
	QuoteAmount   *big.Int
	MaxBaseAmount *big.Int
	HookData      []byte
}

// CloberV2ControllerMetaData contains all meta data concerning the CloberV2Controller contract.
var CloberV2ControllerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"bookManager_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ControllerSlippage\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Deadline\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC20TransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAccess\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAction\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPrice\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTick\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NativeTransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"bookManager\",\"outputs\":[{\"internalType\":\"contractIBookManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"OrderId\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"leftQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.CancelOrderParams[]\",\"name\":\"orderParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC721PermitParams[]\",\"name\":\"permitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"cancel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"OrderId\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.ClaimOrderParams[]\",\"name\":\"orderParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC721PermitParams[]\",\"name\":\"permitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumIController.Action[]\",\"name\":\"actionList\",\"type\":\"uint8[]\"},{\"internalType\":\"bytes[]\",\"name\":\"paramsDataList\",\"type\":\"bytes[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"permitAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC20PermitParams[]\",\"name\":\"erc20PermitParamsList\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC721PermitParams[]\",\"name\":\"erc721PermitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"execute\",\"outputs\":[{\"internalType\":\"OrderId[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"}],\"name\":\"fromPrice\",\"outputs\":[{\"internalType\":\"Tick\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"getDepth\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"}],\"name\":\"getHighestPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"OrderId\",\"name\":\"orderId\",\"type\":\"uint256\"}],\"name\":\"getOrder\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"openAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"claimableAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"BookId\",\"name\":\"takeBookId\",\"type\":\"uint192\"},{\"internalType\":\"BookId\",\"name\":\"makeBookId\",\"type\":\"uint192\"},{\"internalType\":\"uint256\",\"name\":\"limitPrice\",\"type\":\"uint256\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"takeHookData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"makeHookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.LimitOrderParams[]\",\"name\":\"orderParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"permitAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC20PermitParams[]\",\"name\":\"permitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"limit\",\"outputs\":[{\"internalType\":\"OrderId[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"lockAcquired\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.MakeOrderParams[]\",\"name\":\"orderParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"permitAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC20PermitParams[]\",\"name\":\"permitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"make\",\"outputs\":[{\"internalType\":\"OrderId[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"}],\"internalType\":\"structIBookManager.BookKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.OpenBookParams[]\",\"name\":\"openBookParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"open\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"uint256\",\"name\":\"limitPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.SpendOrderParams[]\",\"name\":\"orderParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"permitAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC20PermitParams[]\",\"name\":\"permitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"spend\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"uint256\",\"name\":\"limitPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.TakeOrderParams[]\",\"name\":\"orderParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensToSettle\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"permitAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIController.PermitSignature\",\"name\":\"signature\",\"type\":\"tuple\"}],\"internalType\":\"structIController.ERC20PermitParams[]\",\"name\":\"permitParamsList\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"take\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"toPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// CloberV2ControllerABI is the input ABI used to generate the binding from.
// Deprecated: Use CloberV2ControllerMetaData.ABI instead.
var CloberV2ControllerABI = CloberV2ControllerMetaData.ABI

// CloberV2Controller is an auto generated Go binding around an Ethereum contract.
type CloberV2Controller struct {
	CloberV2ControllerCaller     // Read-only binding to the contract
	CloberV2ControllerTransactor // Write-only binding to the contract
	CloberV2ControllerFilterer   // Log filterer for contract events
}

// CloberV2ControllerCaller is an auto generated read-only Go binding around an Ethereum contract.
type CloberV2ControllerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2ControllerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CloberV2ControllerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2ControllerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CloberV2ControllerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2ControllerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CloberV2ControllerSession struct {
	Contract     *CloberV2Controller // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// CloberV2ControllerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CloberV2ControllerCallerSession struct {
	Contract *CloberV2ControllerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// CloberV2ControllerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CloberV2ControllerTransactorSession struct {
	Contract     *CloberV2ControllerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// CloberV2ControllerRaw is an auto generated low-level Go binding around an Ethereum contract.
type CloberV2ControllerRaw struct {
	Contract *CloberV2Controller // Generic contract binding to access the raw methods on
}

// CloberV2ControllerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CloberV2ControllerCallerRaw struct {
	Contract *CloberV2ControllerCaller // Generic read-only contract binding to access the raw methods on
}

// CloberV2ControllerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CloberV2ControllerTransactorRaw struct {
	Contract *CloberV2ControllerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCloberV2Controller creates a new instance of CloberV2Controller, bound to a specific deployed contract.
func NewCloberV2Controller(address common.Address, backend bind.ContractBackend) (*CloberV2Controller, error) {
	contract, err := bindCloberV2Controller(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CloberV2Controller{CloberV2ControllerCaller: CloberV2ControllerCaller{contract: contract}, CloberV2ControllerTransactor: CloberV2ControllerTransactor{contract: contract}, CloberV2ControllerFilterer: CloberV2ControllerFilterer{contract: contract}}, nil
}

// NewCloberV2ControllerCaller creates a new read-only instance of CloberV2Controller, bound to a specific deployed contract.
func NewCloberV2ControllerCaller(address common.Address, caller bind.ContractCaller) (*CloberV2ControllerCaller, error) {
	contract, err := bindCloberV2Controller(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CloberV2ControllerCaller{contract: contract}, nil
}

// NewCloberV2ControllerTransactor creates a new write-only instance of CloberV2Controller, bound to a specific deployed contract.
func NewCloberV2ControllerTransactor(address common.Address, transactor bind.ContractTransactor) (*CloberV2ControllerTransactor, error) {
	contract, err := bindCloberV2Controller(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CloberV2ControllerTransactor{contract: contract}, nil
}

// NewCloberV2ControllerFilterer creates a new log filterer instance of CloberV2Controller, bound to a specific deployed contract.
func NewCloberV2ControllerFilterer(address common.Address, filterer bind.ContractFilterer) (*CloberV2ControllerFilterer, error) {
	contract, err := bindCloberV2Controller(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CloberV2ControllerFilterer{contract: contract}, nil
}

// bindCloberV2Controller binds a generic wrapper to an already deployed contract.
func bindCloberV2Controller(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CloberV2ControllerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CloberV2Controller *CloberV2ControllerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CloberV2Controller.Contract.CloberV2ControllerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CloberV2Controller *CloberV2ControllerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.CloberV2ControllerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CloberV2Controller *CloberV2ControllerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.CloberV2ControllerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CloberV2Controller *CloberV2ControllerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CloberV2Controller.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CloberV2Controller *CloberV2ControllerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CloberV2Controller *CloberV2ControllerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.contract.Transact(opts, method, params...)
}

// BookManager is a free data retrieval call binding the contract method 0x3f322bc9.
//
// Solidity: function bookManager() view returns(address)
func (_CloberV2Controller *CloberV2ControllerCaller) BookManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CloberV2Controller.contract.Call(opts, &out, "bookManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BookManager is a free data retrieval call binding the contract method 0x3f322bc9.
//
// Solidity: function bookManager() view returns(address)
func (_CloberV2Controller *CloberV2ControllerSession) BookManager() (common.Address, error) {
	return _CloberV2Controller.Contract.BookManager(&_CloberV2Controller.CallOpts)
}

// BookManager is a free data retrieval call binding the contract method 0x3f322bc9.
//
// Solidity: function bookManager() view returns(address)
func (_CloberV2Controller *CloberV2ControllerCallerSession) BookManager() (common.Address, error) {
	return _CloberV2Controller.Contract.BookManager(&_CloberV2Controller.CallOpts)
}

// FromPrice is a free data retrieval call binding the contract method 0x483f9f2f.
//
// Solidity: function fromPrice(uint256 price) pure returns(int24)
func (_CloberV2Controller *CloberV2ControllerCaller) FromPrice(opts *bind.CallOpts, price *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2Controller.contract.Call(opts, &out, "fromPrice", price)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FromPrice is a free data retrieval call binding the contract method 0x483f9f2f.
//
// Solidity: function fromPrice(uint256 price) pure returns(int24)
func (_CloberV2Controller *CloberV2ControllerSession) FromPrice(price *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.FromPrice(&_CloberV2Controller.CallOpts, price)
}

// FromPrice is a free data retrieval call binding the contract method 0x483f9f2f.
//
// Solidity: function fromPrice(uint256 price) pure returns(int24)
func (_CloberV2Controller *CloberV2ControllerCallerSession) FromPrice(price *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.FromPrice(&_CloberV2Controller.CallOpts, price)
}

// GetDepth is a free data retrieval call binding the contract method 0x41a8bb88.
//
// Solidity: function getDepth(uint192 id, int24 tick) view returns(uint256)
func (_CloberV2Controller *CloberV2ControllerCaller) GetDepth(opts *bind.CallOpts, id *big.Int, tick *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2Controller.contract.Call(opts, &out, "getDepth", id, tick)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetDepth is a free data retrieval call binding the contract method 0x41a8bb88.
//
// Solidity: function getDepth(uint192 id, int24 tick) view returns(uint256)
func (_CloberV2Controller *CloberV2ControllerSession) GetDepth(id *big.Int, tick *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.GetDepth(&_CloberV2Controller.CallOpts, id, tick)
}

// GetDepth is a free data retrieval call binding the contract method 0x41a8bb88.
//
// Solidity: function getDepth(uint192 id, int24 tick) view returns(uint256)
func (_CloberV2Controller *CloberV2ControllerCallerSession) GetDepth(id *big.Int, tick *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.GetDepth(&_CloberV2Controller.CallOpts, id, tick)
}

// GetHighestPrice is a free data retrieval call binding the contract method 0x1ae45a12.
//
// Solidity: function getHighestPrice(uint192 id) view returns(uint256)
func (_CloberV2Controller *CloberV2ControllerCaller) GetHighestPrice(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2Controller.contract.Call(opts, &out, "getHighestPrice", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetHighestPrice is a free data retrieval call binding the contract method 0x1ae45a12.
//
// Solidity: function getHighestPrice(uint192 id) view returns(uint256)
func (_CloberV2Controller *CloberV2ControllerSession) GetHighestPrice(id *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.GetHighestPrice(&_CloberV2Controller.CallOpts, id)
}

// GetHighestPrice is a free data retrieval call binding the contract method 0x1ae45a12.
//
// Solidity: function getHighestPrice(uint192 id) view returns(uint256)
func (_CloberV2Controller *CloberV2ControllerCallerSession) GetHighestPrice(id *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.GetHighestPrice(&_CloberV2Controller.CallOpts, id)
}

// GetOrder is a free data retrieval call binding the contract method 0xd09ef241.
//
// Solidity: function getOrder(uint256 orderId) view returns(address provider, uint256 price, uint256 openAmount, uint256 claimableAmount)
func (_CloberV2Controller *CloberV2ControllerCaller) GetOrder(opts *bind.CallOpts, orderId *big.Int) (struct {
	Provider        common.Address
	Price           *big.Int
	OpenAmount      *big.Int
	ClaimableAmount *big.Int
}, error) {
	var out []interface{}
	err := _CloberV2Controller.contract.Call(opts, &out, "getOrder", orderId)

	outstruct := new(struct {
		Provider        common.Address
		Price           *big.Int
		OpenAmount      *big.Int
		ClaimableAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Provider = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Price = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.OpenAmount = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ClaimableAmount = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetOrder is a free data retrieval call binding the contract method 0xd09ef241.
//
// Solidity: function getOrder(uint256 orderId) view returns(address provider, uint256 price, uint256 openAmount, uint256 claimableAmount)
func (_CloberV2Controller *CloberV2ControllerSession) GetOrder(orderId *big.Int) (struct {
	Provider        common.Address
	Price           *big.Int
	OpenAmount      *big.Int
	ClaimableAmount *big.Int
}, error) {
	return _CloberV2Controller.Contract.GetOrder(&_CloberV2Controller.CallOpts, orderId)
}

// GetOrder is a free data retrieval call binding the contract method 0xd09ef241.
//
// Solidity: function getOrder(uint256 orderId) view returns(address provider, uint256 price, uint256 openAmount, uint256 claimableAmount)
func (_CloberV2Controller *CloberV2ControllerCallerSession) GetOrder(orderId *big.Int) (struct {
	Provider        common.Address
	Price           *big.Int
	OpenAmount      *big.Int
	ClaimableAmount *big.Int
}, error) {
	return _CloberV2Controller.Contract.GetOrder(&_CloberV2Controller.CallOpts, orderId)
}

// ToPrice is a free data retrieval call binding the contract method 0x50835858.
//
// Solidity: function toPrice(int24 tick) pure returns(uint256)
func (_CloberV2Controller *CloberV2ControllerCaller) ToPrice(opts *bind.CallOpts, tick *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2Controller.contract.Call(opts, &out, "toPrice", tick)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ToPrice is a free data retrieval call binding the contract method 0x50835858.
//
// Solidity: function toPrice(int24 tick) pure returns(uint256)
func (_CloberV2Controller *CloberV2ControllerSession) ToPrice(tick *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.ToPrice(&_CloberV2Controller.CallOpts, tick)
}

// ToPrice is a free data retrieval call binding the contract method 0x50835858.
//
// Solidity: function toPrice(int24 tick) pure returns(uint256)
func (_CloberV2Controller *CloberV2ControllerCallerSession) ToPrice(tick *big.Int) (*big.Int, error) {
	return _CloberV2Controller.Contract.ToPrice(&_CloberV2Controller.CallOpts, tick)
}

// Cancel is a paid mutator transaction binding the contract method 0xa04c796b.
//
// Solidity: function cancel((uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerTransactor) Cancel(opts *bind.TransactOpts, orderParamsList []IControllerCancelOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "cancel", orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Cancel is a paid mutator transaction binding the contract method 0xa04c796b.
//
// Solidity: function cancel((uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerSession) Cancel(orderParamsList []IControllerCancelOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Cancel(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Cancel is a paid mutator transaction binding the contract method 0xa04c796b.
//
// Solidity: function cancel((uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Cancel(orderParamsList []IControllerCancelOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Cancel(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Claim is a paid mutator transaction binding the contract method 0x8feb85b7.
//
// Solidity: function claim((uint256,bytes)[] orderParamsList, address[] tokensToSettle, (uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerTransactor) Claim(opts *bind.TransactOpts, orderParamsList []IControllerClaimOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "claim", orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Claim is a paid mutator transaction binding the contract method 0x8feb85b7.
//
// Solidity: function claim((uint256,bytes)[] orderParamsList, address[] tokensToSettle, (uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerSession) Claim(orderParamsList []IControllerClaimOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Claim(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Claim is a paid mutator transaction binding the contract method 0x8feb85b7.
//
// Solidity: function claim((uint256,bytes)[] orderParamsList, address[] tokensToSettle, (uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Claim(orderParamsList []IControllerClaimOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Claim(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Execute is a paid mutator transaction binding the contract method 0x7658ab05.
//
// Solidity: function execute(uint8[] actionList, bytes[] paramsDataList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] erc20PermitParamsList, (uint256,(uint256,uint8,bytes32,bytes32))[] erc721PermitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerTransactor) Execute(opts *bind.TransactOpts, actionList []uint8, paramsDataList [][]byte, tokensToSettle []common.Address, erc20PermitParamsList []IControllerERC20PermitParams, erc721PermitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "execute", actionList, paramsDataList, tokensToSettle, erc20PermitParamsList, erc721PermitParamsList, deadline)
}

// Execute is a paid mutator transaction binding the contract method 0x7658ab05.
//
// Solidity: function execute(uint8[] actionList, bytes[] paramsDataList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] erc20PermitParamsList, (uint256,(uint256,uint8,bytes32,bytes32))[] erc721PermitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerSession) Execute(actionList []uint8, paramsDataList [][]byte, tokensToSettle []common.Address, erc20PermitParamsList []IControllerERC20PermitParams, erc721PermitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Execute(&_CloberV2Controller.TransactOpts, actionList, paramsDataList, tokensToSettle, erc20PermitParamsList, erc721PermitParamsList, deadline)
}

// Execute is a paid mutator transaction binding the contract method 0x7658ab05.
//
// Solidity: function execute(uint8[] actionList, bytes[] paramsDataList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] erc20PermitParamsList, (uint256,(uint256,uint8,bytes32,bytes32))[] erc721PermitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Execute(actionList []uint8, paramsDataList [][]byte, tokensToSettle []common.Address, erc20PermitParamsList []IControllerERC20PermitParams, erc721PermitParamsList []IControllerERC721PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Execute(&_CloberV2Controller.TransactOpts, actionList, paramsDataList, tokensToSettle, erc20PermitParamsList, erc721PermitParamsList, deadline)
}

// Limit is a paid mutator transaction binding the contract method 0xfe815746.
//
// Solidity: function limit((uint192,uint192,uint256,int24,uint256,bytes,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerTransactor) Limit(opts *bind.TransactOpts, orderParamsList []IControllerLimitOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "limit", orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Limit is a paid mutator transaction binding the contract method 0xfe815746.
//
// Solidity: function limit((uint192,uint192,uint256,int24,uint256,bytes,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerSession) Limit(orderParamsList []IControllerLimitOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Limit(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Limit is a paid mutator transaction binding the contract method 0xfe815746.
//
// Solidity: function limit((uint192,uint192,uint256,int24,uint256,bytes,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Limit(orderParamsList []IControllerLimitOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Limit(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// LockAcquired is a paid mutator transaction binding the contract method 0x15c7afb4.
//
// Solidity: function lockAcquired(address sender, bytes data) returns(bytes returnData)
func (_CloberV2Controller *CloberV2ControllerTransactor) LockAcquired(opts *bind.TransactOpts, sender common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "lockAcquired", sender, data)
}

// LockAcquired is a paid mutator transaction binding the contract method 0x15c7afb4.
//
// Solidity: function lockAcquired(address sender, bytes data) returns(bytes returnData)
func (_CloberV2Controller *CloberV2ControllerSession) LockAcquired(sender common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.LockAcquired(&_CloberV2Controller.TransactOpts, sender, data)
}

// LockAcquired is a paid mutator transaction binding the contract method 0x15c7afb4.
//
// Solidity: function lockAcquired(address sender, bytes data) returns(bytes returnData)
func (_CloberV2Controller *CloberV2ControllerTransactorSession) LockAcquired(sender common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.LockAcquired(&_CloberV2Controller.TransactOpts, sender, data)
}

// Make is a paid mutator transaction binding the contract method 0x7d773110.
//
// Solidity: function make((uint192,int24,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerTransactor) Make(opts *bind.TransactOpts, orderParamsList []IControllerMakeOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "make", orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Make is a paid mutator transaction binding the contract method 0x7d773110.
//
// Solidity: function make((uint192,int24,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerSession) Make(orderParamsList []IControllerMakeOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Make(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Make is a paid mutator transaction binding the contract method 0x7d773110.
//
// Solidity: function make((uint192,int24,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns(uint256[] ids)
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Make(orderParamsList []IControllerMakeOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Make(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Open is a paid mutator transaction binding the contract method 0xa183a104.
//
// Solidity: function open(((address,uint64,address,uint24,address,uint24),bytes)[] openBookParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerTransactor) Open(opts *bind.TransactOpts, openBookParamsList []IControllerOpenBookParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "open", openBookParamsList, deadline)
}

// Open is a paid mutator transaction binding the contract method 0xa183a104.
//
// Solidity: function open(((address,uint64,address,uint24,address,uint24),bytes)[] openBookParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerSession) Open(openBookParamsList []IControllerOpenBookParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Open(&_CloberV2Controller.TransactOpts, openBookParamsList, deadline)
}

// Open is a paid mutator transaction binding the contract method 0xa183a104.
//
// Solidity: function open(((address,uint64,address,uint24,address,uint24),bytes)[] openBookParamsList, uint64 deadline) returns()
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Open(openBookParamsList []IControllerOpenBookParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Open(&_CloberV2Controller.TransactOpts, openBookParamsList, deadline)
}

// Spend is a paid mutator transaction binding the contract method 0xc0e8e89a.
//
// Solidity: function spend((uint192,uint256,uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns()
func (_CloberV2Controller *CloberV2ControllerTransactor) Spend(opts *bind.TransactOpts, orderParamsList []IControllerSpendOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "spend", orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Spend is a paid mutator transaction binding the contract method 0xc0e8e89a.
//
// Solidity: function spend((uint192,uint256,uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns()
func (_CloberV2Controller *CloberV2ControllerSession) Spend(orderParamsList []IControllerSpendOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Spend(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Spend is a paid mutator transaction binding the contract method 0xc0e8e89a.
//
// Solidity: function spend((uint192,uint256,uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns()
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Spend(orderParamsList []IControllerSpendOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Spend(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Take is a paid mutator transaction binding the contract method 0x09ae2c13.
//
// Solidity: function take((uint192,uint256,uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns()
func (_CloberV2Controller *CloberV2ControllerTransactor) Take(opts *bind.TransactOpts, orderParamsList []IControllerTakeOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.contract.Transact(opts, "take", orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Take is a paid mutator transaction binding the contract method 0x09ae2c13.
//
// Solidity: function take((uint192,uint256,uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns()
func (_CloberV2Controller *CloberV2ControllerSession) Take(orderParamsList []IControllerTakeOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Take(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Take is a paid mutator transaction binding the contract method 0x09ae2c13.
//
// Solidity: function take((uint192,uint256,uint256,uint256,bytes)[] orderParamsList, address[] tokensToSettle, (address,uint256,(uint256,uint8,bytes32,bytes32))[] permitParamsList, uint64 deadline) payable returns()
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Take(orderParamsList []IControllerTakeOrderParams, tokensToSettle []common.Address, permitParamsList []IControllerERC20PermitParams, deadline uint64) (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Take(&_CloberV2Controller.TransactOpts, orderParamsList, tokensToSettle, permitParamsList, deadline)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2Controller *CloberV2ControllerTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2Controller.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2Controller *CloberV2ControllerSession) Receive() (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Receive(&_CloberV2Controller.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2Controller *CloberV2ControllerTransactorSession) Receive() (*types.Transaction, error) {
	return _CloberV2Controller.Contract.Receive(&_CloberV2Controller.TransactOpts)
}
