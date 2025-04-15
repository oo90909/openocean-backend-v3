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

// IRouterCommonAddLiquidityHookParams is an auto generated low-level Go binding around an user-defined struct.
type IRouterCommonAddLiquidityHookParams struct {
	Sender          common.Address
	Pool            common.Address
	MaxAmountsIn    []*big.Int
	MinBptAmountOut *big.Int
	Kind            uint8
	WethIsEth       bool
	UserData        []byte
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

// IRouterCommonRemoveLiquidityHookParams is an auto generated low-level Go binding around an user-defined struct.
type IRouterCommonRemoveLiquidityHookParams struct {
	Sender         common.Address
	Pool           common.Address
	MinAmountsOut  []*big.Int
	MaxBptAmountIn *big.Int
	Kind           uint8
	WethIsEth      bool
	UserData       []byte
}

// IRouterInitializeHookParams is an auto generated low-level Go binding around an user-defined struct.
type IRouterInitializeHookParams struct {
	Sender          common.Address
	Pool            common.Address
	Tokens          []common.Address
	ExactAmountsIn  []*big.Int
	MinBptAmountOut *big.Int
	WethIsEth       bool
	UserData        []byte
}

// IRouterSwapSingleTokenHookParams is an auto generated low-level Go binding around an user-defined struct.
type IRouterSwapSingleTokenHookParams struct {
	Sender      common.Address
	Kind        uint8
	Pool        common.Address
	TokenIn     common.Address
	TokenOut    common.Address
	AmountGiven *big.Int
	Limit       *big.Int
	Deadline    *big.Int
	WethIsEth   bool
	UserData    []byte
}

// BalancerV3RouterMetaData contains all meta data concerning the BalancerV3Router contract.
var BalancerV3RouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"contractIWETH\",\"name\":\"weth\",\"type\":\"address\"},{\"internalType\":\"contractIPermit2\",\"name\":\"permit2\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"routerVersion\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrorSelectorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EthTransfer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InputLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientEth\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SenderIsNotVault\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapDeadline\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"maxAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"addLiquidityCustom\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"maxAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"enumAddLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouterCommon.AddLiquidityHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"addLiquidityHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"maxAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"addLiquidityProportional\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"addLiquiditySingleTokenExactOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"exactAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"addLiquidityUnbalanced\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"donate\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPermit2\",\"outputs\":[{\"internalType\":\"contractIPermit2\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSender\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWeth\",\"outputs\":[{\"internalType\":\"contractIWETH\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"exactAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"initialize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"exactAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouter.InitializeHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"initializeHook\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"internalType\":\"structIRouterCommon.PermitApproval[]\",\"name\":\"permitBatch\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes[]\",\"name\":\"permitSignatures\",\"type\":\"bytes[]\"},{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint160\",\"name\":\"amount\",\"type\":\"uint160\"},{\"internalType\":\"uint48\",\"name\":\"expiration\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"nonce\",\"type\":\"uint48\"}],\"internalType\":\"structIAllowanceTransfer.PermitDetails[]\",\"name\":\"details\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"sigDeadline\",\"type\":\"uint256\"}],\"internalType\":\"structIAllowanceTransfer.PermitBatch\",\"name\":\"permit2Batch\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"permit2Signature\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"multicallData\",\"type\":\"bytes[]\"}],\"name\":\"permitBatchAndCall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"maxAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryAddLiquidityCustom\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"maxAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"enumAddLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouterCommon.AddLiquidityHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"queryAddLiquidityHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryAddLiquidityProportional\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryAddLiquiditySingleTokenExactOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"exactAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryAddLiquidityUnbalanced\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maxBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryRemoveLiquidityCustom\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"maxBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"enumRemoveLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouterCommon.RemoveLiquidityHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"queryRemoveLiquidityHook\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryRemoveLiquidityProportional\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"}],\"name\":\"queryRemoveLiquidityRecovery\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"}],\"name\":\"queryRemoveLiquidityRecoveryHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryRemoveLiquiditySingleTokenExactIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryRemoveLiquiditySingleTokenExactOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"enumSwapKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountGiven\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouter.SwapSingleTokenHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"querySwapHook\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"querySwapSingleTokenExactIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountCalculated\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"querySwapSingleTokenExactOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountCalculated\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maxBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"removeLiquidityCustom\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"maxBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"enumRemoveLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouterCommon.RemoveLiquidityHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"removeLiquidityHook\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"removeLiquidityProportional\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"}],\"name\":\"removeLiquidityRecovery\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"}],\"name\":\"removeLiquidityRecoveryHook\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"removeLiquiditySingleTokenExactIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maxBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"removeLiquiditySingleTokenExactOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"swapSingleTokenExactIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"swapSingleTokenExactOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"enumSwapKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountGiven\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"wethIsEth\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIRouter.SwapSingleTokenHookParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"swapSingleTokenHook\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// BalancerV3RouterABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV3RouterMetaData.ABI instead.
var BalancerV3RouterABI = BalancerV3RouterMetaData.ABI

// BalancerV3Router is an auto generated Go binding around an Ethereum contract.
type BalancerV3Router struct {
	BalancerV3RouterCaller     // Read-only binding to the contract
	BalancerV3RouterTransactor // Write-only binding to the contract
	BalancerV3RouterFilterer   // Log filterer for contract events
}

// BalancerV3RouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV3RouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3RouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV3RouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3RouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV3RouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3RouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV3RouterSession struct {
	Contract     *BalancerV3Router // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BalancerV3RouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV3RouterCallerSession struct {
	Contract *BalancerV3RouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// BalancerV3RouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV3RouterTransactorSession struct {
	Contract     *BalancerV3RouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// BalancerV3RouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV3RouterRaw struct {
	Contract *BalancerV3Router // Generic contract binding to access the raw methods on
}

// BalancerV3RouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV3RouterCallerRaw struct {
	Contract *BalancerV3RouterCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV3RouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV3RouterTransactorRaw struct {
	Contract *BalancerV3RouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV3Router creates a new instance of BalancerV3Router, bound to a specific deployed contract.
func NewBalancerV3Router(address common.Address, backend bind.ContractBackend) (*BalancerV3Router, error) {
	contract, err := bindBalancerV3Router(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV3Router{BalancerV3RouterCaller: BalancerV3RouterCaller{contract: contract}, BalancerV3RouterTransactor: BalancerV3RouterTransactor{contract: contract}, BalancerV3RouterFilterer: BalancerV3RouterFilterer{contract: contract}}, nil
}

// NewBalancerV3RouterCaller creates a new read-only instance of BalancerV3Router, bound to a specific deployed contract.
func NewBalancerV3RouterCaller(address common.Address, caller bind.ContractCaller) (*BalancerV3RouterCaller, error) {
	contract, err := bindBalancerV3Router(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3RouterCaller{contract: contract}, nil
}

// NewBalancerV3RouterTransactor creates a new write-only instance of BalancerV3Router, bound to a specific deployed contract.
func NewBalancerV3RouterTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV3RouterTransactor, error) {
	contract, err := bindBalancerV3Router(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3RouterTransactor{contract: contract}, nil
}

// NewBalancerV3RouterFilterer creates a new log filterer instance of BalancerV3Router, bound to a specific deployed contract.
func NewBalancerV3RouterFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV3RouterFilterer, error) {
	contract, err := bindBalancerV3Router(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV3RouterFilterer{contract: contract}, nil
}

// bindBalancerV3Router binds a generic wrapper to an already deployed contract.
func bindBalancerV3Router(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV3RouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3Router *BalancerV3RouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3Router.Contract.BalancerV3RouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3Router *BalancerV3RouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.BalancerV3RouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3Router *BalancerV3RouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.BalancerV3RouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3Router *BalancerV3RouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3Router.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3Router *BalancerV3RouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3Router *BalancerV3RouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.contract.Transact(opts, method, params...)
}

// GetPermit2 is a free data retrieval call binding the contract method 0x1bbf2e23.
//
// Solidity: function getPermit2() view returns(address)
func (_BalancerV3Router *BalancerV3RouterCaller) GetPermit2(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Router.contract.Call(opts, &out, "getPermit2")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPermit2 is a free data retrieval call binding the contract method 0x1bbf2e23.
//
// Solidity: function getPermit2() view returns(address)
func (_BalancerV3Router *BalancerV3RouterSession) GetPermit2() (common.Address, error) {
	return _BalancerV3Router.Contract.GetPermit2(&_BalancerV3Router.CallOpts)
}

// GetPermit2 is a free data retrieval call binding the contract method 0x1bbf2e23.
//
// Solidity: function getPermit2() view returns(address)
func (_BalancerV3Router *BalancerV3RouterCallerSession) GetPermit2() (common.Address, error) {
	return _BalancerV3Router.Contract.GetPermit2(&_BalancerV3Router.CallOpts)
}

// GetSender is a free data retrieval call binding the contract method 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (_BalancerV3Router *BalancerV3RouterCaller) GetSender(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Router.contract.Call(opts, &out, "getSender")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetSender is a free data retrieval call binding the contract method 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (_BalancerV3Router *BalancerV3RouterSession) GetSender() (common.Address, error) {
	return _BalancerV3Router.Contract.GetSender(&_BalancerV3Router.CallOpts)
}

// GetSender is a free data retrieval call binding the contract method 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (_BalancerV3Router *BalancerV3RouterCallerSession) GetSender() (common.Address, error) {
	return _BalancerV3Router.Contract.GetSender(&_BalancerV3Router.CallOpts)
}

// GetWeth is a free data retrieval call binding the contract method 0x107c279f.
//
// Solidity: function getWeth() view returns(address)
func (_BalancerV3Router *BalancerV3RouterCaller) GetWeth(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Router.contract.Call(opts, &out, "getWeth")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetWeth is a free data retrieval call binding the contract method 0x107c279f.
//
// Solidity: function getWeth() view returns(address)
func (_BalancerV3Router *BalancerV3RouterSession) GetWeth() (common.Address, error) {
	return _BalancerV3Router.Contract.GetWeth(&_BalancerV3Router.CallOpts)
}

// GetWeth is a free data retrieval call binding the contract method 0x107c279f.
//
// Solidity: function getWeth() view returns(address)
func (_BalancerV3Router *BalancerV3RouterCallerSession) GetWeth() (common.Address, error) {
	return _BalancerV3Router.Contract.GetWeth(&_BalancerV3Router.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3Router *BalancerV3RouterCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV3Router.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3Router *BalancerV3RouterSession) Version() (string, error) {
	return _BalancerV3Router.Contract.Version(&_BalancerV3Router.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3Router *BalancerV3RouterCallerSession) Version() (string, error) {
	return _BalancerV3Router.Contract.Version(&_BalancerV3Router.CallOpts)
}

// AddLiquidityCustom is a paid mutator transaction binding the contract method 0x0ca078ec.
//
// Solidity: function addLiquidityCustom(address pool, uint256[] maxAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) AddLiquidityCustom(opts *bind.TransactOpts, pool common.Address, maxAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "addLiquidityCustom", pool, maxAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// AddLiquidityCustom is a paid mutator transaction binding the contract method 0x0ca078ec.
//
// Solidity: function addLiquidityCustom(address pool, uint256[] maxAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) AddLiquidityCustom(pool common.Address, maxAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// AddLiquidityCustom is a paid mutator transaction binding the contract method 0x0ca078ec.
//
// Solidity: function addLiquidityCustom(address pool, uint256[] maxAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) AddLiquidityCustom(pool common.Address, maxAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// AddLiquidityHook is a paid mutator transaction binding the contract method 0x5b343791.
//
// Solidity: function addLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) AddLiquidityHook(opts *bind.TransactOpts, params IRouterCommonAddLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "addLiquidityHook", params)
}

// AddLiquidityHook is a paid mutator transaction binding the contract method 0x5b343791.
//
// Solidity: function addLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) AddLiquidityHook(params IRouterCommonAddLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// AddLiquidityHook is a paid mutator transaction binding the contract method 0x5b343791.
//
// Solidity: function addLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) AddLiquidityHook(params IRouterCommonAddLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// AddLiquidityProportional is a paid mutator transaction binding the contract method 0x724dba33.
//
// Solidity: function addLiquidityProportional(address pool, uint256[] maxAmountsIn, uint256 exactBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsIn)
func (_BalancerV3Router *BalancerV3RouterTransactor) AddLiquidityProportional(opts *bind.TransactOpts, pool common.Address, maxAmountsIn []*big.Int, exactBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "addLiquidityProportional", pool, maxAmountsIn, exactBptAmountOut, wethIsEth, userData)
}

// AddLiquidityProportional is a paid mutator transaction binding the contract method 0x724dba33.
//
// Solidity: function addLiquidityProportional(address pool, uint256[] maxAmountsIn, uint256 exactBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsIn)
func (_BalancerV3Router *BalancerV3RouterSession) AddLiquidityProportional(pool common.Address, maxAmountsIn []*big.Int, exactBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, maxAmountsIn, exactBptAmountOut, wethIsEth, userData)
}

// AddLiquidityProportional is a paid mutator transaction binding the contract method 0x724dba33.
//
// Solidity: function addLiquidityProportional(address pool, uint256[] maxAmountsIn, uint256 exactBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsIn)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) AddLiquidityProportional(pool common.Address, maxAmountsIn []*big.Int, exactBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, maxAmountsIn, exactBptAmountOut, wethIsEth, userData)
}

// AddLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x72657d17.
//
// Solidity: function addLiquiditySingleTokenExactOut(address pool, address tokenIn, uint256 maxAmountIn, uint256 exactBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 amountIn)
func (_BalancerV3Router *BalancerV3RouterTransactor) AddLiquiditySingleTokenExactOut(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, maxAmountIn *big.Int, exactBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "addLiquiditySingleTokenExactOut", pool, tokenIn, maxAmountIn, exactBptAmountOut, wethIsEth, userData)
}

// AddLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x72657d17.
//
// Solidity: function addLiquiditySingleTokenExactOut(address pool, address tokenIn, uint256 maxAmountIn, uint256 exactBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 amountIn)
func (_BalancerV3Router *BalancerV3RouterSession) AddLiquiditySingleTokenExactOut(pool common.Address, tokenIn common.Address, maxAmountIn *big.Int, exactBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, maxAmountIn, exactBptAmountOut, wethIsEth, userData)
}

// AddLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x72657d17.
//
// Solidity: function addLiquiditySingleTokenExactOut(address pool, address tokenIn, uint256 maxAmountIn, uint256 exactBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 amountIn)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) AddLiquiditySingleTokenExactOut(pool common.Address, tokenIn common.Address, maxAmountIn *big.Int, exactBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, maxAmountIn, exactBptAmountOut, wethIsEth, userData)
}

// AddLiquidityUnbalanced is a paid mutator transaction binding the contract method 0xc08bc851.
//
// Solidity: function addLiquidityUnbalanced(address pool, uint256[] exactAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) AddLiquidityUnbalanced(opts *bind.TransactOpts, pool common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "addLiquidityUnbalanced", pool, exactAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// AddLiquidityUnbalanced is a paid mutator transaction binding the contract method 0xc08bc851.
//
// Solidity: function addLiquidityUnbalanced(address pool, uint256[] exactAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterSession) AddLiquidityUnbalanced(pool common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityUnbalanced(&_BalancerV3Router.TransactOpts, pool, exactAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// AddLiquidityUnbalanced is a paid mutator transaction binding the contract method 0xc08bc851.
//
// Solidity: function addLiquidityUnbalanced(address pool, uint256[] exactAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) AddLiquidityUnbalanced(pool common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.AddLiquidityUnbalanced(&_BalancerV3Router.TransactOpts, pool, exactAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// Donate is a paid mutator transaction binding the contract method 0xbf6ee3fd.
//
// Solidity: function donate(address pool, uint256[] amountsIn, bool wethIsEth, bytes userData) payable returns()
func (_BalancerV3Router *BalancerV3RouterTransactor) Donate(opts *bind.TransactOpts, pool common.Address, amountsIn []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "donate", pool, amountsIn, wethIsEth, userData)
}

// Donate is a paid mutator transaction binding the contract method 0xbf6ee3fd.
//
// Solidity: function donate(address pool, uint256[] amountsIn, bool wethIsEth, bytes userData) payable returns()
func (_BalancerV3Router *BalancerV3RouterSession) Donate(pool common.Address, amountsIn []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Donate(&_BalancerV3Router.TransactOpts, pool, amountsIn, wethIsEth, userData)
}

// Donate is a paid mutator transaction binding the contract method 0xbf6ee3fd.
//
// Solidity: function donate(address pool, uint256[] amountsIn, bool wethIsEth, bytes userData) payable returns()
func (_BalancerV3Router *BalancerV3RouterTransactorSession) Donate(pool common.Address, amountsIn []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Donate(&_BalancerV3Router.TransactOpts, pool, amountsIn, wethIsEth, userData)
}

// Initialize is a paid mutator transaction binding the contract method 0x026b3d95.
//
// Solidity: function initialize(address pool, address[] tokens, uint256[] exactAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) Initialize(opts *bind.TransactOpts, pool common.Address, tokens []common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "initialize", pool, tokens, exactAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// Initialize is a paid mutator transaction binding the contract method 0x026b3d95.
//
// Solidity: function initialize(address pool, address[] tokens, uint256[] exactAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterSession) Initialize(pool common.Address, tokens []common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Initialize(&_BalancerV3Router.TransactOpts, pool, tokens, exactAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// Initialize is a paid mutator transaction binding the contract method 0x026b3d95.
//
// Solidity: function initialize(address pool, address[] tokens, uint256[] exactAmountsIn, uint256 minBptAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) Initialize(pool common.Address, tokens []common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Initialize(&_BalancerV3Router.TransactOpts, pool, tokens, exactAmountsIn, minBptAmountOut, wethIsEth, userData)
}

// InitializeHook is a paid mutator transaction binding the contract method 0x086fad66.
//
// Solidity: function initializeHook((address,address,address[],uint256[],uint256,bool,bytes) params) returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) InitializeHook(opts *bind.TransactOpts, params IRouterInitializeHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "initializeHook", params)
}

// InitializeHook is a paid mutator transaction binding the contract method 0x086fad66.
//
// Solidity: function initializeHook((address,address,address[],uint256[],uint256,bool,bytes) params) returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterSession) InitializeHook(params IRouterInitializeHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.InitializeHook(&_BalancerV3Router.TransactOpts, params)
}

// InitializeHook is a paid mutator transaction binding the contract method 0x086fad66.
//
// Solidity: function initializeHook((address,address,address[],uint256[],uint256,bool,bytes) params) returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) InitializeHook(params IRouterInitializeHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.InitializeHook(&_BalancerV3Router.TransactOpts, params)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_BalancerV3Router *BalancerV3RouterTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_BalancerV3Router *BalancerV3RouterSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Multicall(&_BalancerV3Router.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Multicall(&_BalancerV3Router.TransactOpts, data)
}

// PermitBatchAndCall is a paid mutator transaction binding the contract method 0x19c6989f.
//
// Solidity: function permitBatchAndCall((address,address,address,uint256,uint256,uint256)[] permitBatch, bytes[] permitSignatures, ((address,uint160,uint48,uint48)[],address,uint256) permit2Batch, bytes permit2Signature, bytes[] multicallData) payable returns(bytes[] results)
func (_BalancerV3Router *BalancerV3RouterTransactor) PermitBatchAndCall(opts *bind.TransactOpts, permitBatch []IRouterCommonPermitApproval, permitSignatures [][]byte, permit2Batch IAllowanceTransferPermitBatch, permit2Signature []byte, multicallData [][]byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "permitBatchAndCall", permitBatch, permitSignatures, permit2Batch, permit2Signature, multicallData)
}

// PermitBatchAndCall is a paid mutator transaction binding the contract method 0x19c6989f.
//
// Solidity: function permitBatchAndCall((address,address,address,uint256,uint256,uint256)[] permitBatch, bytes[] permitSignatures, ((address,uint160,uint48,uint48)[],address,uint256) permit2Batch, bytes permit2Signature, bytes[] multicallData) payable returns(bytes[] results)
func (_BalancerV3Router *BalancerV3RouterSession) PermitBatchAndCall(permitBatch []IRouterCommonPermitApproval, permitSignatures [][]byte, permit2Batch IAllowanceTransferPermitBatch, permit2Signature []byte, multicallData [][]byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.PermitBatchAndCall(&_BalancerV3Router.TransactOpts, permitBatch, permitSignatures, permit2Batch, permit2Signature, multicallData)
}

// PermitBatchAndCall is a paid mutator transaction binding the contract method 0x19c6989f.
//
// Solidity: function permitBatchAndCall((address,address,address,uint256,uint256,uint256)[] permitBatch, bytes[] permitSignatures, ((address,uint160,uint48,uint48)[],address,uint256) permit2Batch, bytes permit2Signature, bytes[] multicallData) payable returns(bytes[] results)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) PermitBatchAndCall(permitBatch []IRouterCommonPermitApproval, permitSignatures [][]byte, permit2Batch IAllowanceTransferPermitBatch, permit2Signature []byte, multicallData [][]byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.PermitBatchAndCall(&_BalancerV3Router.TransactOpts, permitBatch, permitSignatures, permit2Batch, permit2Signature, multicallData)
}

// QueryAddLiquidityCustom is a paid mutator transaction binding the contract method 0x452db952.
//
// Solidity: function queryAddLiquidityCustom(address pool, uint256[] maxAmountsIn, uint256 minBptAmountOut, address sender, bytes userData) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryAddLiquidityCustom(opts *bind.TransactOpts, pool common.Address, maxAmountsIn []*big.Int, minBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryAddLiquidityCustom", pool, maxAmountsIn, minBptAmountOut, sender, userData)
}

// QueryAddLiquidityCustom is a paid mutator transaction binding the contract method 0x452db952.
//
// Solidity: function queryAddLiquidityCustom(address pool, uint256[] maxAmountsIn, uint256 minBptAmountOut, address sender, bytes userData) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) QueryAddLiquidityCustom(pool common.Address, maxAmountsIn []*big.Int, minBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxAmountsIn, minBptAmountOut, sender, userData)
}

// QueryAddLiquidityCustom is a paid mutator transaction binding the contract method 0x452db952.
//
// Solidity: function queryAddLiquidityCustom(address pool, uint256[] maxAmountsIn, uint256 minBptAmountOut, address sender, bytes userData) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryAddLiquidityCustom(pool common.Address, maxAmountsIn []*big.Int, minBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxAmountsIn, minBptAmountOut, sender, userData)
}

// QueryAddLiquidityHook is a paid mutator transaction binding the contract method 0xefd85f14.
//
// Solidity: function queryAddLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryAddLiquidityHook(opts *bind.TransactOpts, params IRouterCommonAddLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryAddLiquidityHook", params)
}

// QueryAddLiquidityHook is a paid mutator transaction binding the contract method 0xefd85f14.
//
// Solidity: function queryAddLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) QueryAddLiquidityHook(params IRouterCommonAddLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// QueryAddLiquidityHook is a paid mutator transaction binding the contract method 0xefd85f14.
//
// Solidity: function queryAddLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256[] amountsIn, uint256 bptAmountOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryAddLiquidityHook(params IRouterCommonAddLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// QueryAddLiquidityProportional is a paid mutator transaction binding the contract method 0x9de90518.
//
// Solidity: function queryAddLiquidityProportional(address pool, uint256 exactBptAmountOut, address sender, bytes userData) returns(uint256[] amountsIn)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryAddLiquidityProportional(opts *bind.TransactOpts, pool common.Address, exactBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryAddLiquidityProportional", pool, exactBptAmountOut, sender, userData)
}

// QueryAddLiquidityProportional is a paid mutator transaction binding the contract method 0x9de90518.
//
// Solidity: function queryAddLiquidityProportional(address pool, uint256 exactBptAmountOut, address sender, bytes userData) returns(uint256[] amountsIn)
func (_BalancerV3Router *BalancerV3RouterSession) QueryAddLiquidityProportional(pool common.Address, exactBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, exactBptAmountOut, sender, userData)
}

// QueryAddLiquidityProportional is a paid mutator transaction binding the contract method 0x9de90518.
//
// Solidity: function queryAddLiquidityProportional(address pool, uint256 exactBptAmountOut, address sender, bytes userData) returns(uint256[] amountsIn)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryAddLiquidityProportional(pool common.Address, exactBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, exactBptAmountOut, sender, userData)
}

// QueryAddLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x1d56798d.
//
// Solidity: function queryAddLiquiditySingleTokenExactOut(address pool, address tokenIn, uint256 exactBptAmountOut, address sender, bytes userData) returns(uint256 amountIn)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryAddLiquiditySingleTokenExactOut(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, exactBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryAddLiquiditySingleTokenExactOut", pool, tokenIn, exactBptAmountOut, sender, userData)
}

// QueryAddLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x1d56798d.
//
// Solidity: function queryAddLiquiditySingleTokenExactOut(address pool, address tokenIn, uint256 exactBptAmountOut, address sender, bytes userData) returns(uint256 amountIn)
func (_BalancerV3Router *BalancerV3RouterSession) QueryAddLiquiditySingleTokenExactOut(pool common.Address, tokenIn common.Address, exactBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, exactBptAmountOut, sender, userData)
}

// QueryAddLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x1d56798d.
//
// Solidity: function queryAddLiquiditySingleTokenExactOut(address pool, address tokenIn, uint256 exactBptAmountOut, address sender, bytes userData) returns(uint256 amountIn)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryAddLiquiditySingleTokenExactOut(pool common.Address, tokenIn common.Address, exactBptAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, exactBptAmountOut, sender, userData)
}

// QueryAddLiquidityUnbalanced is a paid mutator transaction binding the contract method 0xda001f7d.
//
// Solidity: function queryAddLiquidityUnbalanced(address pool, uint256[] exactAmountsIn, address sender, bytes userData) returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryAddLiquidityUnbalanced(opts *bind.TransactOpts, pool common.Address, exactAmountsIn []*big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryAddLiquidityUnbalanced", pool, exactAmountsIn, sender, userData)
}

// QueryAddLiquidityUnbalanced is a paid mutator transaction binding the contract method 0xda001f7d.
//
// Solidity: function queryAddLiquidityUnbalanced(address pool, uint256[] exactAmountsIn, address sender, bytes userData) returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterSession) QueryAddLiquidityUnbalanced(pool common.Address, exactAmountsIn []*big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityUnbalanced(&_BalancerV3Router.TransactOpts, pool, exactAmountsIn, sender, userData)
}

// QueryAddLiquidityUnbalanced is a paid mutator transaction binding the contract method 0xda001f7d.
//
// Solidity: function queryAddLiquidityUnbalanced(address pool, uint256[] exactAmountsIn, address sender, bytes userData) returns(uint256 bptAmountOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryAddLiquidityUnbalanced(pool common.Address, exactAmountsIn []*big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryAddLiquidityUnbalanced(&_BalancerV3Router.TransactOpts, pool, exactAmountsIn, sender, userData)
}

// QueryRemoveLiquidityCustom is a paid mutator transaction binding the contract method 0xc330c7be.
//
// Solidity: function queryRemoveLiquidityCustom(address pool, uint256 maxBptAmountIn, uint256[] minAmountsOut, address sender, bytes userData) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquidityCustom(opts *bind.TransactOpts, pool common.Address, maxBptAmountIn *big.Int, minAmountsOut []*big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquidityCustom", pool, maxBptAmountIn, minAmountsOut, sender, userData)
}

// QueryRemoveLiquidityCustom is a paid mutator transaction binding the contract method 0xc330c7be.
//
// Solidity: function queryRemoveLiquidityCustom(address pool, uint256 maxBptAmountIn, uint256[] minAmountsOut, address sender, bytes userData) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquidityCustom(pool common.Address, maxBptAmountIn *big.Int, minAmountsOut []*big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxBptAmountIn, minAmountsOut, sender, userData)
}

// QueryRemoveLiquidityCustom is a paid mutator transaction binding the contract method 0xc330c7be.
//
// Solidity: function queryRemoveLiquidityCustom(address pool, uint256 maxBptAmountIn, uint256[] minAmountsOut, address sender, bytes userData) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquidityCustom(pool common.Address, maxBptAmountIn *big.Int, minAmountsOut []*big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxBptAmountIn, minAmountsOut, sender, userData)
}

// QueryRemoveLiquidityHook is a paid mutator transaction binding the contract method 0xb24bd571.
//
// Solidity: function queryRemoveLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquidityHook(opts *bind.TransactOpts, params IRouterCommonRemoveLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquidityHook", params)
}

// QueryRemoveLiquidityHook is a paid mutator transaction binding the contract method 0xb24bd571.
//
// Solidity: function queryRemoveLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquidityHook(params IRouterCommonRemoveLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// QueryRemoveLiquidityHook is a paid mutator transaction binding the contract method 0xb24bd571.
//
// Solidity: function queryRemoveLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquidityHook(params IRouterCommonRemoveLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// QueryRemoveLiquidityProportional is a paid mutator transaction binding the contract method 0x0f710888.
//
// Solidity: function queryRemoveLiquidityProportional(address pool, uint256 exactBptAmountIn, address sender, bytes userData) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquidityProportional(opts *bind.TransactOpts, pool common.Address, exactBptAmountIn *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquidityProportional", pool, exactBptAmountIn, sender, userData)
}

// QueryRemoveLiquidityProportional is a paid mutator transaction binding the contract method 0x0f710888.
//
// Solidity: function queryRemoveLiquidityProportional(address pool, uint256 exactBptAmountIn, address sender, bytes userData) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquidityProportional(pool common.Address, exactBptAmountIn *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, sender, userData)
}

// QueryRemoveLiquidityProportional is a paid mutator transaction binding the contract method 0x0f710888.
//
// Solidity: function queryRemoveLiquidityProportional(address pool, uint256 exactBptAmountIn, address sender, bytes userData) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquidityProportional(pool common.Address, exactBptAmountIn *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, sender, userData)
}

// QueryRemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0xb037ed36.
//
// Solidity: function queryRemoveLiquidityRecovery(address pool, uint256 exactBptAmountIn) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquidityRecovery(opts *bind.TransactOpts, pool common.Address, exactBptAmountIn *big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquidityRecovery", pool, exactBptAmountIn)
}

// QueryRemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0xb037ed36.
//
// Solidity: function queryRemoveLiquidityRecovery(address pool, uint256 exactBptAmountIn) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquidityRecovery(pool common.Address, exactBptAmountIn *big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityRecovery(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn)
}

// QueryRemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0xb037ed36.
//
// Solidity: function queryRemoveLiquidityRecovery(address pool, uint256 exactBptAmountIn) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquidityRecovery(pool common.Address, exactBptAmountIn *big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityRecovery(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn)
}

// QueryRemoveLiquidityRecoveryHook is a paid mutator transaction binding the contract method 0x5f9815ff.
//
// Solidity: function queryRemoveLiquidityRecoveryHook(address pool, address sender, uint256 exactBptAmountIn) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquidityRecoveryHook(opts *bind.TransactOpts, pool common.Address, sender common.Address, exactBptAmountIn *big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquidityRecoveryHook", pool, sender, exactBptAmountIn)
}

// QueryRemoveLiquidityRecoveryHook is a paid mutator transaction binding the contract method 0x5f9815ff.
//
// Solidity: function queryRemoveLiquidityRecoveryHook(address pool, address sender, uint256 exactBptAmountIn) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquidityRecoveryHook(pool common.Address, sender common.Address, exactBptAmountIn *big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityRecoveryHook(&_BalancerV3Router.TransactOpts, pool, sender, exactBptAmountIn)
}

// QueryRemoveLiquidityRecoveryHook is a paid mutator transaction binding the contract method 0x5f9815ff.
//
// Solidity: function queryRemoveLiquidityRecoveryHook(address pool, address sender, uint256 exactBptAmountIn) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquidityRecoveryHook(pool common.Address, sender common.Address, exactBptAmountIn *big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquidityRecoveryHook(&_BalancerV3Router.TransactOpts, pool, sender, exactBptAmountIn)
}

// QueryRemoveLiquiditySingleTokenExactIn is a paid mutator transaction binding the contract method 0x23b39241.
//
// Solidity: function queryRemoveLiquiditySingleTokenExactIn(address pool, uint256 exactBptAmountIn, address tokenOut, address sender, bytes userData) returns(uint256 amountOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquiditySingleTokenExactIn(opts *bind.TransactOpts, pool common.Address, exactBptAmountIn *big.Int, tokenOut common.Address, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquiditySingleTokenExactIn", pool, exactBptAmountIn, tokenOut, sender, userData)
}

// QueryRemoveLiquiditySingleTokenExactIn is a paid mutator transaction binding the contract method 0x23b39241.
//
// Solidity: function queryRemoveLiquiditySingleTokenExactIn(address pool, uint256 exactBptAmountIn, address tokenOut, address sender, bytes userData) returns(uint256 amountOut)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquiditySingleTokenExactIn(pool common.Address, exactBptAmountIn *big.Int, tokenOut common.Address, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquiditySingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, tokenOut, sender, userData)
}

// QueryRemoveLiquiditySingleTokenExactIn is a paid mutator transaction binding the contract method 0x23b39241.
//
// Solidity: function queryRemoveLiquiditySingleTokenExactIn(address pool, uint256 exactBptAmountIn, address tokenOut, address sender, bytes userData) returns(uint256 amountOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquiditySingleTokenExactIn(pool common.Address, exactBptAmountIn *big.Int, tokenOut common.Address, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquiditySingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, tokenOut, sender, userData)
}

// QueryRemoveLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x53d0bb98.
//
// Solidity: function queryRemoveLiquiditySingleTokenExactOut(address pool, address tokenOut, uint256 exactAmountOut, address sender, bytes userData) returns(uint256 bptAmountIn)
func (_BalancerV3Router *BalancerV3RouterTransactor) QueryRemoveLiquiditySingleTokenExactOut(opts *bind.TransactOpts, pool common.Address, tokenOut common.Address, exactAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "queryRemoveLiquiditySingleTokenExactOut", pool, tokenOut, exactAmountOut, sender, userData)
}

// QueryRemoveLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x53d0bb98.
//
// Solidity: function queryRemoveLiquiditySingleTokenExactOut(address pool, address tokenOut, uint256 exactAmountOut, address sender, bytes userData) returns(uint256 bptAmountIn)
func (_BalancerV3Router *BalancerV3RouterSession) QueryRemoveLiquiditySingleTokenExactOut(pool common.Address, tokenOut common.Address, exactAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenOut, exactAmountOut, sender, userData)
}

// QueryRemoveLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0x53d0bb98.
//
// Solidity: function queryRemoveLiquiditySingleTokenExactOut(address pool, address tokenOut, uint256 exactAmountOut, address sender, bytes userData) returns(uint256 bptAmountIn)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QueryRemoveLiquiditySingleTokenExactOut(pool common.Address, tokenOut common.Address, exactAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QueryRemoveLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenOut, exactAmountOut, sender, userData)
}

// QuerySwapHook is a paid mutator transaction binding the contract method 0xbe5ae841.
//
// Solidity: function querySwapHook((address,uint8,address,address,address,uint256,uint256,uint256,bool,bytes) params) returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactor) QuerySwapHook(opts *bind.TransactOpts, params IRouterSwapSingleTokenHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "querySwapHook", params)
}

// QuerySwapHook is a paid mutator transaction binding the contract method 0xbe5ae841.
//
// Solidity: function querySwapHook((address,uint8,address,address,address,uint256,uint256,uint256,bool,bytes) params) returns(uint256)
func (_BalancerV3Router *BalancerV3RouterSession) QuerySwapHook(params IRouterSwapSingleTokenHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QuerySwapHook(&_BalancerV3Router.TransactOpts, params)
}

// QuerySwapHook is a paid mutator transaction binding the contract method 0xbe5ae841.
//
// Solidity: function querySwapHook((address,uint8,address,address,address,uint256,uint256,uint256,bool,bytes) params) returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QuerySwapHook(params IRouterSwapSingleTokenHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QuerySwapHook(&_BalancerV3Router.TransactOpts, params)
}

// QuerySwapSingleTokenExactIn is a paid mutator transaction binding the contract method 0x3ebc54e5.
//
// Solidity: function querySwapSingleTokenExactIn(address pool, address tokenIn, address tokenOut, uint256 exactAmountIn, address sender, bytes userData) returns(uint256 amountCalculated)
func (_BalancerV3Router *BalancerV3RouterTransactor) QuerySwapSingleTokenExactIn(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountIn *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "querySwapSingleTokenExactIn", pool, tokenIn, tokenOut, exactAmountIn, sender, userData)
}

// QuerySwapSingleTokenExactIn is a paid mutator transaction binding the contract method 0x3ebc54e5.
//
// Solidity: function querySwapSingleTokenExactIn(address pool, address tokenIn, address tokenOut, uint256 exactAmountIn, address sender, bytes userData) returns(uint256 amountCalculated)
func (_BalancerV3Router *BalancerV3RouterSession) QuerySwapSingleTokenExactIn(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountIn *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QuerySwapSingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountIn, sender, userData)
}

// QuerySwapSingleTokenExactIn is a paid mutator transaction binding the contract method 0x3ebc54e5.
//
// Solidity: function querySwapSingleTokenExactIn(address pool, address tokenIn, address tokenOut, uint256 exactAmountIn, address sender, bytes userData) returns(uint256 amountCalculated)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QuerySwapSingleTokenExactIn(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountIn *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QuerySwapSingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountIn, sender, userData)
}

// QuerySwapSingleTokenExactOut is a paid mutator transaction binding the contract method 0x175d4408.
//
// Solidity: function querySwapSingleTokenExactOut(address pool, address tokenIn, address tokenOut, uint256 exactAmountOut, address sender, bytes userData) returns(uint256 amountCalculated)
func (_BalancerV3Router *BalancerV3RouterTransactor) QuerySwapSingleTokenExactOut(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "querySwapSingleTokenExactOut", pool, tokenIn, tokenOut, exactAmountOut, sender, userData)
}

// QuerySwapSingleTokenExactOut is a paid mutator transaction binding the contract method 0x175d4408.
//
// Solidity: function querySwapSingleTokenExactOut(address pool, address tokenIn, address tokenOut, uint256 exactAmountOut, address sender, bytes userData) returns(uint256 amountCalculated)
func (_BalancerV3Router *BalancerV3RouterSession) QuerySwapSingleTokenExactOut(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QuerySwapSingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountOut, sender, userData)
}

// QuerySwapSingleTokenExactOut is a paid mutator transaction binding the contract method 0x175d4408.
//
// Solidity: function querySwapSingleTokenExactOut(address pool, address tokenIn, address tokenOut, uint256 exactAmountOut, address sender, bytes userData) returns(uint256 amountCalculated)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) QuerySwapSingleTokenExactOut(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountOut *big.Int, sender common.Address, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.QuerySwapSingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountOut, sender, userData)
}

// RemoveLiquidityCustom is a paid mutator transaction binding the contract method 0x82bf2b24.
//
// Solidity: function removeLiquidityCustom(address pool, uint256 maxBptAmountIn, uint256[] minAmountsOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquidityCustom(opts *bind.TransactOpts, pool common.Address, maxBptAmountIn *big.Int, minAmountsOut []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquidityCustom", pool, maxBptAmountIn, minAmountsOut, wethIsEth, userData)
}

// RemoveLiquidityCustom is a paid mutator transaction binding the contract method 0x82bf2b24.
//
// Solidity: function removeLiquidityCustom(address pool, uint256 maxBptAmountIn, uint256[] minAmountsOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquidityCustom(pool common.Address, maxBptAmountIn *big.Int, minAmountsOut []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxBptAmountIn, minAmountsOut, wethIsEth, userData)
}

// RemoveLiquidityCustom is a paid mutator transaction binding the contract method 0x82bf2b24.
//
// Solidity: function removeLiquidityCustom(address pool, uint256 maxBptAmountIn, uint256[] minAmountsOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquidityCustom(pool common.Address, maxBptAmountIn *big.Int, minAmountsOut []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityCustom(&_BalancerV3Router.TransactOpts, pool, maxBptAmountIn, minAmountsOut, wethIsEth, userData)
}

// RemoveLiquidityHook is a paid mutator transaction binding the contract method 0x7b03c7ba.
//
// Solidity: function removeLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquidityHook(opts *bind.TransactOpts, params IRouterCommonRemoveLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquidityHook", params)
}

// RemoveLiquidityHook is a paid mutator transaction binding the contract method 0x7b03c7ba.
//
// Solidity: function removeLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquidityHook(params IRouterCommonRemoveLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// RemoveLiquidityHook is a paid mutator transaction binding the contract method 0x7b03c7ba.
//
// Solidity: function removeLiquidityHook((address,address,uint256[],uint256,uint8,bool,bytes) params) returns(uint256 bptAmountIn, uint256[] amountsOut, bytes returnData)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquidityHook(params IRouterCommonRemoveLiquidityHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityHook(&_BalancerV3Router.TransactOpts, params)
}

// RemoveLiquidityProportional is a paid mutator transaction binding the contract method 0x51682750.
//
// Solidity: function removeLiquidityProportional(address pool, uint256 exactBptAmountIn, uint256[] minAmountsOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquidityProportional(opts *bind.TransactOpts, pool common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquidityProportional", pool, exactBptAmountIn, minAmountsOut, wethIsEth, userData)
}

// RemoveLiquidityProportional is a paid mutator transaction binding the contract method 0x51682750.
//
// Solidity: function removeLiquidityProportional(address pool, uint256 exactBptAmountIn, uint256[] minAmountsOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquidityProportional(pool common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, minAmountsOut, wethIsEth, userData)
}

// RemoveLiquidityProportional is a paid mutator transaction binding the contract method 0x51682750.
//
// Solidity: function removeLiquidityProportional(address pool, uint256 exactBptAmountIn, uint256[] minAmountsOut, bool wethIsEth, bytes userData) payable returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquidityProportional(pool common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityProportional(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, minAmountsOut, wethIsEth, userData)
}

// RemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0x08c04793.
//
// Solidity: function removeLiquidityRecovery(address pool, uint256 exactBptAmountIn, uint256[] minAmountsOut) payable returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquidityRecovery(opts *bind.TransactOpts, pool common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquidityRecovery", pool, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0x08c04793.
//
// Solidity: function removeLiquidityRecovery(address pool, uint256 exactBptAmountIn, uint256[] minAmountsOut) payable returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquidityRecovery(pool common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityRecovery(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0x08c04793.
//
// Solidity: function removeLiquidityRecovery(address pool, uint256 exactBptAmountIn, uint256[] minAmountsOut) payable returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquidityRecovery(pool common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityRecovery(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecoveryHook is a paid mutator transaction binding the contract method 0x82cd54fb.
//
// Solidity: function removeLiquidityRecoveryHook(address pool, address sender, uint256 exactBptAmountIn, uint256[] minAmountsOut) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquidityRecoveryHook(opts *bind.TransactOpts, pool common.Address, sender common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquidityRecoveryHook", pool, sender, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecoveryHook is a paid mutator transaction binding the contract method 0x82cd54fb.
//
// Solidity: function removeLiquidityRecoveryHook(address pool, address sender, uint256 exactBptAmountIn, uint256[] minAmountsOut) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquidityRecoveryHook(pool common.Address, sender common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityRecoveryHook(&_BalancerV3Router.TransactOpts, pool, sender, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecoveryHook is a paid mutator transaction binding the contract method 0x82cd54fb.
//
// Solidity: function removeLiquidityRecoveryHook(address pool, address sender, uint256 exactBptAmountIn, uint256[] minAmountsOut) returns(uint256[] amountsOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquidityRecoveryHook(pool common.Address, sender common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquidityRecoveryHook(&_BalancerV3Router.TransactOpts, pool, sender, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquiditySingleTokenExactIn is a paid mutator transaction binding the contract method 0xecb2182c.
//
// Solidity: function removeLiquiditySingleTokenExactIn(address pool, uint256 exactBptAmountIn, address tokenOut, uint256 minAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 amountOut)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquiditySingleTokenExactIn(opts *bind.TransactOpts, pool common.Address, exactBptAmountIn *big.Int, tokenOut common.Address, minAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquiditySingleTokenExactIn", pool, exactBptAmountIn, tokenOut, minAmountOut, wethIsEth, userData)
}

// RemoveLiquiditySingleTokenExactIn is a paid mutator transaction binding the contract method 0xecb2182c.
//
// Solidity: function removeLiquiditySingleTokenExactIn(address pool, uint256 exactBptAmountIn, address tokenOut, uint256 minAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 amountOut)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquiditySingleTokenExactIn(pool common.Address, exactBptAmountIn *big.Int, tokenOut common.Address, minAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquiditySingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, tokenOut, minAmountOut, wethIsEth, userData)
}

// RemoveLiquiditySingleTokenExactIn is a paid mutator transaction binding the contract method 0xecb2182c.
//
// Solidity: function removeLiquiditySingleTokenExactIn(address pool, uint256 exactBptAmountIn, address tokenOut, uint256 minAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 amountOut)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquiditySingleTokenExactIn(pool common.Address, exactBptAmountIn *big.Int, tokenOut common.Address, minAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquiditySingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, exactBptAmountIn, tokenOut, minAmountOut, wethIsEth, userData)
}

// RemoveLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0xe7326def.
//
// Solidity: function removeLiquiditySingleTokenExactOut(address pool, uint256 maxBptAmountIn, address tokenOut, uint256 exactAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountIn)
func (_BalancerV3Router *BalancerV3RouterTransactor) RemoveLiquiditySingleTokenExactOut(opts *bind.TransactOpts, pool common.Address, maxBptAmountIn *big.Int, tokenOut common.Address, exactAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "removeLiquiditySingleTokenExactOut", pool, maxBptAmountIn, tokenOut, exactAmountOut, wethIsEth, userData)
}

// RemoveLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0xe7326def.
//
// Solidity: function removeLiquiditySingleTokenExactOut(address pool, uint256 maxBptAmountIn, address tokenOut, uint256 exactAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountIn)
func (_BalancerV3Router *BalancerV3RouterSession) RemoveLiquiditySingleTokenExactOut(pool common.Address, maxBptAmountIn *big.Int, tokenOut common.Address, exactAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, maxBptAmountIn, tokenOut, exactAmountOut, wethIsEth, userData)
}

// RemoveLiquiditySingleTokenExactOut is a paid mutator transaction binding the contract method 0xe7326def.
//
// Solidity: function removeLiquiditySingleTokenExactOut(address pool, uint256 maxBptAmountIn, address tokenOut, uint256 exactAmountOut, bool wethIsEth, bytes userData) payable returns(uint256 bptAmountIn)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) RemoveLiquiditySingleTokenExactOut(pool common.Address, maxBptAmountIn *big.Int, tokenOut common.Address, exactAmountOut *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.RemoveLiquiditySingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, maxBptAmountIn, tokenOut, exactAmountOut, wethIsEth, userData)
}

// SwapSingleTokenExactIn is a paid mutator transaction binding the contract method 0x750283bc.
//
// Solidity: function swapSingleTokenExactIn(address pool, address tokenIn, address tokenOut, uint256 exactAmountIn, uint256 minAmountOut, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactor) SwapSingleTokenExactIn(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountIn *big.Int, minAmountOut *big.Int, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "swapSingleTokenExactIn", pool, tokenIn, tokenOut, exactAmountIn, minAmountOut, deadline, wethIsEth, userData)
}

// SwapSingleTokenExactIn is a paid mutator transaction binding the contract method 0x750283bc.
//
// Solidity: function swapSingleTokenExactIn(address pool, address tokenIn, address tokenOut, uint256 exactAmountIn, uint256 minAmountOut, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256)
func (_BalancerV3Router *BalancerV3RouterSession) SwapSingleTokenExactIn(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountIn *big.Int, minAmountOut *big.Int, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.SwapSingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountIn, minAmountOut, deadline, wethIsEth, userData)
}

// SwapSingleTokenExactIn is a paid mutator transaction binding the contract method 0x750283bc.
//
// Solidity: function swapSingleTokenExactIn(address pool, address tokenIn, address tokenOut, uint256 exactAmountIn, uint256 minAmountOut, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) SwapSingleTokenExactIn(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountIn *big.Int, minAmountOut *big.Int, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.SwapSingleTokenExactIn(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountIn, minAmountOut, deadline, wethIsEth, userData)
}

// SwapSingleTokenExactOut is a paid mutator transaction binding the contract method 0x94e86ef8.
//
// Solidity: function swapSingleTokenExactOut(address pool, address tokenIn, address tokenOut, uint256 exactAmountOut, uint256 maxAmountIn, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactor) SwapSingleTokenExactOut(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountOut *big.Int, maxAmountIn *big.Int, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "swapSingleTokenExactOut", pool, tokenIn, tokenOut, exactAmountOut, maxAmountIn, deadline, wethIsEth, userData)
}

// SwapSingleTokenExactOut is a paid mutator transaction binding the contract method 0x94e86ef8.
//
// Solidity: function swapSingleTokenExactOut(address pool, address tokenIn, address tokenOut, uint256 exactAmountOut, uint256 maxAmountIn, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256)
func (_BalancerV3Router *BalancerV3RouterSession) SwapSingleTokenExactOut(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountOut *big.Int, maxAmountIn *big.Int, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.SwapSingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountOut, maxAmountIn, deadline, wethIsEth, userData)
}

// SwapSingleTokenExactOut is a paid mutator transaction binding the contract method 0x94e86ef8.
//
// Solidity: function swapSingleTokenExactOut(address pool, address tokenIn, address tokenOut, uint256 exactAmountOut, uint256 maxAmountIn, uint256 deadline, bool wethIsEth, bytes userData) payable returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) SwapSingleTokenExactOut(pool common.Address, tokenIn common.Address, tokenOut common.Address, exactAmountOut *big.Int, maxAmountIn *big.Int, deadline *big.Int, wethIsEth bool, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.SwapSingleTokenExactOut(&_BalancerV3Router.TransactOpts, pool, tokenIn, tokenOut, exactAmountOut, maxAmountIn, deadline, wethIsEth, userData)
}

// SwapSingleTokenHook is a paid mutator transaction binding the contract method 0x68a24fe0.
//
// Solidity: function swapSingleTokenHook((address,uint8,address,address,address,uint256,uint256,uint256,bool,bytes) params) returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactor) SwapSingleTokenHook(opts *bind.TransactOpts, params IRouterSwapSingleTokenHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.contract.Transact(opts, "swapSingleTokenHook", params)
}

// SwapSingleTokenHook is a paid mutator transaction binding the contract method 0x68a24fe0.
//
// Solidity: function swapSingleTokenHook((address,uint8,address,address,address,uint256,uint256,uint256,bool,bytes) params) returns(uint256)
func (_BalancerV3Router *BalancerV3RouterSession) SwapSingleTokenHook(params IRouterSwapSingleTokenHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.SwapSingleTokenHook(&_BalancerV3Router.TransactOpts, params)
}

// SwapSingleTokenHook is a paid mutator transaction binding the contract method 0x68a24fe0.
//
// Solidity: function swapSingleTokenHook((address,uint8,address,address,address,uint256,uint256,uint256,bool,bytes) params) returns(uint256)
func (_BalancerV3Router *BalancerV3RouterTransactorSession) SwapSingleTokenHook(params IRouterSwapSingleTokenHookParams) (*types.Transaction, error) {
	return _BalancerV3Router.Contract.SwapSingleTokenHook(&_BalancerV3Router.TransactOpts, params)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3Router *BalancerV3RouterTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Router.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3Router *BalancerV3RouterSession) Receive() (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Receive(&_BalancerV3Router.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3Router *BalancerV3RouterTransactorSession) Receive() (*types.Transaction, error) {
	return _BalancerV3Router.Contract.Receive(&_BalancerV3Router.TransactOpts)
}
