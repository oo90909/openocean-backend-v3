// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bebop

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

// OrderAggregate is an auto generated low-level Go binding around an user-defined struct.
type OrderAggregate struct {
	Expiry         *big.Int
	TakerAddress   common.Address
	MakerAddresses []common.Address
	MakerNonces    []*big.Int
	TakerTokens    [][]common.Address
	MakerTokens    [][]common.Address
	TakerAmounts   [][]*big.Int
	MakerAmounts   [][]*big.Int
	Receiver       common.Address
	Commands       []byte
	Flags          *big.Int
}

// OrderMulti is an auto generated low-level Go binding around an user-defined struct.
type OrderMulti struct {
	Expiry       *big.Int
	TakerAddress common.Address
	MakerAddress common.Address
	MakerNonce   *big.Int
	TakerTokens  []common.Address
	MakerTokens  []common.Address
	TakerAmounts []*big.Int
	MakerAmounts []*big.Int
	Receiver     common.Address
	Commands     []byte
	Flags        *big.Int
}

// OrderSingle is an auto generated low-level Go binding around an user-defined struct.
type OrderSingle struct {
	Expiry         *big.Int
	TakerAddress   common.Address
	MakerAddress   common.Address
	MakerNonce     *big.Int
	TakerToken     common.Address
	MakerToken     common.Address
	TakerAmount    *big.Int
	MakerAmount    *big.Int
	Receiver       common.Address
	PackedCommands *big.Int
	Flags          *big.Int
}

// SignatureMakerSignature is an auto generated low-level Go binding around an user-defined struct.
type SignatureMakerSignature struct {
	SignatureBytes []byte
	Flags          *big.Int
}

// SignatureMultiTokensPermit2Signature is an auto generated low-level Go binding around an user-defined struct.
type SignatureMultiTokensPermit2Signature struct {
	SignatureBytes []byte
	Deadline       *big.Int
	Nonces         []*big.Int
}

// SignaturePermit2Signature is an auto generated low-level Go binding around an user-defined struct.
type SignaturePermit2Signature struct {
	SignatureBytes []byte
	Deadline       *big.Int
	Nonce          *big.Int
}

// SignaturePermitSignature is an auto generated low-level Go binding around an user-defined struct.
type SignaturePermitSignature struct {
	SignatureBytes []byte
	Deadline       *big.Int
}

// TransferOldMultiQuote is an auto generated low-level Go binding around an user-defined struct.
type TransferOldMultiQuote struct {
	UseOldAmount bool
	MakerAmounts []*big.Int
	MakerNonce   *big.Int
}

// TransferOldSingleQuote is an auto generated low-level Go binding around an user-defined struct.
type TransferOldSingleQuote struct {
	UseOldAmount bool
	MakerAmount  *big.Int
	MakerNonce   *big.Int
}

// BebopSettlementMetaData contains all meta data concerning the BebopSettlement contract.
var BebopSettlementMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address[]\",\"name\":\"taker_tokens\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"maker_tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"taker_amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"maker_amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"commands\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Multi\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"useOldAmount\",\"type\":\"bool\"},{\"internalType\":\"uint256[]\",\"name\":\"makerAmounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"makerNonce\",\"type\":\"uint256\"}],\"internalType\":\"structTransfer.OldMultiQuote\",\"name\":\"takerQuoteInfo\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"takerSignature\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint48\",\"name\":\"deadline\",\"type\":\"uint48\"},{\"internalType\":\"uint48[]\",\"name\":\"nonces\",\"type\":\"uint48[]\"}],\"internalType\":\"structSignature.MultiTokensPermit2Signature\",\"name\":\"infoPermit2\",\"type\":\"tuple\"}],\"name\":\"settleMultiAndSignPermit2\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"taker_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maker_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"packed_commands\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Single\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"useOldAmount\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"makerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"makerNonce\",\"type\":\"uint256\"}],\"internalType\":\"structTransfer.OldSingleQuote\",\"name\":\"takerQuoteInfo\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"takerSignature\",\"type\":\"bytes\"}],\"name\":\"settleSingle\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"taker_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maker_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"packed_commands\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Single\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"useOldAmount\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"makerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"makerNonce\",\"type\":\"uint256\"}],\"internalType\":\"structTransfer.OldSingleQuote\",\"name\":\"takerQuoteInfo\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"takerSignature\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.PermitSignature\",\"name\":\"takerPermitSignature\",\"type\":\"tuple\"}],\"name\":\"settleSingleAndSignPermit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"taker_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maker_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"packed_commands\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Single\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"useOldAmount\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"makerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"makerNonce\",\"type\":\"uint256\"}],\"internalType\":\"structTransfer.OldSingleQuote\",\"name\":\"takerQuoteInfo\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"takerSignature\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint48\",\"name\":\"deadline\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"nonce\",\"type\":\"uint48\"}],\"internalType\":\"structSignature.Permit2Signature\",\"name\":\"takerPermit2Signature\",\"type\":\"tuple\"}],\"name\":\"settleSingleAndSignPermit2\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"maker_addresses\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"maker_nonces\",\"type\":\"uint256[]\"},{\"internalType\":\"address[][]\",\"name\":\"taker_tokens\",\"type\":\"address[][]\"},{\"internalType\":\"address[][]\",\"name\":\"maker_tokens\",\"type\":\"address[][]\"},{\"internalType\":\"uint256[][]\",\"name\":\"taker_amounts\",\"type\":\"uint256[][]\"},{\"internalType\":\"uint256[][]\",\"name\":\"maker_amounts\",\"type\":\"uint256[][]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"commands\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Aggregate\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature[]\",\"name\":\"makersSignatures\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"}],\"name\":\"swapAggregate\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address[]\",\"name\":\"taker_tokens\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"maker_tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"taker_amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"maker_amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"commands\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Multi\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"}],\"name\":\"swapMulti\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"taker_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maker_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"packed_commands\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Single\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"filledTakerAmount\",\"type\":\"uint256\"}],\"name\":\"swapSingle\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_address\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_address\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maker_nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"taker_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"taker_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maker_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"packed_commands\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structOrder.Single\",\"name\":\"order\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signatureBytes\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"internalType\":\"structSignature.MakerSignature\",\"name\":\"makerSignature\",\"type\":\"tuple\"}],\"name\":\"swapSingleFromContract\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// BebopSettlementABI is the input ABI used to generate the binding from.
// Deprecated: Use BebopSettlementMetaData.ABI instead.
var BebopSettlementABI = BebopSettlementMetaData.ABI

// BebopSettlement is an auto generated Go binding around an Ethereum contract.
type BebopSettlement struct {
	BebopSettlementCaller     // Read-only binding to the contract
	BebopSettlementTransactor // Write-only binding to the contract
	BebopSettlementFilterer   // Log filterer for contract events
}

// BebopSettlementCaller is an auto generated read-only Go binding around an Ethereum contract.
type BebopSettlementCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BebopSettlementTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BebopSettlementTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BebopSettlementFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BebopSettlementFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BebopSettlementSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BebopSettlementSession struct {
	Contract     *BebopSettlement  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BebopSettlementCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BebopSettlementCallerSession struct {
	Contract *BebopSettlementCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// BebopSettlementTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BebopSettlementTransactorSession struct {
	Contract     *BebopSettlementTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// BebopSettlementRaw is an auto generated low-level Go binding around an Ethereum contract.
type BebopSettlementRaw struct {
	Contract *BebopSettlement // Generic contract binding to access the raw methods on
}

// BebopSettlementCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BebopSettlementCallerRaw struct {
	Contract *BebopSettlementCaller // Generic read-only contract binding to access the raw methods on
}

// BebopSettlementTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BebopSettlementTransactorRaw struct {
	Contract *BebopSettlementTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBebopSettlement creates a new instance of BebopSettlement, bound to a specific deployed contract.
func NewBebopSettlement(address common.Address, backend bind.ContractBackend) (*BebopSettlement, error) {
	contract, err := bindBebopSettlement(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BebopSettlement{BebopSettlementCaller: BebopSettlementCaller{contract: contract}, BebopSettlementTransactor: BebopSettlementTransactor{contract: contract}, BebopSettlementFilterer: BebopSettlementFilterer{contract: contract}}, nil
}

// NewBebopSettlementCaller creates a new read-only instance of BebopSettlement, bound to a specific deployed contract.
func NewBebopSettlementCaller(address common.Address, caller bind.ContractCaller) (*BebopSettlementCaller, error) {
	contract, err := bindBebopSettlement(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BebopSettlementCaller{contract: contract}, nil
}

// NewBebopSettlementTransactor creates a new write-only instance of BebopSettlement, bound to a specific deployed contract.
func NewBebopSettlementTransactor(address common.Address, transactor bind.ContractTransactor) (*BebopSettlementTransactor, error) {
	contract, err := bindBebopSettlement(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BebopSettlementTransactor{contract: contract}, nil
}

// NewBebopSettlementFilterer creates a new log filterer instance of BebopSettlement, bound to a specific deployed contract.
func NewBebopSettlementFilterer(address common.Address, filterer bind.ContractFilterer) (*BebopSettlementFilterer, error) {
	contract, err := bindBebopSettlement(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BebopSettlementFilterer{contract: contract}, nil
}

// bindBebopSettlement binds a generic wrapper to an already deployed contract.
func bindBebopSettlement(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BebopSettlementMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BebopSettlement *BebopSettlementRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BebopSettlement.Contract.BebopSettlementCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BebopSettlement *BebopSettlementRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BebopSettlement.Contract.BebopSettlementTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BebopSettlement *BebopSettlementRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BebopSettlement.Contract.BebopSettlementTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BebopSettlement *BebopSettlementCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BebopSettlement.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BebopSettlement *BebopSettlementTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BebopSettlement.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BebopSettlement *BebopSettlementTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BebopSettlement.Contract.contract.Transact(opts, method, params...)
}

// SettleMultiAndSignPermit2 is a paid mutator transaction binding the contract method 0x66a65e41.
//
// Solidity: function settleMultiAndSignPermit2((uint256,address,address,uint256,address[],address[],uint256[],uint256[],address,bytes,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256[],uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint48,uint48[]) infoPermit2) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SettleMultiAndSignPermit2(opts *bind.TransactOpts, order OrderMulti, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldMultiQuote, takerSignature []byte, infoPermit2 SignatureMultiTokensPermit2Signature) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "settleMultiAndSignPermit2", order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, infoPermit2)
}

// SettleMultiAndSignPermit2 is a paid mutator transaction binding the contract method 0x66a65e41.
//
// Solidity: function settleMultiAndSignPermit2((uint256,address,address,uint256,address[],address[],uint256[],uint256[],address,bytes,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256[],uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint48,uint48[]) infoPermit2) payable returns()
func (_BebopSettlement *BebopSettlementSession) SettleMultiAndSignPermit2(order OrderMulti, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldMultiQuote, takerSignature []byte, infoPermit2 SignatureMultiTokensPermit2Signature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleMultiAndSignPermit2(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, infoPermit2)
}

// SettleMultiAndSignPermit2 is a paid mutator transaction binding the contract method 0x66a65e41.
//
// Solidity: function settleMultiAndSignPermit2((uint256,address,address,uint256,address[],address[],uint256[],uint256[],address,bytes,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256[],uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint48,uint48[]) infoPermit2) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SettleMultiAndSignPermit2(order OrderMulti, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldMultiQuote, takerSignature []byte, infoPermit2 SignatureMultiTokensPermit2Signature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleMultiAndSignPermit2(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, infoPermit2)
}

// SettleSingle is a paid mutator transaction binding the contract method 0x1a499026.
//
// Solidity: function settleSingle((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SettleSingle(opts *bind.TransactOpts, order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "settleSingle", order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature)
}

// SettleSingle is a paid mutator transaction binding the contract method 0x1a499026.
//
// Solidity: function settleSingle((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature) payable returns()
func (_BebopSettlement *BebopSettlementSession) SettleSingle(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleSingle(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature)
}

// SettleSingle is a paid mutator transaction binding the contract method 0x1a499026.
//
// Solidity: function settleSingle((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SettleSingle(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleSingle(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature)
}

// SettleSingleAndSignPermit is a paid mutator transaction binding the contract method 0xef7d27ad.
//
// Solidity: function settleSingleAndSignPermit((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint256) takerPermitSignature) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SettleSingleAndSignPermit(opts *bind.TransactOpts, order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte, takerPermitSignature SignaturePermitSignature) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "settleSingleAndSignPermit", order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, takerPermitSignature)
}

// SettleSingleAndSignPermit is a paid mutator transaction binding the contract method 0xef7d27ad.
//
// Solidity: function settleSingleAndSignPermit((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint256) takerPermitSignature) payable returns()
func (_BebopSettlement *BebopSettlementSession) SettleSingleAndSignPermit(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte, takerPermitSignature SignaturePermitSignature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleSingleAndSignPermit(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, takerPermitSignature)
}

// SettleSingleAndSignPermit is a paid mutator transaction binding the contract method 0xef7d27ad.
//
// Solidity: function settleSingleAndSignPermit((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint256) takerPermitSignature) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SettleSingleAndSignPermit(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte, takerPermitSignature SignaturePermitSignature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleSingleAndSignPermit(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, takerPermitSignature)
}

// SettleSingleAndSignPermit2 is a paid mutator transaction binding the contract method 0x38ec0211.
//
// Solidity: function settleSingleAndSignPermit2((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint48,uint48) takerPermit2Signature) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SettleSingleAndSignPermit2(opts *bind.TransactOpts, order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte, takerPermit2Signature SignaturePermit2Signature) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "settleSingleAndSignPermit2", order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, takerPermit2Signature)
}

// SettleSingleAndSignPermit2 is a paid mutator transaction binding the contract method 0x38ec0211.
//
// Solidity: function settleSingleAndSignPermit2((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint48,uint48) takerPermit2Signature) payable returns()
func (_BebopSettlement *BebopSettlementSession) SettleSingleAndSignPermit2(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte, takerPermit2Signature SignaturePermit2Signature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleSingleAndSignPermit2(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, takerPermit2Signature)
}

// SettleSingleAndSignPermit2 is a paid mutator transaction binding the contract method 0x38ec0211.
//
// Solidity: function settleSingleAndSignPermit2((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount, (bool,uint256,uint256) takerQuoteInfo, bytes takerSignature, (bytes,uint48,uint48) takerPermit2Signature) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SettleSingleAndSignPermit2(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int, takerQuoteInfo TransferOldSingleQuote, takerSignature []byte, takerPermit2Signature SignaturePermit2Signature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SettleSingleAndSignPermit2(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount, takerQuoteInfo, takerSignature, takerPermit2Signature)
}

// SwapAggregate is a paid mutator transaction binding the contract method 0xa2f74893.
//
// Solidity: function swapAggregate((uint256,address,address[],uint256[],address[][],address[][],uint256[][],uint256[][],address,bytes,uint256) order, (bytes,uint256)[] makersSignatures, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SwapAggregate(opts *bind.TransactOpts, order OrderAggregate, makersSignatures []SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "swapAggregate", order, makersSignatures, filledTakerAmount)
}

// SwapAggregate is a paid mutator transaction binding the contract method 0xa2f74893.
//
// Solidity: function swapAggregate((uint256,address,address[],uint256[],address[][],address[][],uint256[][],uint256[][],address,bytes,uint256) order, (bytes,uint256)[] makersSignatures, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementSession) SwapAggregate(order OrderAggregate, makersSignatures []SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapAggregate(&_BebopSettlement.TransactOpts, order, makersSignatures, filledTakerAmount)
}

// SwapAggregate is a paid mutator transaction binding the contract method 0xa2f74893.
//
// Solidity: function swapAggregate((uint256,address,address[],uint256[],address[][],address[][],uint256[][],uint256[][],address,bytes,uint256) order, (bytes,uint256)[] makersSignatures, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SwapAggregate(order OrderAggregate, makersSignatures []SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapAggregate(&_BebopSettlement.TransactOpts, order, makersSignatures, filledTakerAmount)
}

// SwapMulti is a paid mutator transaction binding the contract method 0x602926bf.
//
// Solidity: function swapMulti((uint256,address,address,uint256,address[],address[],uint256[],uint256[],address,bytes,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SwapMulti(opts *bind.TransactOpts, order OrderMulti, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "swapMulti", order, makerSignature, filledTakerAmount)
}

// SwapMulti is a paid mutator transaction binding the contract method 0x602926bf.
//
// Solidity: function swapMulti((uint256,address,address,uint256,address[],address[],uint256[],uint256[],address,bytes,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementSession) SwapMulti(order OrderMulti, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapMulti(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount)
}

// SwapMulti is a paid mutator transaction binding the contract method 0x602926bf.
//
// Solidity: function swapMulti((uint256,address,address,uint256,address[],address[],uint256[],uint256[],address,bytes,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SwapMulti(order OrderMulti, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapMulti(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount)
}

// SwapSingle is a paid mutator transaction binding the contract method 0x4dcebcba.
//
// Solidity: function swapSingle((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SwapSingle(opts *bind.TransactOpts, order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "swapSingle", order, makerSignature, filledTakerAmount)
}

// SwapSingle is a paid mutator transaction binding the contract method 0x4dcebcba.
//
// Solidity: function swapSingle((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementSession) SwapSingle(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapSingle(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount)
}

// SwapSingle is a paid mutator transaction binding the contract method 0x4dcebcba.
//
// Solidity: function swapSingle((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature, uint256 filledTakerAmount) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SwapSingle(order OrderSingle, makerSignature SignatureMakerSignature, filledTakerAmount *big.Int) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapSingle(&_BebopSettlement.TransactOpts, order, makerSignature, filledTakerAmount)
}

// SwapSingleFromContract is a paid mutator transaction binding the contract method 0xc38a4474.
//
// Solidity: function swapSingleFromContract((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature) payable returns()
func (_BebopSettlement *BebopSettlementTransactor) SwapSingleFromContract(opts *bind.TransactOpts, order OrderSingle, makerSignature SignatureMakerSignature) (*types.Transaction, error) {
	return _BebopSettlement.contract.Transact(opts, "swapSingleFromContract", order, makerSignature)
}

// SwapSingleFromContract is a paid mutator transaction binding the contract method 0xc38a4474.
//
// Solidity: function swapSingleFromContract((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature) payable returns()
func (_BebopSettlement *BebopSettlementSession) SwapSingleFromContract(order OrderSingle, makerSignature SignatureMakerSignature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapSingleFromContract(&_BebopSettlement.TransactOpts, order, makerSignature)
}

// SwapSingleFromContract is a paid mutator transaction binding the contract method 0xc38a4474.
//
// Solidity: function swapSingleFromContract((uint256,address,address,uint256,address,address,uint256,uint256,address,uint256,uint256) order, (bytes,uint256) makerSignature) payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) SwapSingleFromContract(order OrderSingle, makerSignature SignatureMakerSignature) (*types.Transaction, error) {
	return _BebopSettlement.Contract.SwapSingleFromContract(&_BebopSettlement.TransactOpts, order, makerSignature)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BebopSettlement *BebopSettlementTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BebopSettlement.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BebopSettlement *BebopSettlementSession) Receive() (*types.Transaction, error) {
	return _BebopSettlement.Contract.Receive(&_BebopSettlement.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BebopSettlement *BebopSettlementTransactorSession) Receive() (*types.Transaction, error) {
	return _BebopSettlement.Contract.Receive(&_BebopSettlement.TransactOpts)
}
