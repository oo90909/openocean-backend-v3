// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package balancer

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

// IAllowanceTransferPermitBatch is an auto generated low-level Go binding around an user-defined struct.
type IAllowanceTransferPermitBatch struct {
	Details     []IAllowanceTransferPermitDetails
	Spender     common.Address
	SigDeadline *big.Int
}

// IAllowanceTransferPermitDetails is an auto generated low-level Go binding around an user-defined struct.
type IAllowanceTransferPermitDetails struct {
	Token      common.Address
	Amount     *big.Int
	Expiration *big.Int
	Nonce      *big.Int
}

// IBatchRouterSwapExactInHookParams is an auto generated low-level Go binding around an user-defined struct.
type IBatchRouterSwapExactInHookParams struct {
	Sender    common.Address
	Paths     []IBatchRouterSwapPathExactAmountIn
	Deadline  *big.Int
	WethIsEth bool
	UserData  []byte
}

// IBatchRouterSwapExactOutHookParams is an auto generated low-level Go binding around an user-defined struct.
type IBatchRouterSwapExactOutHookParams struct {
	Sender    common.Address
	Paths     []IBatchRouterSwapPathExactAmountOut
	Deadline  *big.Int
	WethIsEth bool
	UserData  []byte
}

// IBatchRouterSwapPathExactAmountIn is an auto generated low-level Go binding around an user-defined struct.
type IBatchRouterSwapPathExactAmountIn struct {
	TokenIn       common.Address
	Steps         []IBatchRouterSwapPathStep
	ExactAmountIn *big.Int
	MinAmountOut  *big.Int
}

// IBatchRouterSwapPathExactAmountOut is an auto generated low-level Go binding around an user-defined struct.
type IBatchRouterSwapPathExactAmountOut struct {
	TokenIn        common.Address
	Steps          []IBatchRouterSwapPathStep
	MaxAmountIn    *big.Int
	ExactAmountOut *big.Int
}

// IBatchRouterSwapPathStep is an auto generated low-level Go binding around an user-defined struct.
type IBatchRouterSwapPathStep struct {
	Pool     common.Address
	TokenOut common.Address
	IsBuffer bool
}

// IRouterCommonPermitApproval is an auto generated low-level Go binding around an user-defined struct.
type IRouterCommonPermitApproval struct {
	Token    common.Address
	Owner    common.Address
	Spender  common.Address
	Amount   *big.Int
	Nonce    *big.Int
	Deadline *big.Int
}

// BalancerV3BatchRouterMetaData contains all meta data concerning the BalancerV3BatchRouter contract.
var BalancerV3BatchRouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"contractIWETH\",\"name\":\"weth\",\"type\":\"address\"},{\"internalType\":\"contractIPermit2\",\"name\":\"permit2\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"routerVersion\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrorSelectorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EthTransfer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InputLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientEth\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SenderIsNotVault\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapDeadline\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransientIndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"getSender\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"internalType\":\"structIRouterCommon.PermitApproval[]\",\"name\":\"permitBatch\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes[]\",\"name\":\"permitSignatures\",\"type\":\"bytes[]\"},{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint160\",\"name\":\"amount\",\"type\":\"uint160\"},{\"internalType\":\"uint48\",\"name\":\"expiration\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"nonce\",\"type\":\"uint48\"}],\"internalType\":\"structIAllowanceTransfer.PermitDetails[]\",\"name\":\"details\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"sigDeadline\",\"type\":\"uint256\"}],\"internalType\":\"structIAllowanceTransfer.PermitBatch\",\"name\":\"permit2Batch\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"permit2Signature\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"multicallData\",\"type\":\"bytes[]\"}],\"name\":\"permitBatchAndCall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountIn[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"querySwapExactIn\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensOut\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountIn[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIBatchRouter.SwapExactInHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"querySwapExactInHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensOut\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountOut[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"querySwapExactOut\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensIn\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountOut[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIBatchRouter.SwapExactOutHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"querySwapExactOutHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensIn\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountIn[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"swapExactIn\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensOut\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountIn[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIBatchRouter.SwapExactInHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"swapExactInHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensOut\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountOut[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"swapExactOut\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensIn\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isBuffer\",\"type\":\"bool\"}],\"internalType\":\"structIBatchRouter.SwapPathStep[]\",\"name\":\"steps\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"}],\"internalType\":\"structIBatchRouter.SwapPathExactAmountOut[]\",\"name\":\"paths\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIBatchRouter.SwapExactOutHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"swapExactOutHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"pathAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"tokensIn\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// BalancerV3BatchRouterABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV3BatchRouterMetaData.ABI instead.
var BalancerV3BatchRouterABI = BalancerV3BatchRouterMetaData.ABI

// BalancerV3BatchRouter is an auto generated Go binding around an Ethereum contract.
type BalancerV3BatchRouter struct {
	BalancerV3BatchRouterCaller     // Read-only binding to the contract
	BalancerV3BatchRouterTransactor // Write-only binding to the contract
	BalancerV3BatchRouterFilterer   // Log filterer for contract events
}

// BalancerV3BatchRouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV3BatchRouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3BatchRouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV3BatchRouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3BatchRouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV3BatchRouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3BatchRouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV3BatchRouterSession struct {
	Contract     *BalancerV3BatchRouter // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// BalancerV3BatchRouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV3BatchRouterCallerSession struct {
	Contract *BalancerV3BatchRouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// BalancerV3BatchRouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV3BatchRouterTransactorSession struct {
	Contract     *BalancerV3BatchRouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// BalancerV3BatchRouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV3BatchRouterRaw struct {
	Contract *BalancerV3BatchRouter // Generic contract binding to access the raw methods on
}

// BalancerV3BatchRouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV3BatchRouterCallerRaw struct {
	Contract *BalancerV3BatchRouterCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV3BatchRouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV3BatchRouterTransactorRaw struct {
	Contract *BalancerV3BatchRouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV3BatchRouter creates a new instance of BalancerV3BatchRouter, bound to a specific deployed contract.
func NewBalancerV3BatchRouter(address common.Address, backend bind.ContractBackend) (*BalancerV3BatchRouter, error) {
	contract, err := bindBalancerV3BatchRouter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV3BatchRouter{BalancerV3BatchRouterCaller: BalancerV3BatchRouterCaller{contract: contract}, BalancerV3BatchRouterTransactor: BalancerV3BatchRouterTransactor{contract: contract}, BalancerV3BatchRouterFilterer: BalancerV3BatchRouterFilterer{contract: contract}}, nil
}

// NewBalancerV3BatchRouterCaller creates a new read-only instance of BalancerV3BatchRouter, bound to a specific deployed contract.
func NewBalancerV3BatchRouterCaller(address common.Address, caller bind.ContractCaller) (*BalancerV3BatchRouterCaller, error) {
	contract, err := bindBalancerV3BatchRouter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3BatchRouterCaller{contract: contract}, nil
}

// NewBalancerV3BatchRouterTransactor creates a new write-only instance of BalancerV3BatchRouter, bound to a specific deployed contract.
func NewBalancerV3BatchRouterTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV3BatchRouterTransactor, error) {
	contract, err := bindBalancerV3BatchRouter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3BatchRouterTransactor{contract: contract}, nil
}

// NewBalancerV3BatchRouterFilterer creates a new log filterer instance of BalancerV3BatchRouter, bound to a specific deployed contract.
func NewBalancerV3BatchRouterFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV3BatchRouterFilterer, error) {
	contract, err := bindBalancerV3BatchRouter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV3BatchRouterFilterer{contract: contract}, nil
}

// bindBalancerV3BatchRouter binds a generic wrapper to an already deployed contract.
func bindBalancerV3BatchRouter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV3BatchRouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3BatchRouter *BalancerV3BatchRouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3BatchRouter.Contract.BalancerV3BatchRouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3BatchRouter *BalancerV3BatchRouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.BalancerV3BatchRouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3BatchRouter *BalancerV3BatchRouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.BalancerV3BatchRouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3BatchRouter *BalancerV3BatchRouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3BatchRouter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.contract.Transact(opts, method, params...)
}

// GetSender is a free data retrieval call binding the contract method 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterCaller) GetSender(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3BatchRouter.contract.Call(opts, &out, "getSender")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetSender is a free data retrieval call binding the contract method 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) GetSender() (common.Address, error) {
	return _BalancerV3BatchRouter.Contract.GetSender(&_BalancerV3BatchRouter.CallOpts)
}

// GetSender is a free data retrieval call binding the contract method 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterCallerSession) GetSender() (common.Address, error) {
	return _BalancerV3BatchRouter.Contract.GetSender(&_BalancerV3BatchRouter.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV3BatchRouter.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) Version() (string, error) {
	return _BalancerV3BatchRouter.Contract.Version(&_BalancerV3BatchRouter.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterCallerSession) Version() (string, error) {
	return _BalancerV3BatchRouter.Contract.Version(&_BalancerV3BatchRouter.CallOpts)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.Multicall(&_BalancerV3BatchRouter.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.Multicall(&_BalancerV3BatchRouter.TransactOpts, data)
}

// PermitBatchAndCall is a paid mutator transaction binding the contract method 0x19c6989f.
//
// Solidity: function permitBatchAndCall((address,address,address,uint256,uint256,uint256)[] permitBatch, bytes[] permitSignatures, ((address,uint160,uint48,uint48)[],address,uint256) permit2Batch, bytes permit2Signature, bytes[] multicallData) payable returns(bytes[] results)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) PermitBatchAndCall(opts *bind.TransactOpts, permitBatch []IRouterCommonPermitApproval, permitSignatures [][]byte, permit2Batch IAllowanceTransferPermitBatch, permit2Signature []byte, multicallData [][]byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "permitBatchAndCall", permitBatch, permitSignatures, permit2Batch, permit2Signature, multicallData)
}

// PermitBatchAndCall is a paid mutator transaction binding the contract method 0x19c6989f.
//
// Solidity: function permitBatchAndCall((address,address,address,uint256,uint256,uint256)[] permitBatch, bytes[] permitSignatures, ((address,uint160,uint48,uint48)[],address,uint256) permit2Batch, bytes permit2Signature, bytes[] multicallData) payable returns(bytes[] results)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) PermitBatchAndCall(permitBatch []IRouterCommonPermitApproval, permitSignatures [][]byte, permit2Batch IAllowanceTransferPermitBatch, permit2Signature []byte, multicallData [][]byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.PermitBatchAndCall(&_BalancerV3BatchRouter.TransactOpts, permitBatch, permitSignatures, permit2Batch, permit2Signature, multicallData)
}

// PermitBatchAndCall is a paid mutator transaction binding the contract method 0x19c6989f.
//
// Solidity: function permitBatchAndCall((address,address,address,uint256,uint256,uint256)[] permitBatch, bytes[] permitSignatures, ((address,uint160,uint48,uint48)[],address,uint256) permit2Batch, bytes permit2Signature, bytes[] multicallData) payable returns(bytes[] results)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) PermitBatchAndCall(permitBatch []IRouterCommonPermitApproval, permitSignatures [][]byte, permit2Batch IAllowanceTransferPermitBatch, permit2Signature []byte, multicallData [][]byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.PermitBatchAndCall(&_BalancerV3BatchRouter.TransactOpts, permitBatch, permitSignatures, permit2Batch, permit2Signature, multicallData)
}

// QuerySwapExactIn is a paid mutator transaction binding the contract method 0xe3b5dff4.
//
// Solidity: function querySwapExactIn((address,(address,address,bool)[],uint256,uint256)[] paths, address sender, bytes userData) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) QuerySwapExactIn(opts *bind.TransactOpts, paths []IBatchRouterSwapPathExactAmountIn, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "querySwapExactIn", paths, sender, userData)
}

// QuerySwapExactIn is a paid mutator transaction binding the contract method 0xe3b5dff4.
//
// Solidity: function querySwapExactIn((address,(address,address,bool)[],uint256,uint256)[] paths, address sender, bytes userData) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) QuerySwapExactIn(paths []IBatchRouterSwapPathExactAmountIn, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactIn(&_BalancerV3BatchRouter.TransactOpts, paths, sender, userData)
}

// QuerySwapExactIn is a paid mutator transaction binding the contract method 0xe3b5dff4.
//
// Solidity: function querySwapExactIn((address,(address,address,bool)[],uint256,uint256)[] paths, address sender, bytes userData) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) QuerySwapExactIn(paths []IBatchRouterSwapPathExactAmountIn, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactIn(&_BalancerV3BatchRouter.TransactOpts, paths, sender, userData)
}

// QuerySwapExactInHook is a paid mutator transaction binding the contract method 0x8a12a08c.
//
// Solidity: function querySwapExactInHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) QuerySwapExactInHook(opts *bind.TransactOpts, params IBatchRouterSwapExactInHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "querySwapExactInHook", params)
}

// QuerySwapExactInHook is a paid mutator transaction binding the contract method 0x8a12a08c.
//
// Solidity: function querySwapExactInHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) QuerySwapExactInHook(params IBatchRouterSwapExactInHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactInHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// QuerySwapExactInHook is a paid mutator transaction binding the contract method 0x8a12a08c.
//
// Solidity: function querySwapExactInHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) QuerySwapExactInHook(params IBatchRouterSwapExactInHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactInHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// QuerySwapExactOut is a paid mutator transaction binding the contract method 0x2950286e.
//
// Solidity: function querySwapExactOut((address,(address,address,bool)[],uint256,uint256)[] paths, address sender, bytes userData) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) QuerySwapExactOut(opts *bind.TransactOpts, paths []IBatchRouterSwapPathExactAmountOut, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "querySwapExactOut", paths, sender, userData)
}

// QuerySwapExactOut is a paid mutator transaction binding the contract method 0x2950286e.
//
// Solidity: function querySwapExactOut((address,(address,address,bool)[],uint256,uint256)[] paths, address sender, bytes userData) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) QuerySwapExactOut(paths []IBatchRouterSwapPathExactAmountOut, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactOut(&_BalancerV3BatchRouter.TransactOpts, paths, sender, userData)
}

// QuerySwapExactOut is a paid mutator transaction binding the contract method 0x2950286e.
//
// Solidity: function querySwapExactOut((address,(address,address,bool)[],uint256,uint256)[] paths, address sender, bytes userData) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) QuerySwapExactOut(paths []IBatchRouterSwapPathExactAmountOut, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactOut(&_BalancerV3BatchRouter.TransactOpts, paths, sender, userData)
}

// QuerySwapExactOutHook is a paid mutator transaction binding the contract method 0x5a3c3987.
//
// Solidity: function querySwapExactOutHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) QuerySwapExactOutHook(opts *bind.TransactOpts, params IBatchRouterSwapExactOutHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "querySwapExactOutHook", params)
}

// QuerySwapExactOutHook is a paid mutator transaction binding the contract method 0x5a3c3987.
//
// Solidity: function querySwapExactOutHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) QuerySwapExactOutHook(params IBatchRouterSwapExactOutHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactOutHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// QuerySwapExactOutHook is a paid mutator transaction binding the contract method 0x5a3c3987.
//
// Solidity: function querySwapExactOutHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) QuerySwapExactOutHook(params IBatchRouterSwapExactOutHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.QuerySwapExactOutHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// SwapExactIn is a paid mutator transaction binding the contract method 0x286f580d.
//
// Solidity: function swapExactIn((address,(address,address,bool)[],uint256,uint256)[] paths, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) SwapExactIn(opts *bind.TransactOpts, paths []IBatchRouterSwapPathExactAmountIn, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "swapExactIn", paths, deadline, wethIsEth, userData)
}

// SwapExactIn is a paid mutator transaction binding the contract method 0x286f580d.
//
// Solidity: function swapExactIn((address,(address,address,bool)[],uint256,uint256)[] paths, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) SwapExactIn(paths []IBatchRouterSwapPathExactAmountIn, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactIn(&_BalancerV3BatchRouter.TransactOpts, paths, deadline, wethIsEth, userData)
}

// SwapExactIn is a paid mutator transaction binding the contract method 0x286f580d.
//
// Solidity: function swapExactIn((address,(address,address,bool)[],uint256,uint256)[] paths, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) SwapExactIn(paths []IBatchRouterSwapPathExactAmountIn, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactIn(&_BalancerV3BatchRouter.TransactOpts, paths, deadline, wethIsEth, userData)
}

// SwapExactInHook is a paid mutator transaction binding the contract method 0x08a465f6.
//
// Solidity: function swapExactInHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) SwapExactInHook(opts *bind.TransactOpts, params IBatchRouterSwapExactInHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "swapExactInHook", params)
}

// SwapExactInHook is a paid mutator transaction binding the contract method 0x08a465f6.
//
// Solidity: function swapExactInHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) SwapExactInHook(params IBatchRouterSwapExactInHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactInHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// SwapExactInHook is a paid mutator transaction binding the contract method 0x08a465f6.
//
// Solidity: function swapExactInHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsOut, address[] tokensOut, uint256[] amountsOut)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) SwapExactInHook(params IBatchRouterSwapExactInHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactInHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// SwapExactOut is a paid mutator transaction binding the contract method 0x8eb1b65e.
//
// Solidity: function swapExactOut((address,(address,address,bool)[],uint256,uint256)[] paths, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) SwapExactOut(opts *bind.TransactOpts, paths []IBatchRouterSwapPathExactAmountOut, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "swapExactOut", paths, deadline, wethIsEth, userData)
}

// SwapExactOut is a paid mutator transaction binding the contract method 0x8eb1b65e.
//
// Solidity: function swapExactOut((address,(address,address,bool)[],uint256,uint256)[] paths, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) SwapExactOut(paths []IBatchRouterSwapPathExactAmountOut, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactOut(&_BalancerV3BatchRouter.TransactOpts, paths, deadline, wethIsEth, userData)
}

// SwapExactOut is a paid mutator transaction binding the contract method 0x8eb1b65e.
//
// Solidity: function swapExactOut((address,(address,address,bool)[],uint256,uint256)[] paths, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) SwapExactOut(paths []IBatchRouterSwapPathExactAmountOut, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactOut(&_BalancerV3BatchRouter.TransactOpts, paths, deadline, wethIsEth, userData)
}

// SwapExactOutHook is a paid mutator transaction binding the contract method 0x945ed33f.
//
// Solidity: function swapExactOutHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) SwapExactOutHook(opts *bind.TransactOpts, params IBatchRouterSwapExactOutHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.Transact(opts, "swapExactOutHook", params)
}

// SwapExactOutHook is a paid mutator transaction binding the contract method 0x945ed33f.
//
// Solidity: function swapExactOutHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) SwapExactOutHook(params IBatchRouterSwapExactOutHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactOutHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// SwapExactOutHook is a paid mutator transaction binding the contract method 0x945ed33f.
//
// Solidity: function swapExactOutHook((address,(address,(address,address,bool)[],uint256,uint256)[],uint256,bool,bytes) params) returns(uint256[] pathAmountsIn, address[] tokensIn, uint256[] amountsIn)
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) SwapExactOutHook(params IBatchRouterSwapExactOutHookParams) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.SwapExactOutHook(&_BalancerV3BatchRouter.TransactOpts, params)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3BatchRouter.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3BatchRouter *BalancerV3BatchRouterSession) Receive() (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.Receive(&_BalancerV3BatchRouter.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3BatchRouter *BalancerV3BatchRouterTransactorSession) Receive() (*types.Transaction, error) {
	return _BalancerV3BatchRouter.Contract.Receive(&_BalancerV3BatchRouter.TransactOpts)
}
