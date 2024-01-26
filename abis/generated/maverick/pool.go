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

// IPoolAddLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IPoolAddLiquidityParams struct {
	Kind    uint8
	Pos     int32
	IsDelta bool
	DeltaA  *big.Int
	DeltaB  *big.Int
}

// IPoolBinDelta is an auto generated low-level Go binding around an user-defined struct.
type IPoolBinDelta struct {
	DeltaA         *big.Int
	DeltaB         *big.Int
	DeltaLpBalance *big.Int
	BinId          *big.Int
	Kind           uint8
	LowerTick      int32
	IsActive       bool
}

// IPoolBinState is an auto generated low-level Go binding around an user-defined struct.
type IPoolBinState struct {
	ReserveA        *big.Int
	ReserveB        *big.Int
	MergeBinBalance *big.Int
	MergeId         *big.Int
	TotalSupply     *big.Int
	Kind            uint8
	LowerTick       int32
}

// IPoolRemoveLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IPoolRemoveLiquidityParams struct {
	BinId  *big.Int
	Amount *big.Int
}

// IPoolState is an auto generated low-level Go binding around an user-defined struct.
type IPoolState struct {
	ActiveTick       int32
	Status           uint8
	BinCounter       *big.Int
	ProtocolFeeRatio uint64
}

// IPoolTwaState is an auto generated low-level Go binding around an user-defined struct.
type IPoolTwaState struct {
	Twa           *big.Int
	Value         *big.Int
	LastTimestamp uint64
}

// MaverickPoolMetaData contains all meta data concerning the MaverickPool contract.
var MaverickPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_tickSpacing\",\"type\":\"uint256\"},{\"internalType\":\"int32\",\"name\":\"_activeTick\",\"type\":\"int32\"},{\"internalType\":\"int256\",\"name\":\"_lookback\",\"type\":\"int256\"},{\"internalType\":\"uint64\",\"name\":\"_protocolFeeRatio\",\"type\":\"uint64\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_tokenAScale\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_tokenBScale\",\"type\":\"uint256\"},{\"internalType\":\"contractIPosition\",\"name\":\"_position\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"PRBMathUD60x18__SqrtOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"prod1\",\"type\":\"uint256\"}],\"name\":\"PRBMath__MulDivFixedPointOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"prod1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"PRBMath__MulDivOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PRBMath__MulDivSignedInputTooSmall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"rAbs\",\"type\":\"uint256\"}],\"name\":\"PRBMath__MulDivSignedOverflow\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"deltaA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"deltaB\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"deltaLpBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isActive\",\"type\":\"bool\"}],\"indexed\":false,\"internalType\":\"structIPool.BinDelta[]\",\"name\":\"binDeltas\",\"type\":\"tuple[]\"}],\"name\":\"AddLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"mergeId\",\"type\":\"uint128\"}],\"name\":\"BinMerged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"previousTick\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"newTick\",\"type\":\"int128\"}],\"name\":\"BinMoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"maxRecursion\",\"type\":\"uint32\"}],\"name\":\"MigrateBinsUpStack\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isTokenA\",\"type\":\"bool\"}],\"name\":\"ProtocolFeeCollected\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"deltaA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"deltaB\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"deltaLpBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isActive\",\"type\":\"bool\"}],\"indexed\":false,\"internalType\":\"structIPool.BinDelta[]\",\"name\":\"binDeltas\",\"type\":\"tuple[]\"}],\"name\":\"RemoveLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolFee\",\"type\":\"uint256\"}],\"name\":\"SetProtocolFeeRatio\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"tokenAIn\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"exactOutput\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromTokenId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toTokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"indexed\":false,\"internalType\":\"structIPool.RemoveLiquidityParams[]\",\"name\":\"params\",\"type\":\"tuple[]\"}],\"name\":\"TransferLiquidity\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"pos\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isDelta\",\"type\":\"bool\"},{\"internalType\":\"uint128\",\"name\":\"deltaA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"deltaB\",\"type\":\"uint128\"}],\"internalType\":\"structIPool.AddLiquidityParams[]\",\"name\":\"params\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"addLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenBAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"deltaA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"deltaB\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"deltaLpBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isActive\",\"type\":\"bool\"}],\"internalType\":\"structIPool.BinDelta[]\",\"name\":\"binDeltas\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"action\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"val\",\"type\":\"uint64\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"adminAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lpToken\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"binBalanceA\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"binBalanceB\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int32\",\"name\":\"\",\"type\":\"int32\"}],\"name\":\"binMap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int32\",\"name\":\"\",\"type\":\"int32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"binPositions\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"contractIFactory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"}],\"name\":\"getBin\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"mergeBinBalance\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"mergeId\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"}],\"internalType\":\"structIPool.BinState\",\"name\":\"bin\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentTwa\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getState\",\"outputs\":[{\"components\":[{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint128\",\"name\":\"binCounter\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"protocolFeeRatio\",\"type\":\"uint64\"}],\"internalType\":\"structIPool.State\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTwa\",\"outputs\":[{\"components\":[{\"internalType\":\"int96\",\"name\":\"twa\",\"type\":\"int96\"},{\"internalType\":\"int96\",\"name\":\"value\",\"type\":\"int96\"},{\"internalType\":\"uint64\",\"name\":\"lastTimestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIPool.TwaState\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lookback\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint32\",\"name\":\"maxRecursion\",\"type\":\"uint32\"}],\"name\":\"migrateBinUpStack\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"internalType\":\"structIPool.RemoveLiquidityParams[]\",\"name\":\"params\",\"type\":\"tuple[]\"}],\"name\":\"removeLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenBOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"deltaA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"deltaB\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"deltaLpBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isActive\",\"type\":\"bool\"}],\"internalType\":\"structIPool.BinDelta[]\",\"name\":\"binDeltas\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"tokenAIn\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exactOutput\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"sqrtPriceLimit\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tickSpacing\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenA\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenAScale\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenB\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenBScale\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"fromTokenId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toTokenId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"internalType\":\"structIPool.RemoveLiquidityParams[]\",\"name\":\"params\",\"type\":\"tuple[]\"}],\"name\":\"transferLiquidity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"twa\",\"outputs\":[{\"internalType\":\"int96\",\"name\":\"twa\",\"type\":\"int96\"},{\"internalType\":\"int96\",\"name\":\"value\",\"type\":\"int96\"},{\"internalType\":\"uint64\",\"name\":\"lastTimestamp\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MaverickPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use MaverickPoolMetaData.ABI instead.
var MaverickPoolABI = MaverickPoolMetaData.ABI

// MaverickPool is an auto generated Go binding around an Ethereum contract.
type MaverickPool struct {
	MaverickPoolCaller     // Read-only binding to the contract
	MaverickPoolTransactor // Write-only binding to the contract
	MaverickPoolFilterer   // Log filterer for contract events
}

// MaverickPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type MaverickPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MaverickPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MaverickPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MaverickPoolSession struct {
	Contract     *MaverickPool     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MaverickPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MaverickPoolCallerSession struct {
	Contract *MaverickPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// MaverickPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MaverickPoolTransactorSession struct {
	Contract     *MaverickPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// MaverickPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type MaverickPoolRaw struct {
	Contract *MaverickPool // Generic contract binding to access the raw methods on
}

// MaverickPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MaverickPoolCallerRaw struct {
	Contract *MaverickPoolCaller // Generic read-only contract binding to access the raw methods on
}

// MaverickPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MaverickPoolTransactorRaw struct {
	Contract *MaverickPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMaverickPool creates a new instance of MaverickPool, bound to a specific deployed contract.
func NewMaverickPool(address common.Address, backend bind.ContractBackend) (*MaverickPool, error) {
	contract, err := bindMaverickPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MaverickPool{MaverickPoolCaller: MaverickPoolCaller{contract: contract}, MaverickPoolTransactor: MaverickPoolTransactor{contract: contract}, MaverickPoolFilterer: MaverickPoolFilterer{contract: contract}}, nil
}

// NewMaverickPoolCaller creates a new read-only instance of MaverickPool, bound to a specific deployed contract.
func NewMaverickPoolCaller(address common.Address, caller bind.ContractCaller) (*MaverickPoolCaller, error) {
	contract, err := bindMaverickPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolCaller{contract: contract}, nil
}

// NewMaverickPoolTransactor creates a new write-only instance of MaverickPool, bound to a specific deployed contract.
func NewMaverickPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*MaverickPoolTransactor, error) {
	contract, err := bindMaverickPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolTransactor{contract: contract}, nil
}

// NewMaverickPoolFilterer creates a new log filterer instance of MaverickPool, bound to a specific deployed contract.
func NewMaverickPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*MaverickPoolFilterer, error) {
	contract, err := bindMaverickPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolFilterer{contract: contract}, nil
}

// bindMaverickPool binds a generic wrapper to an already deployed contract.
func bindMaverickPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MaverickPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickPool *MaverickPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickPool.Contract.MaverickPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickPool *MaverickPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickPool.Contract.MaverickPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickPool *MaverickPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickPool.Contract.MaverickPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickPool *MaverickPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickPool *MaverickPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickPool *MaverickPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickPool.Contract.contract.Transact(opts, method, params...)
}

// BalanceOf is a free data retrieval call binding the contract method 0x6da3bf8b.
//
// Solidity: function balanceOf(uint256 tokenId, uint128 binId) view returns(uint256 lpToken)
func (_MaverickPool *MaverickPoolCaller) BalanceOf(opts *bind.CallOpts, tokenId *big.Int, binId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "balanceOf", tokenId, binId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x6da3bf8b.
//
// Solidity: function balanceOf(uint256 tokenId, uint128 binId) view returns(uint256 lpToken)
func (_MaverickPool *MaverickPoolSession) BalanceOf(tokenId *big.Int, binId *big.Int) (*big.Int, error) {
	return _MaverickPool.Contract.BalanceOf(&_MaverickPool.CallOpts, tokenId, binId)
}

// BalanceOf is a free data retrieval call binding the contract method 0x6da3bf8b.
//
// Solidity: function balanceOf(uint256 tokenId, uint128 binId) view returns(uint256 lpToken)
func (_MaverickPool *MaverickPoolCallerSession) BalanceOf(tokenId *big.Int, binId *big.Int) (*big.Int, error) {
	return _MaverickPool.Contract.BalanceOf(&_MaverickPool.CallOpts, tokenId, binId)
}

// BinBalanceA is a free data retrieval call binding the contract method 0x75bbbd73.
//
// Solidity: function binBalanceA() view returns(uint128)
func (_MaverickPool *MaverickPoolCaller) BinBalanceA(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "binBalanceA")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BinBalanceA is a free data retrieval call binding the contract method 0x75bbbd73.
//
// Solidity: function binBalanceA() view returns(uint128)
func (_MaverickPool *MaverickPoolSession) BinBalanceA() (*big.Int, error) {
	return _MaverickPool.Contract.BinBalanceA(&_MaverickPool.CallOpts)
}

// BinBalanceA is a free data retrieval call binding the contract method 0x75bbbd73.
//
// Solidity: function binBalanceA() view returns(uint128)
func (_MaverickPool *MaverickPoolCallerSession) BinBalanceA() (*big.Int, error) {
	return _MaverickPool.Contract.BinBalanceA(&_MaverickPool.CallOpts)
}

// BinBalanceB is a free data retrieval call binding the contract method 0xfa158509.
//
// Solidity: function binBalanceB() view returns(uint128)
func (_MaverickPool *MaverickPoolCaller) BinBalanceB(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "binBalanceB")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BinBalanceB is a free data retrieval call binding the contract method 0xfa158509.
//
// Solidity: function binBalanceB() view returns(uint128)
func (_MaverickPool *MaverickPoolSession) BinBalanceB() (*big.Int, error) {
	return _MaverickPool.Contract.BinBalanceB(&_MaverickPool.CallOpts)
}

// BinBalanceB is a free data retrieval call binding the contract method 0xfa158509.
//
// Solidity: function binBalanceB() view returns(uint128)
func (_MaverickPool *MaverickPoolCallerSession) BinBalanceB() (*big.Int, error) {
	return _MaverickPool.Contract.BinBalanceB(&_MaverickPool.CallOpts)
}

// BinMap is a free data retrieval call binding the contract method 0xa2ba172f.
//
// Solidity: function binMap(int32 ) view returns(uint256)
func (_MaverickPool *MaverickPoolCaller) BinMap(opts *bind.CallOpts, arg0 int32) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "binMap", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BinMap is a free data retrieval call binding the contract method 0xa2ba172f.
//
// Solidity: function binMap(int32 ) view returns(uint256)
func (_MaverickPool *MaverickPoolSession) BinMap(arg0 int32) (*big.Int, error) {
	return _MaverickPool.Contract.BinMap(&_MaverickPool.CallOpts, arg0)
}

// BinMap is a free data retrieval call binding the contract method 0xa2ba172f.
//
// Solidity: function binMap(int32 ) view returns(uint256)
func (_MaverickPool *MaverickPoolCallerSession) BinMap(arg0 int32) (*big.Int, error) {
	return _MaverickPool.Contract.BinMap(&_MaverickPool.CallOpts, arg0)
}

// BinPositions is a free data retrieval call binding the contract method 0x83f9c632.
//
// Solidity: function binPositions(int32 , uint256 ) view returns(uint128)
func (_MaverickPool *MaverickPoolCaller) BinPositions(opts *bind.CallOpts, arg0 int32, arg1 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "binPositions", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BinPositions is a free data retrieval call binding the contract method 0x83f9c632.
//
// Solidity: function binPositions(int32 , uint256 ) view returns(uint128)
func (_MaverickPool *MaverickPoolSession) BinPositions(arg0 int32, arg1 *big.Int) (*big.Int, error) {
	return _MaverickPool.Contract.BinPositions(&_MaverickPool.CallOpts, arg0, arg1)
}

// BinPositions is a free data retrieval call binding the contract method 0x83f9c632.
//
// Solidity: function binPositions(int32 , uint256 ) view returns(uint128)
func (_MaverickPool *MaverickPoolCallerSession) BinPositions(arg0 int32, arg1 *big.Int) (*big.Int, error) {
	return _MaverickPool.Contract.BinPositions(&_MaverickPool.CallOpts, arg0, arg1)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MaverickPool *MaverickPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MaverickPool *MaverickPoolSession) Factory() (common.Address, error) {
	return _MaverickPool.Contract.Factory(&_MaverickPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MaverickPool *MaverickPoolCallerSession) Factory() (common.Address, error) {
	return _MaverickPool.Contract.Factory(&_MaverickPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MaverickPool *MaverickPoolCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MaverickPool *MaverickPoolSession) Fee() (*big.Int, error) {
	return _MaverickPool.Contract.Fee(&_MaverickPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MaverickPool *MaverickPoolCallerSession) Fee() (*big.Int, error) {
	return _MaverickPool.Contract.Fee(&_MaverickPool.CallOpts)
}

// GetBin is a free data retrieval call binding the contract method 0x44a185bb.
//
// Solidity: function getBin(uint128 binId) view returns((uint128,uint128,uint128,uint128,uint128,uint8,int32) bin)
func (_MaverickPool *MaverickPoolCaller) GetBin(opts *bind.CallOpts, binId *big.Int) (IPoolBinState, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "getBin", binId)

	if err != nil {
		return *new(IPoolBinState), err
	}

	out0 := *abi.ConvertType(out[0], new(IPoolBinState)).(*IPoolBinState)

	return out0, err

}

// GetBin is a free data retrieval call binding the contract method 0x44a185bb.
//
// Solidity: function getBin(uint128 binId) view returns((uint128,uint128,uint128,uint128,uint128,uint8,int32) bin)
func (_MaverickPool *MaverickPoolSession) GetBin(binId *big.Int) (IPoolBinState, error) {
	return _MaverickPool.Contract.GetBin(&_MaverickPool.CallOpts, binId)
}

// GetBin is a free data retrieval call binding the contract method 0x44a185bb.
//
// Solidity: function getBin(uint128 binId) view returns((uint128,uint128,uint128,uint128,uint128,uint8,int32) bin)
func (_MaverickPool *MaverickPoolCallerSession) GetBin(binId *big.Int) (IPoolBinState, error) {
	return _MaverickPool.Contract.GetBin(&_MaverickPool.CallOpts, binId)
}

// GetCurrentTwa is a free data retrieval call binding the contract method 0xd3d3861a.
//
// Solidity: function getCurrentTwa() view returns(int256)
func (_MaverickPool *MaverickPoolCaller) GetCurrentTwa(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "getCurrentTwa")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentTwa is a free data retrieval call binding the contract method 0xd3d3861a.
//
// Solidity: function getCurrentTwa() view returns(int256)
func (_MaverickPool *MaverickPoolSession) GetCurrentTwa() (*big.Int, error) {
	return _MaverickPool.Contract.GetCurrentTwa(&_MaverickPool.CallOpts)
}

// GetCurrentTwa is a free data retrieval call binding the contract method 0xd3d3861a.
//
// Solidity: function getCurrentTwa() view returns(int256)
func (_MaverickPool *MaverickPoolCallerSession) GetCurrentTwa() (*big.Int, error) {
	return _MaverickPool.Contract.GetCurrentTwa(&_MaverickPool.CallOpts)
}

// GetState is a free data retrieval call binding the contract method 0x1865c57d.
//
// Solidity: function getState() view returns((int32,uint8,uint128,uint64))
func (_MaverickPool *MaverickPoolCaller) GetState(opts *bind.CallOpts) (IPoolState, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "getState")

	if err != nil {
		return *new(IPoolState), err
	}

	out0 := *abi.ConvertType(out[0], new(IPoolState)).(*IPoolState)

	return out0, err

}

// GetState is a free data retrieval call binding the contract method 0x1865c57d.
//
// Solidity: function getState() view returns((int32,uint8,uint128,uint64))
func (_MaverickPool *MaverickPoolSession) GetState() (IPoolState, error) {
	return _MaverickPool.Contract.GetState(&_MaverickPool.CallOpts)
}

// GetState is a free data retrieval call binding the contract method 0x1865c57d.
//
// Solidity: function getState() view returns((int32,uint8,uint128,uint64))
func (_MaverickPool *MaverickPoolCallerSession) GetState() (IPoolState, error) {
	return _MaverickPool.Contract.GetState(&_MaverickPool.CallOpts)
}

// GetTwa is a free data retrieval call binding the contract method 0xa4ed496a.
//
// Solidity: function getTwa() view returns((int96,int96,uint64))
func (_MaverickPool *MaverickPoolCaller) GetTwa(opts *bind.CallOpts) (IPoolTwaState, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "getTwa")

	if err != nil {
		return *new(IPoolTwaState), err
	}

	out0 := *abi.ConvertType(out[0], new(IPoolTwaState)).(*IPoolTwaState)

	return out0, err

}

// GetTwa is a free data retrieval call binding the contract method 0xa4ed496a.
//
// Solidity: function getTwa() view returns((int96,int96,uint64))
func (_MaverickPool *MaverickPoolSession) GetTwa() (IPoolTwaState, error) {
	return _MaverickPool.Contract.GetTwa(&_MaverickPool.CallOpts)
}

// GetTwa is a free data retrieval call binding the contract method 0xa4ed496a.
//
// Solidity: function getTwa() view returns((int96,int96,uint64))
func (_MaverickPool *MaverickPoolCallerSession) GetTwa() (IPoolTwaState, error) {
	return _MaverickPool.Contract.GetTwa(&_MaverickPool.CallOpts)
}

// Lookback is a free data retrieval call binding the contract method 0xebcbd281.
//
// Solidity: function lookback() view returns(int256)
func (_MaverickPool *MaverickPoolCaller) Lookback(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "lookback")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Lookback is a free data retrieval call binding the contract method 0xebcbd281.
//
// Solidity: function lookback() view returns(int256)
func (_MaverickPool *MaverickPoolSession) Lookback() (*big.Int, error) {
	return _MaverickPool.Contract.Lookback(&_MaverickPool.CallOpts)
}

// Lookback is a free data retrieval call binding the contract method 0xebcbd281.
//
// Solidity: function lookback() view returns(int256)
func (_MaverickPool *MaverickPoolCallerSession) Lookback() (*big.Int, error) {
	return _MaverickPool.Contract.Lookback(&_MaverickPool.CallOpts)
}

// TickSpacing is a free data retrieval call binding the contract method 0xd0c93a7c.
//
// Solidity: function tickSpacing() view returns(uint256)
func (_MaverickPool *MaverickPoolCaller) TickSpacing(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "tickSpacing")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TickSpacing is a free data retrieval call binding the contract method 0xd0c93a7c.
//
// Solidity: function tickSpacing() view returns(uint256)
func (_MaverickPool *MaverickPoolSession) TickSpacing() (*big.Int, error) {
	return _MaverickPool.Contract.TickSpacing(&_MaverickPool.CallOpts)
}

// TickSpacing is a free data retrieval call binding the contract method 0xd0c93a7c.
//
// Solidity: function tickSpacing() view returns(uint256)
func (_MaverickPool *MaverickPoolCallerSession) TickSpacing() (*big.Int, error) {
	return _MaverickPool.Contract.TickSpacing(&_MaverickPool.CallOpts)
}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_MaverickPool *MaverickPoolCaller) TokenA(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "tokenA")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_MaverickPool *MaverickPoolSession) TokenA() (common.Address, error) {
	return _MaverickPool.Contract.TokenA(&_MaverickPool.CallOpts)
}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_MaverickPool *MaverickPoolCallerSession) TokenA() (common.Address, error) {
	return _MaverickPool.Contract.TokenA(&_MaverickPool.CallOpts)
}

// TokenAScale is a free data retrieval call binding the contract method 0x3ab72c10.
//
// Solidity: function tokenAScale() view returns(uint256)
func (_MaverickPool *MaverickPoolCaller) TokenAScale(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "tokenAScale")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenAScale is a free data retrieval call binding the contract method 0x3ab72c10.
//
// Solidity: function tokenAScale() view returns(uint256)
func (_MaverickPool *MaverickPoolSession) TokenAScale() (*big.Int, error) {
	return _MaverickPool.Contract.TokenAScale(&_MaverickPool.CallOpts)
}

// TokenAScale is a free data retrieval call binding the contract method 0x3ab72c10.
//
// Solidity: function tokenAScale() view returns(uint256)
func (_MaverickPool *MaverickPoolCallerSession) TokenAScale() (*big.Int, error) {
	return _MaverickPool.Contract.TokenAScale(&_MaverickPool.CallOpts)
}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_MaverickPool *MaverickPoolCaller) TokenB(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "tokenB")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_MaverickPool *MaverickPoolSession) TokenB() (common.Address, error) {
	return _MaverickPool.Contract.TokenB(&_MaverickPool.CallOpts)
}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_MaverickPool *MaverickPoolCallerSession) TokenB() (common.Address, error) {
	return _MaverickPool.Contract.TokenB(&_MaverickPool.CallOpts)
}

// TokenBScale is a free data retrieval call binding the contract method 0x21272d4c.
//
// Solidity: function tokenBScale() view returns(uint256)
func (_MaverickPool *MaverickPoolCaller) TokenBScale(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "tokenBScale")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenBScale is a free data retrieval call binding the contract method 0x21272d4c.
//
// Solidity: function tokenBScale() view returns(uint256)
func (_MaverickPool *MaverickPoolSession) TokenBScale() (*big.Int, error) {
	return _MaverickPool.Contract.TokenBScale(&_MaverickPool.CallOpts)
}

// TokenBScale is a free data retrieval call binding the contract method 0x21272d4c.
//
// Solidity: function tokenBScale() view returns(uint256)
func (_MaverickPool *MaverickPoolCallerSession) TokenBScale() (*big.Int, error) {
	return _MaverickPool.Contract.TokenBScale(&_MaverickPool.CallOpts)
}

// Twa is a free data retrieval call binding the contract method 0x21632255.
//
// Solidity: function twa() view returns(int96 twa, int96 value, uint64 lastTimestamp)
func (_MaverickPool *MaverickPoolCaller) Twa(opts *bind.CallOpts) (struct {
	Twa           *big.Int
	Value         *big.Int
	LastTimestamp uint64
}, error) {
	var out []interface{}
	err := _MaverickPool.contract.Call(opts, &out, "twa")

	outstruct := new(struct {
		Twa           *big.Int
		Value         *big.Int
		LastTimestamp uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Twa = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Value = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LastTimestamp = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// Twa is a free data retrieval call binding the contract method 0x21632255.
//
// Solidity: function twa() view returns(int96 twa, int96 value, uint64 lastTimestamp)
func (_MaverickPool *MaverickPoolSession) Twa() (struct {
	Twa           *big.Int
	Value         *big.Int
	LastTimestamp uint64
}, error) {
	return _MaverickPool.Contract.Twa(&_MaverickPool.CallOpts)
}

// Twa is a free data retrieval call binding the contract method 0x21632255.
//
// Solidity: function twa() view returns(int96 twa, int96 value, uint64 lastTimestamp)
func (_MaverickPool *MaverickPoolCallerSession) Twa() (struct {
	Twa           *big.Int
	Value         *big.Int
	LastTimestamp uint64
}, error) {
	return _MaverickPool.Contract.Twa(&_MaverickPool.CallOpts)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x9d5f20bb.
//
// Solidity: function addLiquidity(uint256 tokenId, (uint8,int32,bool,uint128,uint128)[] params, bytes data) returns(uint256 tokenAAmount, uint256 tokenBAmount, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolTransactor) AddLiquidity(opts *bind.TransactOpts, tokenId *big.Int, params []IPoolAddLiquidityParams, data []byte) (*types.Transaction, error) {
	return _MaverickPool.contract.Transact(opts, "addLiquidity", tokenId, params, data)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x9d5f20bb.
//
// Solidity: function addLiquidity(uint256 tokenId, (uint8,int32,bool,uint128,uint128)[] params, bytes data) returns(uint256 tokenAAmount, uint256 tokenBAmount, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolSession) AddLiquidity(tokenId *big.Int, params []IPoolAddLiquidityParams, data []byte) (*types.Transaction, error) {
	return _MaverickPool.Contract.AddLiquidity(&_MaverickPool.TransactOpts, tokenId, params, data)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x9d5f20bb.
//
// Solidity: function addLiquidity(uint256 tokenId, (uint8,int32,bool,uint128,uint128)[] params, bytes data) returns(uint256 tokenAAmount, uint256 tokenBAmount, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolTransactorSession) AddLiquidity(tokenId *big.Int, params []IPoolAddLiquidityParams, data []byte) (*types.Transaction, error) {
	return _MaverickPool.Contract.AddLiquidity(&_MaverickPool.TransactOpts, tokenId, params, data)
}

// AdminAction is a paid mutator transaction binding the contract method 0x3da704dd.
//
// Solidity: function adminAction(uint256 action, uint64 val, address recipient) returns()
func (_MaverickPool *MaverickPoolTransactor) AdminAction(opts *bind.TransactOpts, action *big.Int, val uint64, recipient common.Address) (*types.Transaction, error) {
	return _MaverickPool.contract.Transact(opts, "adminAction", action, val, recipient)
}

// AdminAction is a paid mutator transaction binding the contract method 0x3da704dd.
//
// Solidity: function adminAction(uint256 action, uint64 val, address recipient) returns()
func (_MaverickPool *MaverickPoolSession) AdminAction(action *big.Int, val uint64, recipient common.Address) (*types.Transaction, error) {
	return _MaverickPool.Contract.AdminAction(&_MaverickPool.TransactOpts, action, val, recipient)
}

// AdminAction is a paid mutator transaction binding the contract method 0x3da704dd.
//
// Solidity: function adminAction(uint256 action, uint64 val, address recipient) returns()
func (_MaverickPool *MaverickPoolTransactorSession) AdminAction(action *big.Int, val uint64, recipient common.Address) (*types.Transaction, error) {
	return _MaverickPool.Contract.AdminAction(&_MaverickPool.TransactOpts, action, val, recipient)
}

// MigrateBinUpStack is a paid mutator transaction binding the contract method 0xc0c5d7fb.
//
// Solidity: function migrateBinUpStack(uint128 binId, uint32 maxRecursion) returns()
func (_MaverickPool *MaverickPoolTransactor) MigrateBinUpStack(opts *bind.TransactOpts, binId *big.Int, maxRecursion uint32) (*types.Transaction, error) {
	return _MaverickPool.contract.Transact(opts, "migrateBinUpStack", binId, maxRecursion)
}

// MigrateBinUpStack is a paid mutator transaction binding the contract method 0xc0c5d7fb.
//
// Solidity: function migrateBinUpStack(uint128 binId, uint32 maxRecursion) returns()
func (_MaverickPool *MaverickPoolSession) MigrateBinUpStack(binId *big.Int, maxRecursion uint32) (*types.Transaction, error) {
	return _MaverickPool.Contract.MigrateBinUpStack(&_MaverickPool.TransactOpts, binId, maxRecursion)
}

// MigrateBinUpStack is a paid mutator transaction binding the contract method 0xc0c5d7fb.
//
// Solidity: function migrateBinUpStack(uint128 binId, uint32 maxRecursion) returns()
func (_MaverickPool *MaverickPoolTransactorSession) MigrateBinUpStack(binId *big.Int, maxRecursion uint32) (*types.Transaction, error) {
	return _MaverickPool.Contract.MigrateBinUpStack(&_MaverickPool.TransactOpts, binId, maxRecursion)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0x57c8c7b0.
//
// Solidity: function removeLiquidity(address recipient, uint256 tokenId, (uint128,uint128)[] params) returns(uint256 tokenAOut, uint256 tokenBOut, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolTransactor) RemoveLiquidity(opts *bind.TransactOpts, recipient common.Address, tokenId *big.Int, params []IPoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickPool.contract.Transact(opts, "removeLiquidity", recipient, tokenId, params)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0x57c8c7b0.
//
// Solidity: function removeLiquidity(address recipient, uint256 tokenId, (uint128,uint128)[] params) returns(uint256 tokenAOut, uint256 tokenBOut, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolSession) RemoveLiquidity(recipient common.Address, tokenId *big.Int, params []IPoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickPool.Contract.RemoveLiquidity(&_MaverickPool.TransactOpts, recipient, tokenId, params)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0x57c8c7b0.
//
// Solidity: function removeLiquidity(address recipient, uint256 tokenId, (uint128,uint128)[] params) returns(uint256 tokenAOut, uint256 tokenBOut, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolTransactorSession) RemoveLiquidity(recipient common.Address, tokenId *big.Int, params []IPoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickPool.Contract.RemoveLiquidity(&_MaverickPool.TransactOpts, recipient, tokenId, params)
}

// Swap is a paid mutator transaction binding the contract method 0xc51c9029.
//
// Solidity: function swap(address recipient, uint256 amount, bool tokenAIn, bool exactOutput, uint256 sqrtPriceLimit, bytes data) returns(uint256 amountIn, uint256 amountOut)
func (_MaverickPool *MaverickPoolTransactor) Swap(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, tokenAIn bool, exactOutput bool, sqrtPriceLimit *big.Int, data []byte) (*types.Transaction, error) {
	return _MaverickPool.contract.Transact(opts, "swap", recipient, amount, tokenAIn, exactOutput, sqrtPriceLimit, data)
}

// Swap is a paid mutator transaction binding the contract method 0xc51c9029.
//
// Solidity: function swap(address recipient, uint256 amount, bool tokenAIn, bool exactOutput, uint256 sqrtPriceLimit, bytes data) returns(uint256 amountIn, uint256 amountOut)
func (_MaverickPool *MaverickPoolSession) Swap(recipient common.Address, amount *big.Int, tokenAIn bool, exactOutput bool, sqrtPriceLimit *big.Int, data []byte) (*types.Transaction, error) {
	return _MaverickPool.Contract.Swap(&_MaverickPool.TransactOpts, recipient, amount, tokenAIn, exactOutput, sqrtPriceLimit, data)
}

// Swap is a paid mutator transaction binding the contract method 0xc51c9029.
//
// Solidity: function swap(address recipient, uint256 amount, bool tokenAIn, bool exactOutput, uint256 sqrtPriceLimit, bytes data) returns(uint256 amountIn, uint256 amountOut)
func (_MaverickPool *MaverickPoolTransactorSession) Swap(recipient common.Address, amount *big.Int, tokenAIn bool, exactOutput bool, sqrtPriceLimit *big.Int, data []byte) (*types.Transaction, error) {
	return _MaverickPool.Contract.Swap(&_MaverickPool.TransactOpts, recipient, amount, tokenAIn, exactOutput, sqrtPriceLimit, data)
}

// TransferLiquidity is a paid mutator transaction binding the contract method 0xd279735f.
//
// Solidity: function transferLiquidity(uint256 fromTokenId, uint256 toTokenId, (uint128,uint128)[] params) returns()
func (_MaverickPool *MaverickPoolTransactor) TransferLiquidity(opts *bind.TransactOpts, fromTokenId *big.Int, toTokenId *big.Int, params []IPoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickPool.contract.Transact(opts, "transferLiquidity", fromTokenId, toTokenId, params)
}

// TransferLiquidity is a paid mutator transaction binding the contract method 0xd279735f.
//
// Solidity: function transferLiquidity(uint256 fromTokenId, uint256 toTokenId, (uint128,uint128)[] params) returns()
func (_MaverickPool *MaverickPoolSession) TransferLiquidity(fromTokenId *big.Int, toTokenId *big.Int, params []IPoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickPool.Contract.TransferLiquidity(&_MaverickPool.TransactOpts, fromTokenId, toTokenId, params)
}

// TransferLiquidity is a paid mutator transaction binding the contract method 0xd279735f.
//
// Solidity: function transferLiquidity(uint256 fromTokenId, uint256 toTokenId, (uint128,uint128)[] params) returns()
func (_MaverickPool *MaverickPoolTransactorSession) TransferLiquidity(fromTokenId *big.Int, toTokenId *big.Int, params []IPoolRemoveLiquidityParams) (*types.Transaction, error) {
	return _MaverickPool.Contract.TransferLiquidity(&_MaverickPool.TransactOpts, fromTokenId, toTokenId, params)
}

// MaverickPoolAddLiquidityIterator is returned from FilterAddLiquidity and is used to iterate over the raw logs and unpacked data for AddLiquidity events raised by the MaverickPool contract.
type MaverickPoolAddLiquidityIterator struct {
	Event *MaverickPoolAddLiquidity // Event containing the contract specifics and raw log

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
func (it *MaverickPoolAddLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolAddLiquidity)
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
		it.Event = new(MaverickPoolAddLiquidity)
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
func (it *MaverickPoolAddLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolAddLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolAddLiquidity represents a AddLiquidity event raised by the MaverickPool contract.
type MaverickPoolAddLiquidity struct {
	Sender    common.Address
	TokenId   *big.Int
	BinDeltas []IPoolBinDelta
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAddLiquidity is a free log retrieval operation binding the contract event 0x133a027327582be2089f6ca47137e3d337be4ca2cd921e5f0b178c9c2d5b8364.
//
// Solidity: event AddLiquidity(address indexed sender, uint256 indexed tokenId, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolFilterer) FilterAddLiquidity(opts *bind.FilterOpts, sender []common.Address, tokenId []*big.Int) (*MaverickPoolAddLiquidityIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "AddLiquidity", senderRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolAddLiquidityIterator{contract: _MaverickPool.contract, event: "AddLiquidity", logs: logs, sub: sub}, nil
}

// WatchAddLiquidity is a free log subscription operation binding the contract event 0x133a027327582be2089f6ca47137e3d337be4ca2cd921e5f0b178c9c2d5b8364.
//
// Solidity: event AddLiquidity(address indexed sender, uint256 indexed tokenId, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolFilterer) WatchAddLiquidity(opts *bind.WatchOpts, sink chan<- *MaverickPoolAddLiquidity, sender []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "AddLiquidity", senderRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolAddLiquidity)
				if err := _MaverickPool.contract.UnpackLog(event, "AddLiquidity", log); err != nil {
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

// ParseAddLiquidity is a log parse operation binding the contract event 0x133a027327582be2089f6ca47137e3d337be4ca2cd921e5f0b178c9c2d5b8364.
//
// Solidity: event AddLiquidity(address indexed sender, uint256 indexed tokenId, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolFilterer) ParseAddLiquidity(log types.Log) (*MaverickPoolAddLiquidity, error) {
	event := new(MaverickPoolAddLiquidity)
	if err := _MaverickPool.contract.UnpackLog(event, "AddLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolBinMergedIterator is returned from FilterBinMerged and is used to iterate over the raw logs and unpacked data for BinMerged events raised by the MaverickPool contract.
type MaverickPoolBinMergedIterator struct {
	Event *MaverickPoolBinMerged // Event containing the contract specifics and raw log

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
func (it *MaverickPoolBinMergedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolBinMerged)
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
		it.Event = new(MaverickPoolBinMerged)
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
func (it *MaverickPoolBinMergedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolBinMergedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolBinMerged represents a BinMerged event raised by the MaverickPool contract.
type MaverickPoolBinMerged struct {
	BinId    *big.Int
	ReserveA *big.Int
	ReserveB *big.Int
	MergeId  *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterBinMerged is a free log retrieval operation binding the contract event 0x8ecf1f9da718dc4c174482cdb4e334113856b46a85e5694deeec06d512e8f772.
//
// Solidity: event BinMerged(uint128 indexed binId, uint128 reserveA, uint128 reserveB, uint128 mergeId)
func (_MaverickPool *MaverickPoolFilterer) FilterBinMerged(opts *bind.FilterOpts, binId []*big.Int) (*MaverickPoolBinMergedIterator, error) {

	var binIdRule []interface{}
	for _, binIdItem := range binId {
		binIdRule = append(binIdRule, binIdItem)
	}

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "BinMerged", binIdRule)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolBinMergedIterator{contract: _MaverickPool.contract, event: "BinMerged", logs: logs, sub: sub}, nil
}

// WatchBinMerged is a free log subscription operation binding the contract event 0x8ecf1f9da718dc4c174482cdb4e334113856b46a85e5694deeec06d512e8f772.
//
// Solidity: event BinMerged(uint128 indexed binId, uint128 reserveA, uint128 reserveB, uint128 mergeId)
func (_MaverickPool *MaverickPoolFilterer) WatchBinMerged(opts *bind.WatchOpts, sink chan<- *MaverickPoolBinMerged, binId []*big.Int) (event.Subscription, error) {

	var binIdRule []interface{}
	for _, binIdItem := range binId {
		binIdRule = append(binIdRule, binIdItem)
	}

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "BinMerged", binIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolBinMerged)
				if err := _MaverickPool.contract.UnpackLog(event, "BinMerged", log); err != nil {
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

// ParseBinMerged is a log parse operation binding the contract event 0x8ecf1f9da718dc4c174482cdb4e334113856b46a85e5694deeec06d512e8f772.
//
// Solidity: event BinMerged(uint128 indexed binId, uint128 reserveA, uint128 reserveB, uint128 mergeId)
func (_MaverickPool *MaverickPoolFilterer) ParseBinMerged(log types.Log) (*MaverickPoolBinMerged, error) {
	event := new(MaverickPoolBinMerged)
	if err := _MaverickPool.contract.UnpackLog(event, "BinMerged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolBinMovedIterator is returned from FilterBinMoved and is used to iterate over the raw logs and unpacked data for BinMoved events raised by the MaverickPool contract.
type MaverickPoolBinMovedIterator struct {
	Event *MaverickPoolBinMoved // Event containing the contract specifics and raw log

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
func (it *MaverickPoolBinMovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolBinMoved)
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
		it.Event = new(MaverickPoolBinMoved)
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
func (it *MaverickPoolBinMovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolBinMovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolBinMoved represents a BinMoved event raised by the MaverickPool contract.
type MaverickPoolBinMoved struct {
	BinId        *big.Int
	PreviousTick *big.Int
	NewTick      *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterBinMoved is a free log retrieval operation binding the contract event 0x42e51620e75096344ac889cc1d899ab619aedbe89a4f6b230ee3cecb849c7e2f.
//
// Solidity: event BinMoved(uint128 indexed binId, int128 previousTick, int128 newTick)
func (_MaverickPool *MaverickPoolFilterer) FilterBinMoved(opts *bind.FilterOpts, binId []*big.Int) (*MaverickPoolBinMovedIterator, error) {

	var binIdRule []interface{}
	for _, binIdItem := range binId {
		binIdRule = append(binIdRule, binIdItem)
	}

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "BinMoved", binIdRule)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolBinMovedIterator{contract: _MaverickPool.contract, event: "BinMoved", logs: logs, sub: sub}, nil
}

// WatchBinMoved is a free log subscription operation binding the contract event 0x42e51620e75096344ac889cc1d899ab619aedbe89a4f6b230ee3cecb849c7e2f.
//
// Solidity: event BinMoved(uint128 indexed binId, int128 previousTick, int128 newTick)
func (_MaverickPool *MaverickPoolFilterer) WatchBinMoved(opts *bind.WatchOpts, sink chan<- *MaverickPoolBinMoved, binId []*big.Int) (event.Subscription, error) {

	var binIdRule []interface{}
	for _, binIdItem := range binId {
		binIdRule = append(binIdRule, binIdItem)
	}

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "BinMoved", binIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolBinMoved)
				if err := _MaverickPool.contract.UnpackLog(event, "BinMoved", log); err != nil {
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

// ParseBinMoved is a log parse operation binding the contract event 0x42e51620e75096344ac889cc1d899ab619aedbe89a4f6b230ee3cecb849c7e2f.
//
// Solidity: event BinMoved(uint128 indexed binId, int128 previousTick, int128 newTick)
func (_MaverickPool *MaverickPoolFilterer) ParseBinMoved(log types.Log) (*MaverickPoolBinMoved, error) {
	event := new(MaverickPoolBinMoved)
	if err := _MaverickPool.contract.UnpackLog(event, "BinMoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolMigrateBinsUpStackIterator is returned from FilterMigrateBinsUpStack and is used to iterate over the raw logs and unpacked data for MigrateBinsUpStack events raised by the MaverickPool contract.
type MaverickPoolMigrateBinsUpStackIterator struct {
	Event *MaverickPoolMigrateBinsUpStack // Event containing the contract specifics and raw log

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
func (it *MaverickPoolMigrateBinsUpStackIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolMigrateBinsUpStack)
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
		it.Event = new(MaverickPoolMigrateBinsUpStack)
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
func (it *MaverickPoolMigrateBinsUpStackIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolMigrateBinsUpStackIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolMigrateBinsUpStack represents a MigrateBinsUpStack event raised by the MaverickPool contract.
type MaverickPoolMigrateBinsUpStack struct {
	Sender       common.Address
	BinId        *big.Int
	MaxRecursion uint32
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterMigrateBinsUpStack is a free log retrieval operation binding the contract event 0x6deceb91de75f84acd021df8c6410377aa442257495a79a9e3bfc7eba745853e.
//
// Solidity: event MigrateBinsUpStack(address indexed sender, uint128 binId, uint32 maxRecursion)
func (_MaverickPool *MaverickPoolFilterer) FilterMigrateBinsUpStack(opts *bind.FilterOpts, sender []common.Address) (*MaverickPoolMigrateBinsUpStackIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "MigrateBinsUpStack", senderRule)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolMigrateBinsUpStackIterator{contract: _MaverickPool.contract, event: "MigrateBinsUpStack", logs: logs, sub: sub}, nil
}

// WatchMigrateBinsUpStack is a free log subscription operation binding the contract event 0x6deceb91de75f84acd021df8c6410377aa442257495a79a9e3bfc7eba745853e.
//
// Solidity: event MigrateBinsUpStack(address indexed sender, uint128 binId, uint32 maxRecursion)
func (_MaverickPool *MaverickPoolFilterer) WatchMigrateBinsUpStack(opts *bind.WatchOpts, sink chan<- *MaverickPoolMigrateBinsUpStack, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "MigrateBinsUpStack", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolMigrateBinsUpStack)
				if err := _MaverickPool.contract.UnpackLog(event, "MigrateBinsUpStack", log); err != nil {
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

// ParseMigrateBinsUpStack is a log parse operation binding the contract event 0x6deceb91de75f84acd021df8c6410377aa442257495a79a9e3bfc7eba745853e.
//
// Solidity: event MigrateBinsUpStack(address indexed sender, uint128 binId, uint32 maxRecursion)
func (_MaverickPool *MaverickPoolFilterer) ParseMigrateBinsUpStack(log types.Log) (*MaverickPoolMigrateBinsUpStack, error) {
	event := new(MaverickPoolMigrateBinsUpStack)
	if err := _MaverickPool.contract.UnpackLog(event, "MigrateBinsUpStack", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolProtocolFeeCollectedIterator is returned from FilterProtocolFeeCollected and is used to iterate over the raw logs and unpacked data for ProtocolFeeCollected events raised by the MaverickPool contract.
type MaverickPoolProtocolFeeCollectedIterator struct {
	Event *MaverickPoolProtocolFeeCollected // Event containing the contract specifics and raw log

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
func (it *MaverickPoolProtocolFeeCollectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolProtocolFeeCollected)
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
		it.Event = new(MaverickPoolProtocolFeeCollected)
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
func (it *MaverickPoolProtocolFeeCollectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolProtocolFeeCollectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolProtocolFeeCollected represents a ProtocolFeeCollected event raised by the MaverickPool contract.
type MaverickPoolProtocolFeeCollected struct {
	ProtocolFee *big.Int
	IsTokenA    bool
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeCollected is a free log retrieval operation binding the contract event 0x292394e5b7a6b75d01122bb2dc85341cefec10b852325db9d3658a452f5eb211.
//
// Solidity: event ProtocolFeeCollected(uint256 protocolFee, bool isTokenA)
func (_MaverickPool *MaverickPoolFilterer) FilterProtocolFeeCollected(opts *bind.FilterOpts) (*MaverickPoolProtocolFeeCollectedIterator, error) {

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "ProtocolFeeCollected")
	if err != nil {
		return nil, err
	}
	return &MaverickPoolProtocolFeeCollectedIterator{contract: _MaverickPool.contract, event: "ProtocolFeeCollected", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeCollected is a free log subscription operation binding the contract event 0x292394e5b7a6b75d01122bb2dc85341cefec10b852325db9d3658a452f5eb211.
//
// Solidity: event ProtocolFeeCollected(uint256 protocolFee, bool isTokenA)
func (_MaverickPool *MaverickPoolFilterer) WatchProtocolFeeCollected(opts *bind.WatchOpts, sink chan<- *MaverickPoolProtocolFeeCollected) (event.Subscription, error) {

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "ProtocolFeeCollected")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolProtocolFeeCollected)
				if err := _MaverickPool.contract.UnpackLog(event, "ProtocolFeeCollected", log); err != nil {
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

// ParseProtocolFeeCollected is a log parse operation binding the contract event 0x292394e5b7a6b75d01122bb2dc85341cefec10b852325db9d3658a452f5eb211.
//
// Solidity: event ProtocolFeeCollected(uint256 protocolFee, bool isTokenA)
func (_MaverickPool *MaverickPoolFilterer) ParseProtocolFeeCollected(log types.Log) (*MaverickPoolProtocolFeeCollected, error) {
	event := new(MaverickPoolProtocolFeeCollected)
	if err := _MaverickPool.contract.UnpackLog(event, "ProtocolFeeCollected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolRemoveLiquidityIterator is returned from FilterRemoveLiquidity and is used to iterate over the raw logs and unpacked data for RemoveLiquidity events raised by the MaverickPool contract.
type MaverickPoolRemoveLiquidityIterator struct {
	Event *MaverickPoolRemoveLiquidity // Event containing the contract specifics and raw log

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
func (it *MaverickPoolRemoveLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolRemoveLiquidity)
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
		it.Event = new(MaverickPoolRemoveLiquidity)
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
func (it *MaverickPoolRemoveLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolRemoveLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolRemoveLiquidity represents a RemoveLiquidity event raised by the MaverickPool contract.
type MaverickPoolRemoveLiquidity struct {
	Sender    common.Address
	Recipient common.Address
	TokenId   *big.Int
	BinDeltas []IPoolBinDelta
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidity is a free log retrieval operation binding the contract event 0x65da280c1e973a1c5884c38d63e2c2b3c2a3158a0761e76545b64035e2489dfe.
//
// Solidity: event RemoveLiquidity(address indexed sender, address indexed recipient, uint256 indexed tokenId, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolFilterer) FilterRemoveLiquidity(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address, tokenId []*big.Int) (*MaverickPoolRemoveLiquidityIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "RemoveLiquidity", senderRule, recipientRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolRemoveLiquidityIterator{contract: _MaverickPool.contract, event: "RemoveLiquidity", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidity is a free log subscription operation binding the contract event 0x65da280c1e973a1c5884c38d63e2c2b3c2a3158a0761e76545b64035e2489dfe.
//
// Solidity: event RemoveLiquidity(address indexed sender, address indexed recipient, uint256 indexed tokenId, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolFilterer) WatchRemoveLiquidity(opts *bind.WatchOpts, sink chan<- *MaverickPoolRemoveLiquidity, sender []common.Address, recipient []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "RemoveLiquidity", senderRule, recipientRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolRemoveLiquidity)
				if err := _MaverickPool.contract.UnpackLog(event, "RemoveLiquidity", log); err != nil {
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

// ParseRemoveLiquidity is a log parse operation binding the contract event 0x65da280c1e973a1c5884c38d63e2c2b3c2a3158a0761e76545b64035e2489dfe.
//
// Solidity: event RemoveLiquidity(address indexed sender, address indexed recipient, uint256 indexed tokenId, (uint128,uint128,uint256,uint128,uint8,int32,bool)[] binDeltas)
func (_MaverickPool *MaverickPoolFilterer) ParseRemoveLiquidity(log types.Log) (*MaverickPoolRemoveLiquidity, error) {
	event := new(MaverickPoolRemoveLiquidity)
	if err := _MaverickPool.contract.UnpackLog(event, "RemoveLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolSetProtocolFeeRatioIterator is returned from FilterSetProtocolFeeRatio and is used to iterate over the raw logs and unpacked data for SetProtocolFeeRatio events raised by the MaverickPool contract.
type MaverickPoolSetProtocolFeeRatioIterator struct {
	Event *MaverickPoolSetProtocolFeeRatio // Event containing the contract specifics and raw log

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
func (it *MaverickPoolSetProtocolFeeRatioIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolSetProtocolFeeRatio)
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
		it.Event = new(MaverickPoolSetProtocolFeeRatio)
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
func (it *MaverickPoolSetProtocolFeeRatioIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolSetProtocolFeeRatioIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolSetProtocolFeeRatio represents a SetProtocolFeeRatio event raised by the MaverickPool contract.
type MaverickPoolSetProtocolFeeRatio struct {
	ProtocolFee *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSetProtocolFeeRatio is a free log retrieval operation binding the contract event 0x06e6ba2b10970ecae3ab2c29feb60ab2503358820756ef14a9827b0fa5add30f.
//
// Solidity: event SetProtocolFeeRatio(uint256 protocolFee)
func (_MaverickPool *MaverickPoolFilterer) FilterSetProtocolFeeRatio(opts *bind.FilterOpts) (*MaverickPoolSetProtocolFeeRatioIterator, error) {

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "SetProtocolFeeRatio")
	if err != nil {
		return nil, err
	}
	return &MaverickPoolSetProtocolFeeRatioIterator{contract: _MaverickPool.contract, event: "SetProtocolFeeRatio", logs: logs, sub: sub}, nil
}

// WatchSetProtocolFeeRatio is a free log subscription operation binding the contract event 0x06e6ba2b10970ecae3ab2c29feb60ab2503358820756ef14a9827b0fa5add30f.
//
// Solidity: event SetProtocolFeeRatio(uint256 protocolFee)
func (_MaverickPool *MaverickPoolFilterer) WatchSetProtocolFeeRatio(opts *bind.WatchOpts, sink chan<- *MaverickPoolSetProtocolFeeRatio) (event.Subscription, error) {

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "SetProtocolFeeRatio")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolSetProtocolFeeRatio)
				if err := _MaverickPool.contract.UnpackLog(event, "SetProtocolFeeRatio", log); err != nil {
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

// ParseSetProtocolFeeRatio is a log parse operation binding the contract event 0x06e6ba2b10970ecae3ab2c29feb60ab2503358820756ef14a9827b0fa5add30f.
//
// Solidity: event SetProtocolFeeRatio(uint256 protocolFee)
func (_MaverickPool *MaverickPoolFilterer) ParseSetProtocolFeeRatio(log types.Log) (*MaverickPoolSetProtocolFeeRatio, error) {
	event := new(MaverickPoolSetProtocolFeeRatio)
	if err := _MaverickPool.contract.UnpackLog(event, "SetProtocolFeeRatio", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the MaverickPool contract.
type MaverickPoolSwapIterator struct {
	Event *MaverickPoolSwap // Event containing the contract specifics and raw log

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
func (it *MaverickPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolSwap)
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
		it.Event = new(MaverickPoolSwap)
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
func (it *MaverickPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolSwap represents a Swap event raised by the MaverickPool contract.
type MaverickPoolSwap struct {
	Sender      common.Address
	Recipient   common.Address
	TokenAIn    bool
	ExactOutput bool
	AmountIn    *big.Int
	AmountOut   *big.Int
	ActiveTick  int32
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x3b841dc9ab51e3104bda4f61b41e4271192d22cd19da5ee6e292dc8e2744f713.
//
// Solidity: event Swap(address sender, address recipient, bool tokenAIn, bool exactOutput, uint256 amountIn, uint256 amountOut, int32 activeTick)
func (_MaverickPool *MaverickPoolFilterer) FilterSwap(opts *bind.FilterOpts) (*MaverickPoolSwapIterator, error) {

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return &MaverickPoolSwapIterator{contract: _MaverickPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x3b841dc9ab51e3104bda4f61b41e4271192d22cd19da5ee6e292dc8e2744f713.
//
// Solidity: event Swap(address sender, address recipient, bool tokenAIn, bool exactOutput, uint256 amountIn, uint256 amountOut, int32 activeTick)
func (_MaverickPool *MaverickPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *MaverickPoolSwap) (event.Subscription, error) {

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolSwap)
				if err := _MaverickPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x3b841dc9ab51e3104bda4f61b41e4271192d22cd19da5ee6e292dc8e2744f713.
//
// Solidity: event Swap(address sender, address recipient, bool tokenAIn, bool exactOutput, uint256 amountIn, uint256 amountOut, int32 activeTick)
func (_MaverickPool *MaverickPoolFilterer) ParseSwap(log types.Log) (*MaverickPoolSwap, error) {
	event := new(MaverickPoolSwap)
	if err := _MaverickPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickPoolTransferLiquidityIterator is returned from FilterTransferLiquidity and is used to iterate over the raw logs and unpacked data for TransferLiquidity events raised by the MaverickPool contract.
type MaverickPoolTransferLiquidityIterator struct {
	Event *MaverickPoolTransferLiquidity // Event containing the contract specifics and raw log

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
func (it *MaverickPoolTransferLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickPoolTransferLiquidity)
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
		it.Event = new(MaverickPoolTransferLiquidity)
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
func (it *MaverickPoolTransferLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickPoolTransferLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickPoolTransferLiquidity represents a TransferLiquidity event raised by the MaverickPool contract.
type MaverickPoolTransferLiquidity struct {
	FromTokenId *big.Int
	ToTokenId   *big.Int
	Params      []IPoolRemoveLiquidityParams
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTransferLiquidity is a free log retrieval operation binding the contract event 0xd384edefdfebd0bb45d82f94aed5ff327fd6510cc6c53ddc78a3ef4a0e7c715c.
//
// Solidity: event TransferLiquidity(uint256 fromTokenId, uint256 toTokenId, (uint128,uint128)[] params)
func (_MaverickPool *MaverickPoolFilterer) FilterTransferLiquidity(opts *bind.FilterOpts) (*MaverickPoolTransferLiquidityIterator, error) {

	logs, sub, err := _MaverickPool.contract.FilterLogs(opts, "TransferLiquidity")
	if err != nil {
		return nil, err
	}
	return &MaverickPoolTransferLiquidityIterator{contract: _MaverickPool.contract, event: "TransferLiquidity", logs: logs, sub: sub}, nil
}

// WatchTransferLiquidity is a free log subscription operation binding the contract event 0xd384edefdfebd0bb45d82f94aed5ff327fd6510cc6c53ddc78a3ef4a0e7c715c.
//
// Solidity: event TransferLiquidity(uint256 fromTokenId, uint256 toTokenId, (uint128,uint128)[] params)
func (_MaverickPool *MaverickPoolFilterer) WatchTransferLiquidity(opts *bind.WatchOpts, sink chan<- *MaverickPoolTransferLiquidity) (event.Subscription, error) {

	logs, sub, err := _MaverickPool.contract.WatchLogs(opts, "TransferLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickPoolTransferLiquidity)
				if err := _MaverickPool.contract.UnpackLog(event, "TransferLiquidity", log); err != nil {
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

// ParseTransferLiquidity is a log parse operation binding the contract event 0xd384edefdfebd0bb45d82f94aed5ff327fd6510cc6c53ddc78a3ef4a0e7c715c.
//
// Solidity: event TransferLiquidity(uint256 fromTokenId, uint256 toTokenId, (uint128,uint128)[] params)
func (_MaverickPool *MaverickPoolFilterer) ParseTransferLiquidity(log types.Log) (*MaverickPoolTransferLiquidity, error) {
	event := new(MaverickPoolTransferLiquidity)
	if err := _MaverickPool.contract.UnpackLog(event, "TransferLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
