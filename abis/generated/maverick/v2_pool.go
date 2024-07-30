// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package maverick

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

// IMaverickV2PoolAddLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolAddLiquidityParams struct {
	Kind    uint8
	Ticks   []int32
	Amounts []*big.Int
}

// IMaverickV2PoolBinState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolBinState struct {
	MergeBinBalance *big.Int
	TickBalance     *big.Int
	TotalSupply     *big.Int
	Kind            uint8
	Tick            int32
	MergeId         uint32
}

// IMaverickV2PoolRemoveLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolRemoveLiquidityParams struct {
	BinIds  []uint32
	Amounts []*big.Int
}

// IMaverickV2PoolState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolState struct {
	ReserveA           *big.Int
	ReserveB           *big.Int
	LastTwaD8          int64
	LastLogPriceD8     int64
	LastTimestamp      *big.Int
	ActiveTick         int32
	IsLocked           bool
	BinCounter         uint32
	ProtocolFeeRatioD3 uint8
}

// IMaverickV2PoolSwapParams is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolSwapParams struct {
	Amount      *big.Int
	TokenAIn    bool
	ExactOutput bool
	TickLimit   int32
}

// IMaverickV2PoolTickState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolTickState struct {
	ReserveA     *big.Int
	ReserveB     *big.Int
	TotalSupply  *big.Int
	BinIdsByTick [4]uint32
}

// MaverickV2PoolMetaData contains all meta data concerning the MaverickV2Pool contract.
var MaverickV2PoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"MathOverflowedMulDiv\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"binIdsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountsLength\",\"type\":\"uint256\"}],\"name\":\"PoolBinIdsAmountsLengthMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int32\",\"name\":\"startingTick\",\"type\":\"int32\"}],\"name\":\"PoolCurrentTickBeyondSwapLimit\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolFunctionNotImplemented\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deltaLpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"accountBalance\",\"type\":\"uint256\"}],\"name\":\"PoolInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolInvalidFee\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"kinds\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"kind\",\"type\":\"uint256\"}],\"name\":\"PoolKindNotSupported\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolLocked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolMigrateBinFirst\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolMinimumLiquidityNotMet\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"PoolReservesExceedMaximum\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"PoolSenderNotAccessor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"PoolSenderNotFactory\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tick\",\"type\":\"uint256\"}],\"name\":\"PoolTickMaxExceeded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"ticksLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountsLength\",\"type\":\"uint256\"}],\"name\":\"PoolTicksAmountsLengthMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"previousTick\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"tick\",\"type\":\"int256\"}],\"name\":\"PoolTicksNotSorted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"internalReserve\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenBalance\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"PoolTokenNotSolvent\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bits\",\"type\":\"uint256\"}],\"name\":\"PoolValueExceedsBits\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolZeroLiquidityAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"tick\",\"type\":\"int256\"}],\"name\":\"TickMaxExceeded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TransferFailed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"subaccount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"indexed\":false,\"internalType\":\"structIMaverickV2Pool.AddLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenAAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenBAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"binIds\",\"type\":\"uint32[]\"}],\"name\":\"PoolAddLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"binId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"maxRecursion\",\"type\":\"uint32\"}],\"name\":\"PoolMigrateBinsUpStack\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeCollected\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isTokenA\",\"type\":\"bool\"}],\"name\":\"PoolProtocolFeeCollected\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"subaccount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint32[]\",\"name\":\"binIds\",\"type\":\"uint32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"indexed\":false,\"internalType\":\"structIMaverickV2Pool.RemoveLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenAOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenBOut\",\"type\":\"uint256\"}],\"name\":\"PoolRemoveLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lendingFeeRateD18\",\"type\":\"uint256\"}],\"name\":\"PoolSetLendingFeeRate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolFeeRatioD3\",\"type\":\"uint256\"}],\"name\":\"PoolSetProtocolFeeRatio\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFeeAIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFeeBIn\",\"type\":\"uint256\"}],\"name\":\"PoolSetVariableFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"tokenAIn\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exactOutput\",\"type\":\"bool\"},{\"internalType\":\"int32\",\"name\":\"tickLimit\",\"type\":\"int32\"}],\"indexed\":false,\"internalType\":\"structIMaverickV2Pool.SwapParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"PoolSwap\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"accessor\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subaccount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2Pool.AddLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"addLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenBAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint32[]\",\"name\":\"binIds\",\"type\":\"uint32[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumIMaverickV2PoolAdmin.AdminAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"adminAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subaccount\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"binId\",\"type\":\"uint32\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"lpBalance\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"},{\"internalType\":\"uint256\",\"name\":\"kind\",\"type\":\"uint256\"}],\"name\":\"binIdByTickKind\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"binId\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Factory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"tokenAIn\",\"type\":\"bool\"}],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountB\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"lendingFeeA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"lendingFeeB\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"binId\",\"type\":\"uint32\"}],\"name\":\"getBin\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"mergeBinBalance\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"tickBalance\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"},{\"internalType\":\"uint32\",\"name\":\"mergeId\",\"type\":\"uint32\"}],\"internalType\":\"structIMaverickV2Pool.BinState\",\"name\":\"bin\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentTwa\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getState\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"int64\",\"name\":\"lastTwaD8\",\"type\":\"int64\"},{\"internalType\":\"int64\",\"name\":\"lastLogPriceD8\",\"type\":\"int64\"},{\"internalType\":\"uint40\",\"name\":\"lastTimestamp\",\"type\":\"uint40\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isLocked\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"binCounter\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"protocolFeeRatioD3\",\"type\":\"uint8\"}],\"internalType\":\"structIMaverickV2Pool.State\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"}],\"name\":\"getTick\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint32[4]\",\"name\":\"binIdsByTick\",\"type\":\"uint32[4]\"}],\"internalType\":\"structIMaverickV2Pool.TickState\",\"name\":\"_tick\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"kinds\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"_kinds\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lendingFeeRateD18\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lookback\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"binId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"maxRecursion\",\"type\":\"uint32\"}],\"name\":\"migrateBinUpStack\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"permissionedLiquidity\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_permissionedLiquidity\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"permissionedPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_permissionedPool\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"permissionedSwap\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_permissionedSwap\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeA\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeB\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subaccount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint32[]\",\"name\":\"binIds\",\"type\":\"uint32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2Pool.RemoveLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"removeLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenBOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"tokenAIn\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exactOutput\",\"type\":\"bool\"},{\"internalType\":\"int32\",\"name\":\"tickLimit\",\"type\":\"int32\"}],\"internalType\":\"structIMaverickV2Pool.SwapParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tickSpacing\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenA\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenAScale\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenB\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenBScale\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MaverickV2PoolABI is the input ABI used to generate the binding from.
// Deprecated: Use MaverickV2PoolMetaData.ABI instead.
var MaverickV2PoolABI = MaverickV2PoolMetaData.ABI

// MaverickV2Pool is an auto generated Go binding around an Ethereum contract.
type MaverickV2Pool struct {
	MaverickV2PoolCaller     // Read-only binding to the contract
	MaverickV2PoolTransactor // Write-only binding to the contract
	MaverickV2PoolFilterer   // Log filterer for contract events
}

// MaverickV2PoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type MaverickV2PoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2PoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MaverickV2PoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2PoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MaverickV2PoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2PoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MaverickV2PoolSession struct {
	Contract     *MaverickV2Pool   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MaverickV2PoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MaverickV2PoolCallerSession struct {
	Contract *MaverickV2PoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// MaverickV2PoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MaverickV2PoolTransactorSession struct {
	Contract     *MaverickV2PoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// MaverickV2PoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type MaverickV2PoolRaw struct {
	Contract *MaverickV2Pool // Generic contract binding to access the raw methods on
}

// MaverickV2PoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MaverickV2PoolCallerRaw struct {
	Contract *MaverickV2PoolCaller // Generic read-only contract binding to access the raw methods on
}

// MaverickV2PoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MaverickV2PoolTransactorRaw struct {
	Contract *MaverickV2PoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMaverickV2Pool creates a new instance of MaverickV2Pool, bound to a specific deployed contract.
func NewMaverickV2Pool(address common.Address, backend bind.ContractBackend) (*MaverickV2Pool, error) {
	contract, err := bindMaverickV2Pool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MaverickV2Pool{MaverickV2PoolCaller: MaverickV2PoolCaller{contract: contract}, MaverickV2PoolTransactor: MaverickV2PoolTransactor{contract: contract}, MaverickV2PoolFilterer: MaverickV2PoolFilterer{contract: contract}}, nil
}

// NewMaverickV2PoolCaller creates a new read-only instance of MaverickV2Pool, bound to a specific deployed contract.
func NewMaverickV2PoolCaller(address common.Address, caller bind.ContractCaller) (*MaverickV2PoolCaller, error) {
	contract, err := bindMaverickV2Pool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolCaller{contract: contract}, nil
}

// NewMaverickV2PoolTransactor creates a new write-only instance of MaverickV2Pool, bound to a specific deployed contract.
func NewMaverickV2PoolTransactor(address common.Address, transactor bind.ContractTransactor) (*MaverickV2PoolTransactor, error) {
	contract, err := bindMaverickV2Pool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolTransactor{contract: contract}, nil
}

// NewMaverickV2PoolFilterer creates a new log filterer instance of MaverickV2Pool, bound to a specific deployed contract.
func NewMaverickV2PoolFilterer(address common.Address, filterer bind.ContractFilterer) (*MaverickV2PoolFilterer, error) {
	contract, err := bindMaverickV2Pool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolFilterer{contract: contract}, nil
}

// bindMaverickV2Pool binds a generic wrapper to an already deployed contract.
func bindMaverickV2Pool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MaverickV2PoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickV2Pool *MaverickV2PoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickV2Pool.Contract.MaverickV2PoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickV2Pool *MaverickV2PoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.MaverickV2PoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickV2Pool *MaverickV2PoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.MaverickV2PoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickV2Pool *MaverickV2PoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickV2Pool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickV2Pool *MaverickV2PoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickV2Pool *MaverickV2PoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.contract.Transact(opts, method, params...)
}

// Accessor is a free data retrieval call binding the contract method 0x56857642.
//
// Solidity: function accessor() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCaller) Accessor(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "accessor")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Accessor is a free data retrieval call binding the contract method 0x56857642.
//
// Solidity: function accessor() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolSession) Accessor() (common.Address, error) {
	return _MaverickV2Pool.Contract.Accessor(&_MaverickV2Pool.CallOpts)
}

// Accessor is a free data retrieval call binding the contract method 0x56857642.
//
// Solidity: function accessor() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) Accessor() (common.Address, error) {
	return _MaverickV2Pool.Contract.Accessor(&_MaverickV2Pool.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0xf98175c4.
//
// Solidity: function balanceOf(address user, uint256 subaccount, uint32 binId) view returns(uint128 lpBalance)
func (_MaverickV2Pool *MaverickV2PoolCaller) BalanceOf(opts *bind.CallOpts, user common.Address, subaccount *big.Int, binId uint32) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "balanceOf", user, subaccount, binId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0xf98175c4.
//
// Solidity: function balanceOf(address user, uint256 subaccount, uint32 binId) view returns(uint128 lpBalance)
func (_MaverickV2Pool *MaverickV2PoolSession) BalanceOf(user common.Address, subaccount *big.Int, binId uint32) (*big.Int, error) {
	return _MaverickV2Pool.Contract.BalanceOf(&_MaverickV2Pool.CallOpts, user, subaccount, binId)
}

// BalanceOf is a free data retrieval call binding the contract method 0xf98175c4.
//
// Solidity: function balanceOf(address user, uint256 subaccount, uint32 binId) view returns(uint128 lpBalance)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) BalanceOf(user common.Address, subaccount *big.Int, binId uint32) (*big.Int, error) {
	return _MaverickV2Pool.Contract.BalanceOf(&_MaverickV2Pool.CallOpts, user, subaccount, binId)
}

// BinIdByTickKind is a free data retrieval call binding the contract method 0x9329340d.
//
// Solidity: function binIdByTickKind(int32 tick, uint256 kind) view returns(uint32 binId)
func (_MaverickV2Pool *MaverickV2PoolCaller) BinIdByTickKind(opts *bind.CallOpts, tick int32, kind *big.Int) (uint32, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "binIdByTickKind", tick, kind)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// BinIdByTickKind is a free data retrieval call binding the contract method 0x9329340d.
//
// Solidity: function binIdByTickKind(int32 tick, uint256 kind) view returns(uint32 binId)
func (_MaverickV2Pool *MaverickV2PoolSession) BinIdByTickKind(tick int32, kind *big.Int) (uint32, error) {
	return _MaverickV2Pool.Contract.BinIdByTickKind(&_MaverickV2Pool.CallOpts, tick, kind)
}

// BinIdByTickKind is a free data retrieval call binding the contract method 0x9329340d.
//
// Solidity: function binIdByTickKind(int32 tick, uint256 kind) view returns(uint32 binId)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) BinIdByTickKind(tick int32, kind *big.Int) (uint32, error) {
	return _MaverickV2Pool.Contract.BinIdByTickKind(&_MaverickV2Pool.CallOpts, tick, kind)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolSession) Factory() (common.Address, error) {
	return _MaverickV2Pool.Contract.Factory(&_MaverickV2Pool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) Factory() (common.Address, error) {
	return _MaverickV2Pool.Contract.Factory(&_MaverickV2Pool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0x2d9d1ca6.
//
// Solidity: function fee(bool tokenAIn) view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCaller) Fee(opts *bind.CallOpts, tokenAIn bool) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "fee", tokenAIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0x2d9d1ca6.
//
// Solidity: function fee(bool tokenAIn) view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolSession) Fee(tokenAIn bool) (*big.Int, error) {
	return _MaverickV2Pool.Contract.Fee(&_MaverickV2Pool.CallOpts, tokenAIn)
}

// Fee is a free data retrieval call binding the contract method 0x2d9d1ca6.
//
// Solidity: function fee(bool tokenAIn) view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) Fee(tokenAIn bool) (*big.Int, error) {
	return _MaverickV2Pool.Contract.Fee(&_MaverickV2Pool.CallOpts, tokenAIn)
}

// GetBin is a free data retrieval call binding the contract method 0x22cd85a8.
//
// Solidity: function getBin(uint32 binId) view returns((uint128,uint128,uint128,uint8,int32,uint32) bin)
func (_MaverickV2Pool *MaverickV2PoolCaller) GetBin(opts *bind.CallOpts, binId uint32) (IMaverickV2PoolBinState, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "getBin", binId)

	if err != nil {
		return *new(IMaverickV2PoolBinState), err
	}

	out0 := *abi.ConvertType(out[0], new(IMaverickV2PoolBinState)).(*IMaverickV2PoolBinState)

	return out0, err

}

// GetBin is a free data retrieval call binding the contract method 0x22cd85a8.
//
// Solidity: function getBin(uint32 binId) view returns((uint128,uint128,uint128,uint8,int32,uint32) bin)
func (_MaverickV2Pool *MaverickV2PoolSession) GetBin(binId uint32) (IMaverickV2PoolBinState, error) {
	return _MaverickV2Pool.Contract.GetBin(&_MaverickV2Pool.CallOpts, binId)
}

// GetBin is a free data retrieval call binding the contract method 0x22cd85a8.
//
// Solidity: function getBin(uint32 binId) view returns((uint128,uint128,uint128,uint8,int32,uint32) bin)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) GetBin(binId uint32) (IMaverickV2PoolBinState, error) {
	return _MaverickV2Pool.Contract.GetBin(&_MaverickV2Pool.CallOpts, binId)
}

// GetCurrentTwa is a free data retrieval call binding the contract method 0xd3d3861a.
//
// Solidity: function getCurrentTwa() view returns(int256)
func (_MaverickV2Pool *MaverickV2PoolCaller) GetCurrentTwa(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "getCurrentTwa")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentTwa is a free data retrieval call binding the contract method 0xd3d3861a.
//
// Solidity: function getCurrentTwa() view returns(int256)
func (_MaverickV2Pool *MaverickV2PoolSession) GetCurrentTwa() (*big.Int, error) {
	return _MaverickV2Pool.Contract.GetCurrentTwa(&_MaverickV2Pool.CallOpts)
}

// GetCurrentTwa is a free data retrieval call binding the contract method 0xd3d3861a.
//
// Solidity: function getCurrentTwa() view returns(int256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) GetCurrentTwa() (*big.Int, error) {
	return _MaverickV2Pool.Contract.GetCurrentTwa(&_MaverickV2Pool.CallOpts)
}

// GetState is a free data retrieval call binding the contract method 0x1865c57d.
//
// Solidity: function getState() view returns((uint128,uint128,int64,int64,uint40,int32,bool,uint32,uint8))
func (_MaverickV2Pool *MaverickV2PoolCaller) GetState(opts *bind.CallOpts) (IMaverickV2PoolState, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "getState")

	if err != nil {
		return *new(IMaverickV2PoolState), err
	}

	out0 := *abi.ConvertType(out[0], new(IMaverickV2PoolState)).(*IMaverickV2PoolState)

	return out0, err

}

// GetState is a free data retrieval call binding the contract method 0x1865c57d.
//
// Solidity: function getState() view returns((uint128,uint128,int64,int64,uint40,int32,bool,uint32,uint8))
func (_MaverickV2Pool *MaverickV2PoolSession) GetState() (IMaverickV2PoolState, error) {
	return _MaverickV2Pool.Contract.GetState(&_MaverickV2Pool.CallOpts)
}

// GetState is a free data retrieval call binding the contract method 0x1865c57d.
//
// Solidity: function getState() view returns((uint128,uint128,int64,int64,uint40,int32,bool,uint32,uint8))
func (_MaverickV2Pool *MaverickV2PoolCallerSession) GetState() (IMaverickV2PoolState, error) {
	return _MaverickV2Pool.Contract.GetState(&_MaverickV2Pool.CallOpts)
}

// GetTick is a free data retrieval call binding the contract method 0x3256cfa9.
//
// Solidity: function getTick(int32 tick) view returns((uint128,uint128,uint128,uint32[4]) _tick)
func (_MaverickV2Pool *MaverickV2PoolCaller) GetTick(opts *bind.CallOpts, tick int32) (IMaverickV2PoolTickState, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "getTick", tick)

	if err != nil {
		return *new(IMaverickV2PoolTickState), err
	}

	out0 := *abi.ConvertType(out[0], new(IMaverickV2PoolTickState)).(*IMaverickV2PoolTickState)

	return out0, err

}

// GetTick is a free data retrieval call binding the contract method 0x3256cfa9.
//
// Solidity: function getTick(int32 tick) view returns((uint128,uint128,uint128,uint32[4]) _tick)
func (_MaverickV2Pool *MaverickV2PoolSession) GetTick(tick int32) (IMaverickV2PoolTickState, error) {
	return _MaverickV2Pool.Contract.GetTick(&_MaverickV2Pool.CallOpts, tick)
}

// GetTick is a free data retrieval call binding the contract method 0x3256cfa9.
//
// Solidity: function getTick(int32 tick) view returns((uint128,uint128,uint128,uint32[4]) _tick)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) GetTick(tick int32) (IMaverickV2PoolTickState, error) {
	return _MaverickV2Pool.Contract.GetTick(&_MaverickV2Pool.CallOpts, tick)
}

// Kinds is a free data retrieval call binding the contract method 0x744ebfd6.
//
// Solidity: function kinds() view returns(uint8 _kinds)
func (_MaverickV2Pool *MaverickV2PoolCaller) Kinds(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "kinds")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Kinds is a free data retrieval call binding the contract method 0x744ebfd6.
//
// Solidity: function kinds() view returns(uint8 _kinds)
func (_MaverickV2Pool *MaverickV2PoolSession) Kinds() (uint8, error) {
	return _MaverickV2Pool.Contract.Kinds(&_MaverickV2Pool.CallOpts)
}

// Kinds is a free data retrieval call binding the contract method 0x744ebfd6.
//
// Solidity: function kinds() view returns(uint8 _kinds)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) Kinds() (uint8, error) {
	return _MaverickV2Pool.Contract.Kinds(&_MaverickV2Pool.CallOpts)
}

// LendingFeeRateD18 is a free data retrieval call binding the contract method 0x7aabf453.
//
// Solidity: function lendingFeeRateD18() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCaller) LendingFeeRateD18(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "lendingFeeRateD18")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LendingFeeRateD18 is a free data retrieval call binding the contract method 0x7aabf453.
//
// Solidity: function lendingFeeRateD18() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolSession) LendingFeeRateD18() (*big.Int, error) {
	return _MaverickV2Pool.Contract.LendingFeeRateD18(&_MaverickV2Pool.CallOpts)
}

// LendingFeeRateD18 is a free data retrieval call binding the contract method 0x7aabf453.
//
// Solidity: function lendingFeeRateD18() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) LendingFeeRateD18() (*big.Int, error) {
	return _MaverickV2Pool.Contract.LendingFeeRateD18(&_MaverickV2Pool.CallOpts)
}

// Lookback is a free data retrieval call binding the contract method 0xebcbd281.
//
// Solidity: function lookback() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCaller) Lookback(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "lookback")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Lookback is a free data retrieval call binding the contract method 0xebcbd281.
//
// Solidity: function lookback() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolSession) Lookback() (*big.Int, error) {
	return _MaverickV2Pool.Contract.Lookback(&_MaverickV2Pool.CallOpts)
}

// Lookback is a free data retrieval call binding the contract method 0xebcbd281.
//
// Solidity: function lookback() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) Lookback() (*big.Int, error) {
	return _MaverickV2Pool.Contract.Lookback(&_MaverickV2Pool.CallOpts)
}

// PermissionedLiquidity is a free data retrieval call binding the contract method 0x99013aa8.
//
// Solidity: function permissionedLiquidity() view returns(bool _permissionedLiquidity)
func (_MaverickV2Pool *MaverickV2PoolCaller) PermissionedLiquidity(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "permissionedLiquidity")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PermissionedLiquidity is a free data retrieval call binding the contract method 0x99013aa8.
//
// Solidity: function permissionedLiquidity() view returns(bool _permissionedLiquidity)
func (_MaverickV2Pool *MaverickV2PoolSession) PermissionedLiquidity() (bool, error) {
	return _MaverickV2Pool.Contract.PermissionedLiquidity(&_MaverickV2Pool.CallOpts)
}

// PermissionedLiquidity is a free data retrieval call binding the contract method 0x99013aa8.
//
// Solidity: function permissionedLiquidity() view returns(bool _permissionedLiquidity)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) PermissionedLiquidity() (bool, error) {
	return _MaverickV2Pool.Contract.PermissionedLiquidity(&_MaverickV2Pool.CallOpts)
}

// PermissionedPool is a free data retrieval call binding the contract method 0x120de779.
//
// Solidity: function permissionedPool() pure returns(bool _permissionedPool)
func (_MaverickV2Pool *MaverickV2PoolCaller) PermissionedPool(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "permissionedPool")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PermissionedPool is a free data retrieval call binding the contract method 0x120de779.
//
// Solidity: function permissionedPool() pure returns(bool _permissionedPool)
func (_MaverickV2Pool *MaverickV2PoolSession) PermissionedPool() (bool, error) {
	return _MaverickV2Pool.Contract.PermissionedPool(&_MaverickV2Pool.CallOpts)
}

// PermissionedPool is a free data retrieval call binding the contract method 0x120de779.
//
// Solidity: function permissionedPool() pure returns(bool _permissionedPool)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) PermissionedPool() (bool, error) {
	return _MaverickV2Pool.Contract.PermissionedPool(&_MaverickV2Pool.CallOpts)
}

// PermissionedSwap is a free data retrieval call binding the contract method 0x38ef0253.
//
// Solidity: function permissionedSwap() view returns(bool _permissionedSwap)
func (_MaverickV2Pool *MaverickV2PoolCaller) PermissionedSwap(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "permissionedSwap")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PermissionedSwap is a free data retrieval call binding the contract method 0x38ef0253.
//
// Solidity: function permissionedSwap() view returns(bool _permissionedSwap)
func (_MaverickV2Pool *MaverickV2PoolSession) PermissionedSwap() (bool, error) {
	return _MaverickV2Pool.Contract.PermissionedSwap(&_MaverickV2Pool.CallOpts)
}

// PermissionedSwap is a free data retrieval call binding the contract method 0x38ef0253.
//
// Solidity: function permissionedSwap() view returns(bool _permissionedSwap)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) PermissionedSwap() (bool, error) {
	return _MaverickV2Pool.Contract.PermissionedSwap(&_MaverickV2Pool.CallOpts)
}

// ProtocolFeeA is a free data retrieval call binding the contract method 0xb9480d4a.
//
// Solidity: function protocolFeeA() view returns(uint128)
func (_MaverickV2Pool *MaverickV2PoolCaller) ProtocolFeeA(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "protocolFeeA")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFeeA is a free data retrieval call binding the contract method 0xb9480d4a.
//
// Solidity: function protocolFeeA() view returns(uint128)
func (_MaverickV2Pool *MaverickV2PoolSession) ProtocolFeeA() (*big.Int, error) {
	return _MaverickV2Pool.Contract.ProtocolFeeA(&_MaverickV2Pool.CallOpts)
}

// ProtocolFeeA is a free data retrieval call binding the contract method 0xb9480d4a.
//
// Solidity: function protocolFeeA() view returns(uint128)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) ProtocolFeeA() (*big.Int, error) {
	return _MaverickV2Pool.Contract.ProtocolFeeA(&_MaverickV2Pool.CallOpts)
}

// ProtocolFeeB is a free data retrieval call binding the contract method 0x9026b8bc.
//
// Solidity: function protocolFeeB() view returns(uint128)
func (_MaverickV2Pool *MaverickV2PoolCaller) ProtocolFeeB(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "protocolFeeB")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFeeB is a free data retrieval call binding the contract method 0x9026b8bc.
//
// Solidity: function protocolFeeB() view returns(uint128)
func (_MaverickV2Pool *MaverickV2PoolSession) ProtocolFeeB() (*big.Int, error) {
	return _MaverickV2Pool.Contract.ProtocolFeeB(&_MaverickV2Pool.CallOpts)
}

// ProtocolFeeB is a free data retrieval call binding the contract method 0x9026b8bc.
//
// Solidity: function protocolFeeB() view returns(uint128)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) ProtocolFeeB() (*big.Int, error) {
	return _MaverickV2Pool.Contract.ProtocolFeeB(&_MaverickV2Pool.CallOpts)
}

// TickSpacing is a free data retrieval call binding the contract method 0xd0c93a7c.
//
// Solidity: function tickSpacing() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCaller) TickSpacing(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "tickSpacing")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TickSpacing is a free data retrieval call binding the contract method 0xd0c93a7c.
//
// Solidity: function tickSpacing() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolSession) TickSpacing() (*big.Int, error) {
	return _MaverickV2Pool.Contract.TickSpacing(&_MaverickV2Pool.CallOpts)
}

// TickSpacing is a free data retrieval call binding the contract method 0xd0c93a7c.
//
// Solidity: function tickSpacing() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) TickSpacing() (*big.Int, error) {
	return _MaverickV2Pool.Contract.TickSpacing(&_MaverickV2Pool.CallOpts)
}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCaller) TokenA(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "tokenA")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolSession) TokenA() (common.Address, error) {
	return _MaverickV2Pool.Contract.TokenA(&_MaverickV2Pool.CallOpts)
}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) TokenA() (common.Address, error) {
	return _MaverickV2Pool.Contract.TokenA(&_MaverickV2Pool.CallOpts)
}

// TokenAScale is a free data retrieval call binding the contract method 0x3ab72c10.
//
// Solidity: function tokenAScale() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCaller) TokenAScale(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "tokenAScale")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenAScale is a free data retrieval call binding the contract method 0x3ab72c10.
//
// Solidity: function tokenAScale() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolSession) TokenAScale() (*big.Int, error) {
	return _MaverickV2Pool.Contract.TokenAScale(&_MaverickV2Pool.CallOpts)
}

// TokenAScale is a free data retrieval call binding the contract method 0x3ab72c10.
//
// Solidity: function tokenAScale() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) TokenAScale() (*big.Int, error) {
	return _MaverickV2Pool.Contract.TokenAScale(&_MaverickV2Pool.CallOpts)
}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCaller) TokenB(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "tokenB")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolSession) TokenB() (common.Address, error) {
	return _MaverickV2Pool.Contract.TokenB(&_MaverickV2Pool.CallOpts)
}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) TokenB() (common.Address, error) {
	return _MaverickV2Pool.Contract.TokenB(&_MaverickV2Pool.CallOpts)
}

// TokenBScale is a free data retrieval call binding the contract method 0x21272d4c.
//
// Solidity: function tokenBScale() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCaller) TokenBScale(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Pool.contract.Call(opts, &out, "tokenBScale")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenBScale is a free data retrieval call binding the contract method 0x21272d4c.
//
// Solidity: function tokenBScale() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolSession) TokenBScale() (*big.Int, error) {
	return _MaverickV2Pool.Contract.TokenBScale(&_MaverickV2Pool.CallOpts)
}

// TokenBScale is a free data retrieval call binding the contract method 0x21272d4c.
//
// Solidity: function tokenBScale() view returns(uint256)
func (_MaverickV2Pool *MaverickV2PoolCallerSession) TokenBScale() (*big.Int, error) {
	return _MaverickV2Pool.Contract.TokenBScale(&_MaverickV2Pool.CallOpts)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x42e3d72c.
//
// Solidity: function addLiquidity(address recipient, uint256 subaccount, (uint8,int32[],uint128[]) params, bytes data) returns(uint256 tokenAAmount, uint256 tokenBAmount, uint32[] binIds)
func (_MaverickV2Pool *MaverickV2PoolTransactor) AddLiquidity(opts *bind.TransactOpts, recipient common.Address, subaccount *big.Int, params IMaverickV2PoolAddLiquidityParams, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "addLiquidity", recipient, subaccount, params, data)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x42e3d72c.
//
// Solidity: function addLiquidity(address recipient, uint256 subaccount, (uint8,int32[],uint128[]) params, bytes data) returns(uint256 tokenAAmount, uint256 tokenBAmount, uint32[] binIds)
func (_MaverickV2Pool *MaverickV2PoolSession) AddLiquidity(recipient common.Address, subaccount *big.Int, params IMaverickV2PoolAddLiquidityParams, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.AddLiquidity(&_MaverickV2Pool.TransactOpts, recipient, subaccount, params, data)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x42e3d72c.
//
// Solidity: function addLiquidity(address recipient, uint256 subaccount, (uint8,int32[],uint128[]) params, bytes data) returns(uint256 tokenAAmount, uint256 tokenBAmount, uint32[] binIds)
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) AddLiquidity(recipient common.Address, subaccount *big.Int, params IMaverickV2PoolAddLiquidityParams, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.AddLiquidity(&_MaverickV2Pool.TransactOpts, recipient, subaccount, params, data)
}

// AdminAction is a paid mutator transaction binding the contract method 0xa476e739.
//
// Solidity: function adminAction(uint8 action, uint256 value) returns()
func (_MaverickV2Pool *MaverickV2PoolTransactor) AdminAction(opts *bind.TransactOpts, action uint8, value *big.Int) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "adminAction", action, value)
}

// AdminAction is a paid mutator transaction binding the contract method 0xa476e739.
//
// Solidity: function adminAction(uint8 action, uint256 value) returns()
func (_MaverickV2Pool *MaverickV2PoolSession) AdminAction(action uint8, value *big.Int) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.AdminAction(&_MaverickV2Pool.TransactOpts, action, value)
}

// AdminAction is a paid mutator transaction binding the contract method 0xa476e739.
//
// Solidity: function adminAction(uint8 action, uint256 value) returns()
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) AdminAction(action uint8, value *big.Int) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.AdminAction(&_MaverickV2Pool.TransactOpts, action, value)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x679f0579.
//
// Solidity: function flashLoan(address recipient, uint256 amountA, uint256 amountB, bytes data) returns(uint128 lendingFeeA, uint128 lendingFeeB)
func (_MaverickV2Pool *MaverickV2PoolTransactor) FlashLoan(opts *bind.TransactOpts, recipient common.Address, amountA *big.Int, amountB *big.Int, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "flashLoan", recipient, amountA, amountB, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x679f0579.
//
// Solidity: function flashLoan(address recipient, uint256 amountA, uint256 amountB, bytes data) returns(uint128 lendingFeeA, uint128 lendingFeeB)
func (_MaverickV2Pool *MaverickV2PoolSession) FlashLoan(recipient common.Address, amountA *big.Int, amountB *big.Int, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.FlashLoan(&_MaverickV2Pool.TransactOpts, recipient, amountA, amountB, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x679f0579.
//
// Solidity: function flashLoan(address recipient, uint256 amountA, uint256 amountB, bytes data) returns(uint128 lendingFeeA, uint128 lendingFeeB)
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) FlashLoan(recipient common.Address, amountA *big.Int, amountB *big.Int, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.FlashLoan(&_MaverickV2Pool.TransactOpts, recipient, amountA, amountB, data)
}

// MigrateBinUpStack is a paid mutator transaction binding the contract method 0x8e5430a7.
//
// Solidity: function migrateBinUpStack(uint32 binId, uint32 maxRecursion) returns()
func (_MaverickV2Pool *MaverickV2PoolTransactor) MigrateBinUpStack(opts *bind.TransactOpts, binId uint32, maxRecursion uint32) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "migrateBinUpStack", binId, maxRecursion)
}

// MigrateBinUpStack is a paid mutator transaction binding the contract method 0x8e5430a7.
//
// Solidity: function migrateBinUpStack(uint32 binId, uint32 maxRecursion) returns()
func (_MaverickV2Pool *MaverickV2PoolSession) MigrateBinUpStack(binId uint32, maxRecursion uint32) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.MigrateBinUpStack(&_MaverickV2Pool.TransactOpts, binId, maxRecursion)
}

// MigrateBinUpStack is a paid mutator transaction binding the contract method 0x8e5430a7.
//
// Solidity: function migrateBinUpStack(uint32 binId, uint32 maxRecursion) returns()
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) MigrateBinUpStack(binId uint32, maxRecursion uint32) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.MigrateBinUpStack(&_MaverickV2Pool.TransactOpts, binId, maxRecursion)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xf957f1ca.
//
// Solidity: function removeLiquidity(address recipient, uint256 subaccount, (uint32[],uint128[]) params) returns(uint256 tokenAOut, uint256 tokenBOut)
func (_MaverickV2Pool *MaverickV2PoolTransactor) RemoveLiquidity(opts *bind.TransactOpts, recipient common.Address, subaccount *big.Int, params IMaverickV2PoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "removeLiquidity", recipient, subaccount, params)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xf957f1ca.
//
// Solidity: function removeLiquidity(address recipient, uint256 subaccount, (uint32[],uint128[]) params) returns(uint256 tokenAOut, uint256 tokenBOut)
func (_MaverickV2Pool *MaverickV2PoolSession) RemoveLiquidity(recipient common.Address, subaccount *big.Int, params IMaverickV2PoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.RemoveLiquidity(&_MaverickV2Pool.TransactOpts, recipient, subaccount, params)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xf957f1ca.
//
// Solidity: function removeLiquidity(address recipient, uint256 subaccount, (uint32[],uint128[]) params) returns(uint256 tokenAOut, uint256 tokenBOut)
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) RemoveLiquidity(recipient common.Address, subaccount *big.Int, params IMaverickV2PoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.RemoveLiquidity(&_MaverickV2Pool.TransactOpts, recipient, subaccount, params)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 , uint256 ) returns()
func (_MaverickV2Pool *MaverickV2PoolTransactor) SetFee(opts *bind.TransactOpts, arg0 *big.Int, arg1 *big.Int) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "setFee", arg0, arg1)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 , uint256 ) returns()
func (_MaverickV2Pool *MaverickV2PoolSession) SetFee(arg0 *big.Int, arg1 *big.Int) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.SetFee(&_MaverickV2Pool.TransactOpts, arg0, arg1)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 , uint256 ) returns()
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) SetFee(arg0 *big.Int, arg1 *big.Int) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.SetFee(&_MaverickV2Pool.TransactOpts, arg0, arg1)
}

// Swap is a paid mutator transaction binding the contract method 0x3eece7db.
//
// Solidity: function swap(address recipient, (uint256,bool,bool,int32) params, bytes data) returns(uint256 amountIn, uint256 amountOut)
func (_MaverickV2Pool *MaverickV2PoolTransactor) Swap(opts *bind.TransactOpts, recipient common.Address, params IMaverickV2PoolSwapParams, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.contract.Transact(opts, "swap", recipient, params, data)
}

// Swap is a paid mutator transaction binding the contract method 0x3eece7db.
//
// Solidity: function swap(address recipient, (uint256,bool,bool,int32) params, bytes data) returns(uint256 amountIn, uint256 amountOut)
func (_MaverickV2Pool *MaverickV2PoolSession) Swap(recipient common.Address, params IMaverickV2PoolSwapParams, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.Swap(&_MaverickV2Pool.TransactOpts, recipient, params, data)
}

// Swap is a paid mutator transaction binding the contract method 0x3eece7db.
//
// Solidity: function swap(address recipient, (uint256,bool,bool,int32) params, bytes data) returns(uint256 amountIn, uint256 amountOut)
func (_MaverickV2Pool *MaverickV2PoolTransactorSession) Swap(recipient common.Address, params IMaverickV2PoolSwapParams, data []byte) (*types.Transaction, error) {
	return _MaverickV2Pool.Contract.Swap(&_MaverickV2Pool.TransactOpts, recipient, params, data)
}

// MaverickV2PoolPoolAddLiquidityIterator is returned from FilterPoolAddLiquidity and is used to iterate over the raw logs and unpacked data for PoolAddLiquidity events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolAddLiquidityIterator struct {
	Event *MaverickV2PoolPoolAddLiquidity // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolAddLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolAddLiquidity)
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
		it.Event = new(MaverickV2PoolPoolAddLiquidity)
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
func (it *MaverickV2PoolPoolAddLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolAddLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolAddLiquidity represents a PoolAddLiquidity event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolAddLiquidity struct {
	Sender       common.Address
	Recipient    common.Address
	Subaccount   *big.Int
	Params       IMaverickV2PoolAddLiquidityParams
	TokenAAmount *big.Int
	TokenBAmount *big.Int
	BinIds       []uint32
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolAddLiquidity is a free log retrieval operation binding the contract event 0x16768f4ecc93786618270641524e6209d40480302598062adee1bf55a3e7da29.
//
// Solidity: event PoolAddLiquidity(address sender, address recipient, uint256 subaccount, (uint8,int32[],uint128[]) params, uint256 tokenAAmount, uint256 tokenBAmount, uint32[] binIds)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolAddLiquidity(opts *bind.FilterOpts) (*MaverickV2PoolPoolAddLiquidityIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolAddLiquidity")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolAddLiquidityIterator{contract: _MaverickV2Pool.contract, event: "PoolAddLiquidity", logs: logs, sub: sub}, nil
}

// WatchPoolAddLiquidity is a free log subscription operation binding the contract event 0x16768f4ecc93786618270641524e6209d40480302598062adee1bf55a3e7da29.
//
// Solidity: event PoolAddLiquidity(address sender, address recipient, uint256 subaccount, (uint8,int32[],uint128[]) params, uint256 tokenAAmount, uint256 tokenBAmount, uint32[] binIds)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolAddLiquidity(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolAddLiquidity) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolAddLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolAddLiquidity)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolAddLiquidity", log); err != nil {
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

// ParsePoolAddLiquidity is a log parse operation binding the contract event 0x16768f4ecc93786618270641524e6209d40480302598062adee1bf55a3e7da29.
//
// Solidity: event PoolAddLiquidity(address sender, address recipient, uint256 subaccount, (uint8,int32[],uint128[]) params, uint256 tokenAAmount, uint256 tokenBAmount, uint32[] binIds)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolAddLiquidity(log types.Log) (*MaverickV2PoolPoolAddLiquidity, error) {
	event := new(MaverickV2PoolPoolAddLiquidity)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolAddLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolMigrateBinsUpStackIterator is returned from FilterPoolMigrateBinsUpStack and is used to iterate over the raw logs and unpacked data for PoolMigrateBinsUpStack events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolMigrateBinsUpStackIterator struct {
	Event *MaverickV2PoolPoolMigrateBinsUpStack // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolMigrateBinsUpStackIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolMigrateBinsUpStack)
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
		it.Event = new(MaverickV2PoolPoolMigrateBinsUpStack)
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
func (it *MaverickV2PoolPoolMigrateBinsUpStackIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolMigrateBinsUpStackIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolMigrateBinsUpStack represents a PoolMigrateBinsUpStack event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolMigrateBinsUpStack struct {
	Sender       common.Address
	BinId        uint32
	MaxRecursion uint32
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolMigrateBinsUpStack is a free log retrieval operation binding the contract event 0xb9e7c5717a96d75cf9579180589569b4b4ebd97dcd89d240c3126b85b0b550ba.
//
// Solidity: event PoolMigrateBinsUpStack(address sender, uint32 binId, uint32 maxRecursion)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolMigrateBinsUpStack(opts *bind.FilterOpts) (*MaverickV2PoolPoolMigrateBinsUpStackIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolMigrateBinsUpStack")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolMigrateBinsUpStackIterator{contract: _MaverickV2Pool.contract, event: "PoolMigrateBinsUpStack", logs: logs, sub: sub}, nil
}

// WatchPoolMigrateBinsUpStack is a free log subscription operation binding the contract event 0xb9e7c5717a96d75cf9579180589569b4b4ebd97dcd89d240c3126b85b0b550ba.
//
// Solidity: event PoolMigrateBinsUpStack(address sender, uint32 binId, uint32 maxRecursion)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolMigrateBinsUpStack(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolMigrateBinsUpStack) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolMigrateBinsUpStack")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolMigrateBinsUpStack)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolMigrateBinsUpStack", log); err != nil {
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

// ParsePoolMigrateBinsUpStack is a log parse operation binding the contract event 0xb9e7c5717a96d75cf9579180589569b4b4ebd97dcd89d240c3126b85b0b550ba.
//
// Solidity: event PoolMigrateBinsUpStack(address sender, uint32 binId, uint32 maxRecursion)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolMigrateBinsUpStack(log types.Log) (*MaverickV2PoolPoolMigrateBinsUpStack, error) {
	event := new(MaverickV2PoolPoolMigrateBinsUpStack)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolMigrateBinsUpStack", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolProtocolFeeCollectedIterator is returned from FilterPoolProtocolFeeCollected and is used to iterate over the raw logs and unpacked data for PoolProtocolFeeCollected events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolProtocolFeeCollectedIterator struct {
	Event *MaverickV2PoolPoolProtocolFeeCollected // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolProtocolFeeCollectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolProtocolFeeCollected)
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
		it.Event = new(MaverickV2PoolPoolProtocolFeeCollected)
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
func (it *MaverickV2PoolPoolProtocolFeeCollectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolProtocolFeeCollectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolProtocolFeeCollected represents a PoolProtocolFeeCollected event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolProtocolFeeCollected struct {
	FeeCollected *big.Int
	IsTokenA     bool
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolProtocolFeeCollected is a free log retrieval operation binding the contract event 0x785d1ffef85680b17b93a2322f3b76824d2a10eb1354b5981421fe10dfd5b75f.
//
// Solidity: event PoolProtocolFeeCollected(uint256 feeCollected, bool isTokenA)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolProtocolFeeCollected(opts *bind.FilterOpts) (*MaverickV2PoolPoolProtocolFeeCollectedIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolProtocolFeeCollected")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolProtocolFeeCollectedIterator{contract: _MaverickV2Pool.contract, event: "PoolProtocolFeeCollected", logs: logs, sub: sub}, nil
}

// WatchPoolProtocolFeeCollected is a free log subscription operation binding the contract event 0x785d1ffef85680b17b93a2322f3b76824d2a10eb1354b5981421fe10dfd5b75f.
//
// Solidity: event PoolProtocolFeeCollected(uint256 feeCollected, bool isTokenA)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolProtocolFeeCollected(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolProtocolFeeCollected) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolProtocolFeeCollected")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolProtocolFeeCollected)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolProtocolFeeCollected", log); err != nil {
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

// ParsePoolProtocolFeeCollected is a log parse operation binding the contract event 0x785d1ffef85680b17b93a2322f3b76824d2a10eb1354b5981421fe10dfd5b75f.
//
// Solidity: event PoolProtocolFeeCollected(uint256 feeCollected, bool isTokenA)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolProtocolFeeCollected(log types.Log) (*MaverickV2PoolPoolProtocolFeeCollected, error) {
	event := new(MaverickV2PoolPoolProtocolFeeCollected)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolProtocolFeeCollected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolRemoveLiquidityIterator is returned from FilterPoolRemoveLiquidity and is used to iterate over the raw logs and unpacked data for PoolRemoveLiquidity events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolRemoveLiquidityIterator struct {
	Event *MaverickV2PoolPoolRemoveLiquidity // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolRemoveLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolRemoveLiquidity)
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
		it.Event = new(MaverickV2PoolPoolRemoveLiquidity)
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
func (it *MaverickV2PoolPoolRemoveLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolRemoveLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolRemoveLiquidity represents a PoolRemoveLiquidity event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolRemoveLiquidity struct {
	Sender     common.Address
	Recipient  common.Address
	Subaccount *big.Int
	Params     IMaverickV2PoolRemoveLiquidityParams
	TokenAOut  *big.Int
	TokenBOut  *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterPoolRemoveLiquidity is a free log retrieval operation binding the contract event 0x022484d9ab07e2ea8d2f868574c16404cf7fc639be80032dc1e9a1641bdd2eb1.
//
// Solidity: event PoolRemoveLiquidity(address sender, address recipient, uint256 subaccount, (uint32[],uint128[]) params, uint256 tokenAOut, uint256 tokenBOut)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolRemoveLiquidity(opts *bind.FilterOpts) (*MaverickV2PoolPoolRemoveLiquidityIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolRemoveLiquidity")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolRemoveLiquidityIterator{contract: _MaverickV2Pool.contract, event: "PoolRemoveLiquidity", logs: logs, sub: sub}, nil
}

// WatchPoolRemoveLiquidity is a free log subscription operation binding the contract event 0x022484d9ab07e2ea8d2f868574c16404cf7fc639be80032dc1e9a1641bdd2eb1.
//
// Solidity: event PoolRemoveLiquidity(address sender, address recipient, uint256 subaccount, (uint32[],uint128[]) params, uint256 tokenAOut, uint256 tokenBOut)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolRemoveLiquidity(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolRemoveLiquidity) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolRemoveLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolRemoveLiquidity)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolRemoveLiquidity", log); err != nil {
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

// ParsePoolRemoveLiquidity is a log parse operation binding the contract event 0x022484d9ab07e2ea8d2f868574c16404cf7fc639be80032dc1e9a1641bdd2eb1.
//
// Solidity: event PoolRemoveLiquidity(address sender, address recipient, uint256 subaccount, (uint32[],uint128[]) params, uint256 tokenAOut, uint256 tokenBOut)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolRemoveLiquidity(log types.Log) (*MaverickV2PoolPoolRemoveLiquidity, error) {
	event := new(MaverickV2PoolPoolRemoveLiquidity)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolRemoveLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolSetLendingFeeRateIterator is returned from FilterPoolSetLendingFeeRate and is used to iterate over the raw logs and unpacked data for PoolSetLendingFeeRate events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSetLendingFeeRateIterator struct {
	Event *MaverickV2PoolPoolSetLendingFeeRate // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolSetLendingFeeRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolSetLendingFeeRate)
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
		it.Event = new(MaverickV2PoolPoolSetLendingFeeRate)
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
func (it *MaverickV2PoolPoolSetLendingFeeRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolSetLendingFeeRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolSetLendingFeeRate represents a PoolSetLendingFeeRate event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSetLendingFeeRate struct {
	LendingFeeRateD18 *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterPoolSetLendingFeeRate is a free log retrieval operation binding the contract event 0x08a624f7710ba1e5c0376921a23d2d2a6757600ccda611a1615a57d1cff218e2.
//
// Solidity: event PoolSetLendingFeeRate(uint256 lendingFeeRateD18)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolSetLendingFeeRate(opts *bind.FilterOpts) (*MaverickV2PoolPoolSetLendingFeeRateIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolSetLendingFeeRate")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolSetLendingFeeRateIterator{contract: _MaverickV2Pool.contract, event: "PoolSetLendingFeeRate", logs: logs, sub: sub}, nil
}

// WatchPoolSetLendingFeeRate is a free log subscription operation binding the contract event 0x08a624f7710ba1e5c0376921a23d2d2a6757600ccda611a1615a57d1cff218e2.
//
// Solidity: event PoolSetLendingFeeRate(uint256 lendingFeeRateD18)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolSetLendingFeeRate(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolSetLendingFeeRate) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolSetLendingFeeRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolSetLendingFeeRate)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSetLendingFeeRate", log); err != nil {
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

// ParsePoolSetLendingFeeRate is a log parse operation binding the contract event 0x08a624f7710ba1e5c0376921a23d2d2a6757600ccda611a1615a57d1cff218e2.
//
// Solidity: event PoolSetLendingFeeRate(uint256 lendingFeeRateD18)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolSetLendingFeeRate(log types.Log) (*MaverickV2PoolPoolSetLendingFeeRate, error) {
	event := new(MaverickV2PoolPoolSetLendingFeeRate)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSetLendingFeeRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolSetProtocolFeeRatioIterator is returned from FilterPoolSetProtocolFeeRatio and is used to iterate over the raw logs and unpacked data for PoolSetProtocolFeeRatio events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSetProtocolFeeRatioIterator struct {
	Event *MaverickV2PoolPoolSetProtocolFeeRatio // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolSetProtocolFeeRatioIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolSetProtocolFeeRatio)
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
		it.Event = new(MaverickV2PoolPoolSetProtocolFeeRatio)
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
func (it *MaverickV2PoolPoolSetProtocolFeeRatioIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolSetProtocolFeeRatioIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolSetProtocolFeeRatio represents a PoolSetProtocolFeeRatio event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSetProtocolFeeRatio struct {
	ProtocolFeeRatioD3 *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterPoolSetProtocolFeeRatio is a free log retrieval operation binding the contract event 0x8c315eec9a54adc4a7ff999f8b5230281cd9cf25054c184cc427e60bd02368f6.
//
// Solidity: event PoolSetProtocolFeeRatio(uint256 protocolFeeRatioD3)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolSetProtocolFeeRatio(opts *bind.FilterOpts) (*MaverickV2PoolPoolSetProtocolFeeRatioIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolSetProtocolFeeRatio")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolSetProtocolFeeRatioIterator{contract: _MaverickV2Pool.contract, event: "PoolSetProtocolFeeRatio", logs: logs, sub: sub}, nil
}

// WatchPoolSetProtocolFeeRatio is a free log subscription operation binding the contract event 0x8c315eec9a54adc4a7ff999f8b5230281cd9cf25054c184cc427e60bd02368f6.
//
// Solidity: event PoolSetProtocolFeeRatio(uint256 protocolFeeRatioD3)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolSetProtocolFeeRatio(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolSetProtocolFeeRatio) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolSetProtocolFeeRatio")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolSetProtocolFeeRatio)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSetProtocolFeeRatio", log); err != nil {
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

// ParsePoolSetProtocolFeeRatio is a log parse operation binding the contract event 0x8c315eec9a54adc4a7ff999f8b5230281cd9cf25054c184cc427e60bd02368f6.
//
// Solidity: event PoolSetProtocolFeeRatio(uint256 protocolFeeRatioD3)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolSetProtocolFeeRatio(log types.Log) (*MaverickV2PoolPoolSetProtocolFeeRatio, error) {
	event := new(MaverickV2PoolPoolSetProtocolFeeRatio)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSetProtocolFeeRatio", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolSetVariableFeeIterator is returned from FilterPoolSetVariableFee and is used to iterate over the raw logs and unpacked data for PoolSetVariableFee events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSetVariableFeeIterator struct {
	Event *MaverickV2PoolPoolSetVariableFee // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolSetVariableFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolSetVariableFee)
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
		it.Event = new(MaverickV2PoolPoolSetVariableFee)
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
func (it *MaverickV2PoolPoolSetVariableFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolSetVariableFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolSetVariableFee represents a PoolSetVariableFee event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSetVariableFee struct {
	NewFeeAIn *big.Int
	NewFeeBIn *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPoolSetVariableFee is a free log retrieval operation binding the contract event 0x8ce70d54a53997801d36099160d0e5784bb9c06b7a3d6848dcc3433160062f88.
//
// Solidity: event PoolSetVariableFee(uint256 newFeeAIn, uint256 newFeeBIn)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolSetVariableFee(opts *bind.FilterOpts) (*MaverickV2PoolPoolSetVariableFeeIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolSetVariableFee")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolSetVariableFeeIterator{contract: _MaverickV2Pool.contract, event: "PoolSetVariableFee", logs: logs, sub: sub}, nil
}

// WatchPoolSetVariableFee is a free log subscription operation binding the contract event 0x8ce70d54a53997801d36099160d0e5784bb9c06b7a3d6848dcc3433160062f88.
//
// Solidity: event PoolSetVariableFee(uint256 newFeeAIn, uint256 newFeeBIn)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolSetVariableFee(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolSetVariableFee) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolSetVariableFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolSetVariableFee)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSetVariableFee", log); err != nil {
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

// ParsePoolSetVariableFee is a log parse operation binding the contract event 0x8ce70d54a53997801d36099160d0e5784bb9c06b7a3d6848dcc3433160062f88.
//
// Solidity: event PoolSetVariableFee(uint256 newFeeAIn, uint256 newFeeBIn)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolSetVariableFee(log types.Log) (*MaverickV2PoolPoolSetVariableFee, error) {
	event := new(MaverickV2PoolPoolSetVariableFee)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSetVariableFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2PoolPoolSwapIterator is returned from FilterPoolSwap and is used to iterate over the raw logs and unpacked data for PoolSwap events raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSwapIterator struct {
	Event *MaverickV2PoolPoolSwap // Event containing the contract specifics and raw log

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
func (it *MaverickV2PoolPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2PoolPoolSwap)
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
		it.Event = new(MaverickV2PoolPoolSwap)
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
func (it *MaverickV2PoolPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2PoolPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2PoolPoolSwap represents a PoolSwap event raised by the MaverickV2Pool contract.
type MaverickV2PoolPoolSwap struct {
	Sender    common.Address
	Recipient common.Address
	Params    IMaverickV2PoolSwapParams
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPoolSwap is a free log retrieval operation binding the contract event 0x103ed084e94a44c8f5f6ba8e3011507c41063177e29949083c439777d8d63f60.
//
// Solidity: event PoolSwap(address sender, address recipient, (uint256,bool,bool,int32) params, uint256 amountIn, uint256 amountOut)
func (_MaverickV2Pool *MaverickV2PoolFilterer) FilterPoolSwap(opts *bind.FilterOpts) (*MaverickV2PoolPoolSwapIterator, error) {

	logs, sub, err := _MaverickV2Pool.contract.FilterLogs(opts, "PoolSwap")
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolPoolSwapIterator{contract: _MaverickV2Pool.contract, event: "PoolSwap", logs: logs, sub: sub}, nil
}

// WatchPoolSwap is a free log subscription operation binding the contract event 0x103ed084e94a44c8f5f6ba8e3011507c41063177e29949083c439777d8d63f60.
//
// Solidity: event PoolSwap(address sender, address recipient, (uint256,bool,bool,int32) params, uint256 amountIn, uint256 amountOut)
func (_MaverickV2Pool *MaverickV2PoolFilterer) WatchPoolSwap(opts *bind.WatchOpts, sink chan<- *MaverickV2PoolPoolSwap) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Pool.contract.WatchLogs(opts, "PoolSwap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2PoolPoolSwap)
				if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSwap", log); err != nil {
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

// ParsePoolSwap is a log parse operation binding the contract event 0x103ed084e94a44c8f5f6ba8e3011507c41063177e29949083c439777d8d63f60.
//
// Solidity: event PoolSwap(address sender, address recipient, (uint256,bool,bool,int32) params, uint256 amountIn, uint256 amountOut)
func (_MaverickV2Pool *MaverickV2PoolFilterer) ParsePoolSwap(log types.Log) (*MaverickV2PoolPoolSwap, error) {
	event := new(MaverickV2PoolPoolSwap)
	if err := _MaverickV2Pool.contract.UnpackLog(event, "PoolSwap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
