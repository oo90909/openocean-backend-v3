// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package tessera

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

// Struct0 is an auto generated low-level Go binding around an user-defined struct.
type Struct0 struct {
	Amount *big.Int
	Price  *big.Int
	Active *big.Int
}

// TesseraMetaData contains all meta data concerning the Tessera contract.
var TesseraMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"getTesseraPairs\",\"outputs\":[{\"internalType\":\"address[][]\",\"name\":\"\",\"type\":\"address[][]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"getTesseraPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSkipLevelsBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tradingEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isInitialised\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolState\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"poolOffset0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"poolOffset1\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"lpFeeRate\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"mtFeeRate\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"side\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"tradingEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"startBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"decayDuration\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"initialFeeRate\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"minimumFeeRate\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"tesseraAnchorPrice\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"isWhitelistActive\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"whitelistFeeRate\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"liquidatorFeeRate\",\"type\":\"uint32\"},{\"components\":[{\"name\":\"amount\",\"type\":\"uint256\"},{\"name\":\"price\",\"type\":\"uint256\"},{\"name\":\"active\",\"type\":\"uint256\"}],\"name\":\"orderBook0\",\"type\":\"tuple[20]\"},{\"components\":[{\"name\":\"amount\",\"type\":\"uint256\"},{\"name\":\"price\",\"type\":\"uint256\"},{\"name\":\"active\",\"type\":\"uint256\"}],\"name\":\"orderBook1\",\"type\":\"tuple[20]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"}],\"name\":\"tesseraSwapViewAmounts\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"amountCheck\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"}],\"name\":\"tesseraSwapWithAllowances\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// TesseraABI is the input ABI used to generate the binding from.
// Deprecated: Use TesseraMetaData.ABI instead.
var TesseraABI = TesseraMetaData.ABI

// Tessera is an auto generated Go binding around an Ethereum contract.
type Tessera struct {
	TesseraCaller     // Read-only binding to the contract
	TesseraTransactor // Write-only binding to the contract
	TesseraFilterer   // Log filterer for contract events
}

// TesseraCaller is an auto generated read-only Go binding around an Ethereum contract.
type TesseraCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TesseraTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TesseraTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TesseraFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TesseraFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TesseraSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TesseraSession struct {
	Contract     *Tessera          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TesseraCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TesseraCallerSession struct {
	Contract *TesseraCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// TesseraTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TesseraTransactorSession struct {
	Contract     *TesseraTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// TesseraRaw is an auto generated low-level Go binding around an Ethereum contract.
type TesseraRaw struct {
	Contract *Tessera // Generic contract binding to access the raw methods on
}

// TesseraCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TesseraCallerRaw struct {
	Contract *TesseraCaller // Generic read-only contract binding to access the raw methods on
}

// TesseraTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TesseraTransactorRaw struct {
	Contract *TesseraTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTessera creates a new instance of Tessera, bound to a specific deployed contract.
func NewTessera(address common.Address, backend bind.ContractBackend) (*Tessera, error) {
	contract, err := bindTessera(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Tessera{TesseraCaller: TesseraCaller{contract: contract}, TesseraTransactor: TesseraTransactor{contract: contract}, TesseraFilterer: TesseraFilterer{contract: contract}}, nil
}

// NewTesseraCaller creates a new read-only instance of Tessera, bound to a specific deployed contract.
func NewTesseraCaller(address common.Address, caller bind.ContractCaller) (*TesseraCaller, error) {
	contract, err := bindTessera(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TesseraCaller{contract: contract}, nil
}

// NewTesseraTransactor creates a new write-only instance of Tessera, bound to a specific deployed contract.
func NewTesseraTransactor(address common.Address, transactor bind.ContractTransactor) (*TesseraTransactor, error) {
	contract, err := bindTessera(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TesseraTransactor{contract: contract}, nil
}

// NewTesseraFilterer creates a new log filterer instance of Tessera, bound to a specific deployed contract.
func NewTesseraFilterer(address common.Address, filterer bind.ContractFilterer) (*TesseraFilterer, error) {
	contract, err := bindTessera(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TesseraFilterer{contract: contract}, nil
}

// bindTessera binds a generic wrapper to an already deployed contract.
func bindTessera(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TesseraMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Tessera *TesseraRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Tessera.Contract.TesseraCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Tessera *TesseraRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Tessera.Contract.TesseraTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Tessera *TesseraRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Tessera.Contract.TesseraTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Tessera *TesseraCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Tessera.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Tessera *TesseraTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Tessera.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Tessera *TesseraTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Tessera.Contract.contract.Transact(opts, method, params...)
}

// GetSkipLevelsBlock is a free data retrieval call binding the contract method 0xc4ab8a83.
//
// Solidity: function getSkipLevelsBlock() view returns(uint256)
func (_Tessera *TesseraCaller) GetSkipLevelsBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "getSkipLevelsBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSkipLevelsBlock is a free data retrieval call binding the contract method 0xc4ab8a83.
//
// Solidity: function getSkipLevelsBlock() view returns(uint256)
func (_Tessera *TesseraSession) GetSkipLevelsBlock() (*big.Int, error) {
	return _Tessera.Contract.GetSkipLevelsBlock(&_Tessera.CallOpts)
}

// GetSkipLevelsBlock is a free data retrieval call binding the contract method 0xc4ab8a83.
//
// Solidity: function getSkipLevelsBlock() view returns(uint256)
func (_Tessera *TesseraCallerSession) GetSkipLevelsBlock() (*big.Int, error) {
	return _Tessera.Contract.GetSkipLevelsBlock(&_Tessera.CallOpts)
}

// GetTesseraPairs is a free data retrieval call binding the contract method 0xa93915dd.
//
// Solidity: function getTesseraPairs() view returns(address[][])
func (_Tessera *TesseraCaller) GetTesseraPairs(opts *bind.CallOpts) ([][]common.Address, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "getTesseraPairs")

	if err != nil {
		return *new([][]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([][]common.Address)).(*[][]common.Address)

	return out0, err

}

// GetTesseraPairs is a free data retrieval call binding the contract method 0xa93915dd.
//
// Solidity: function getTesseraPairs() view returns(address[][])
func (_Tessera *TesseraSession) GetTesseraPairs() ([][]common.Address, error) {
	return _Tessera.Contract.GetTesseraPairs(&_Tessera.CallOpts)
}

// GetTesseraPairs is a free data retrieval call binding the contract method 0xa93915dd.
//
// Solidity: function getTesseraPairs() view returns(address[][])
func (_Tessera *TesseraCallerSession) GetTesseraPairs() ([][]common.Address, error) {
	return _Tessera.Contract.GetTesseraPairs(&_Tessera.CallOpts)
}

// GetTesseraPool is a free data retrieval call binding the contract method 0x15f09335.
//
// Solidity: function getTesseraPool(address token0, address token1) view returns(bool exists, address pool)
func (_Tessera *TesseraCaller) GetTesseraPool(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (struct {
	Exists bool
	Pool   common.Address
}, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "getTesseraPool", token0, token1)

	outstruct := new(struct {
		Exists bool
		Pool   common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Exists = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Pool = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// GetTesseraPool is a free data retrieval call binding the contract method 0x15f09335.
//
// Solidity: function getTesseraPool(address token0, address token1) view returns(bool exists, address pool)
func (_Tessera *TesseraSession) GetTesseraPool(token0 common.Address, token1 common.Address) (struct {
	Exists bool
	Pool   common.Address
}, error) {
	return _Tessera.Contract.GetTesseraPool(&_Tessera.CallOpts, token0, token1)
}

// GetTesseraPool is a free data retrieval call binding the contract method 0x15f09335.
//
// Solidity: function getTesseraPool(address token0, address token1) view returns(bool exists, address pool)
func (_Tessera *TesseraCallerSession) GetTesseraPool(token0 common.Address, token1 common.Address) (struct {
	Exists bool
	Pool   common.Address
}, error) {
	return _Tessera.Contract.GetTesseraPool(&_Tessera.CallOpts, token0, token1)
}

// IsInitialised is a free data retrieval call binding the contract method 0x9ed3c90c.
//
// Solidity: function isInitialised() view returns(bool)
func (_Tessera *TesseraCaller) IsInitialised(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "isInitialised")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsInitialised is a free data retrieval call binding the contract method 0x9ed3c90c.
//
// Solidity: function isInitialised() view returns(bool)
func (_Tessera *TesseraSession) IsInitialised() (bool, error) {
	return _Tessera.Contract.IsInitialised(&_Tessera.CallOpts)
}

// IsInitialised is a free data retrieval call binding the contract method 0x9ed3c90c.
//
// Solidity: function isInitialised() view returns(bool)
func (_Tessera *TesseraCallerSession) IsInitialised() (bool, error) {
	return _Tessera.Contract.IsInitialised(&_Tessera.CallOpts)
}

// PoolState is a free data retrieval call binding the contract method 0x641ad8a9.
//
// Solidity: function poolState() view returns(uint256 poolOffset0, uint256 poolOffset1, uint32 lpFeeRate, uint32 mtFeeRate, uint8 side, bool tradingEnabled, uint64 startBlock, uint64 decayDuration, uint32 initialFeeRate, uint32 minimumFeeRate, uint32 tesseraAnchorPrice, bool isWhitelistActive, uint32 whitelistFeeRate, uint32 liquidatorFeeRate, (uint256,uint256,uint256)[20] orderBook0, (uint256,uint256,uint256)[20] orderBook1)
func (_Tessera *TesseraCaller) PoolState(opts *bind.CallOpts) (struct {
	PoolOffset0        *big.Int
	PoolOffset1        *big.Int
	LpFeeRate          uint32
	MtFeeRate          uint32
	Side               uint8
	TradingEnabled     bool
	StartBlock         uint64
	DecayDuration      uint64
	InitialFeeRate     uint32
	MinimumFeeRate     uint32
	TesseraAnchorPrice uint32
	IsWhitelistActive  bool
	WhitelistFeeRate   uint32
	LiquidatorFeeRate  uint32
	OrderBook0         [20]Struct0
	OrderBook1         [20]Struct0
}, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "poolState")

	outstruct := new(struct {
		PoolOffset0        *big.Int
		PoolOffset1        *big.Int
		LpFeeRate          uint32
		MtFeeRate          uint32
		Side               uint8
		TradingEnabled     bool
		StartBlock         uint64
		DecayDuration      uint64
		InitialFeeRate     uint32
		MinimumFeeRate     uint32
		TesseraAnchorPrice uint32
		IsWhitelistActive  bool
		WhitelistFeeRate   uint32
		LiquidatorFeeRate  uint32
		OrderBook0         [20]Struct0
		OrderBook1         [20]Struct0
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PoolOffset0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PoolOffset1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LpFeeRate = *abi.ConvertType(out[2], new(uint32)).(*uint32)
	outstruct.MtFeeRate = *abi.ConvertType(out[3], new(uint32)).(*uint32)
	outstruct.Side = *abi.ConvertType(out[4], new(uint8)).(*uint8)
	outstruct.TradingEnabled = *abi.ConvertType(out[5], new(bool)).(*bool)
	outstruct.StartBlock = *abi.ConvertType(out[6], new(uint64)).(*uint64)
	outstruct.DecayDuration = *abi.ConvertType(out[7], new(uint64)).(*uint64)
	outstruct.InitialFeeRate = *abi.ConvertType(out[8], new(uint32)).(*uint32)
	outstruct.MinimumFeeRate = *abi.ConvertType(out[9], new(uint32)).(*uint32)
	outstruct.TesseraAnchorPrice = *abi.ConvertType(out[10], new(uint32)).(*uint32)
	outstruct.IsWhitelistActive = *abi.ConvertType(out[11], new(bool)).(*bool)
	outstruct.WhitelistFeeRate = *abi.ConvertType(out[12], new(uint32)).(*uint32)
	outstruct.LiquidatorFeeRate = *abi.ConvertType(out[13], new(uint32)).(*uint32)
	outstruct.OrderBook0 = *abi.ConvertType(out[14], new([20]Struct0)).(*[20]Struct0)
	outstruct.OrderBook1 = *abi.ConvertType(out[15], new([20]Struct0)).(*[20]Struct0)

	return *outstruct, err

}

// PoolState is a free data retrieval call binding the contract method 0x641ad8a9.
//
// Solidity: function poolState() view returns(uint256 poolOffset0, uint256 poolOffset1, uint32 lpFeeRate, uint32 mtFeeRate, uint8 side, bool tradingEnabled, uint64 startBlock, uint64 decayDuration, uint32 initialFeeRate, uint32 minimumFeeRate, uint32 tesseraAnchorPrice, bool isWhitelistActive, uint32 whitelistFeeRate, uint32 liquidatorFeeRate, (uint256,uint256,uint256)[20] orderBook0, (uint256,uint256,uint256)[20] orderBook1)
func (_Tessera *TesseraSession) PoolState() (struct {
	PoolOffset0        *big.Int
	PoolOffset1        *big.Int
	LpFeeRate          uint32
	MtFeeRate          uint32
	Side               uint8
	TradingEnabled     bool
	StartBlock         uint64
	DecayDuration      uint64
	InitialFeeRate     uint32
	MinimumFeeRate     uint32
	TesseraAnchorPrice uint32
	IsWhitelistActive  bool
	WhitelistFeeRate   uint32
	LiquidatorFeeRate  uint32
	OrderBook0         [20]Struct0
	OrderBook1         [20]Struct0
}, error) {
	return _Tessera.Contract.PoolState(&_Tessera.CallOpts)
}

// PoolState is a free data retrieval call binding the contract method 0x641ad8a9.
//
// Solidity: function poolState() view returns(uint256 poolOffset0, uint256 poolOffset1, uint32 lpFeeRate, uint32 mtFeeRate, uint8 side, bool tradingEnabled, uint64 startBlock, uint64 decayDuration, uint32 initialFeeRate, uint32 minimumFeeRate, uint32 tesseraAnchorPrice, bool isWhitelistActive, uint32 whitelistFeeRate, uint32 liquidatorFeeRate, (uint256,uint256,uint256)[20] orderBook0, (uint256,uint256,uint256)[20] orderBook1)
func (_Tessera *TesseraCallerSession) PoolState() (struct {
	PoolOffset0        *big.Int
	PoolOffset1        *big.Int
	LpFeeRate          uint32
	MtFeeRate          uint32
	Side               uint8
	TradingEnabled     bool
	StartBlock         uint64
	DecayDuration      uint64
	InitialFeeRate     uint32
	MinimumFeeRate     uint32
	TesseraAnchorPrice uint32
	IsWhitelistActive  bool
	WhitelistFeeRate   uint32
	LiquidatorFeeRate  uint32
	OrderBook0         [20]Struct0
	OrderBook1         [20]Struct0
}, error) {
	return _Tessera.Contract.PoolState(&_Tessera.CallOpts)
}

// TesseraSwapViewAmounts is a free data retrieval call binding the contract method 0x77f65f98.
//
// Solidity: function tesseraSwapViewAmounts(address tokenIn, address tokenOut, int256 amountSpecified) view returns(uint256 amountIn, uint256 amountOut)
func (_Tessera *TesseraCaller) TesseraSwapViewAmounts(opts *bind.CallOpts, tokenIn common.Address, tokenOut common.Address, amountSpecified *big.Int) (struct {
	AmountIn  *big.Int
	AmountOut *big.Int
}, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "tesseraSwapViewAmounts", tokenIn, tokenOut, amountSpecified)

	outstruct := new(struct {
		AmountIn  *big.Int
		AmountOut *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountIn = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AmountOut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// TesseraSwapViewAmounts is a free data retrieval call binding the contract method 0x77f65f98.
//
// Solidity: function tesseraSwapViewAmounts(address tokenIn, address tokenOut, int256 amountSpecified) view returns(uint256 amountIn, uint256 amountOut)
func (_Tessera *TesseraSession) TesseraSwapViewAmounts(tokenIn common.Address, tokenOut common.Address, amountSpecified *big.Int) (struct {
	AmountIn  *big.Int
	AmountOut *big.Int
}, error) {
	return _Tessera.Contract.TesseraSwapViewAmounts(&_Tessera.CallOpts, tokenIn, tokenOut, amountSpecified)
}

// TesseraSwapViewAmounts is a free data retrieval call binding the contract method 0x77f65f98.
//
// Solidity: function tesseraSwapViewAmounts(address tokenIn, address tokenOut, int256 amountSpecified) view returns(uint256 amountIn, uint256 amountOut)
func (_Tessera *TesseraCallerSession) TesseraSwapViewAmounts(tokenIn common.Address, tokenOut common.Address, amountSpecified *big.Int) (struct {
	AmountIn  *big.Int
	AmountOut *big.Int
}, error) {
	return _Tessera.Contract.TesseraSwapViewAmounts(&_Tessera.CallOpts, tokenIn, tokenOut, amountSpecified)
}

// TradingEnabled is a free data retrieval call binding the contract method 0x4ada218b.
//
// Solidity: function tradingEnabled() view returns(bool)
func (_Tessera *TesseraCaller) TradingEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Tessera.contract.Call(opts, &out, "tradingEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// TradingEnabled is a free data retrieval call binding the contract method 0x4ada218b.
//
// Solidity: function tradingEnabled() view returns(bool)
func (_Tessera *TesseraSession) TradingEnabled() (bool, error) {
	return _Tessera.Contract.TradingEnabled(&_Tessera.CallOpts)
}

// TradingEnabled is a free data retrieval call binding the contract method 0x4ada218b.
//
// Solidity: function tradingEnabled() view returns(bool)
func (_Tessera *TesseraCallerSession) TradingEnabled() (bool, error) {
	return _Tessera.Contract.TradingEnabled(&_Tessera.CallOpts)
}

// TesseraSwapWithAllowances is a paid mutator transaction binding the contract method 0x3ae8b298.
//
// Solidity: function tesseraSwapWithAllowances(address tokenIn, address tokenOut, int256 amountSpecified, uint256 amountCheck, address recipient, bytes swapData) returns()
func (_Tessera *TesseraTransactor) TesseraSwapWithAllowances(opts *bind.TransactOpts, tokenIn common.Address, tokenOut common.Address, amountSpecified *big.Int, amountCheck *big.Int, recipient common.Address, swapData []byte) (*types.Transaction, error) {
	return _Tessera.contract.Transact(opts, "tesseraSwapWithAllowances", tokenIn, tokenOut, amountSpecified, amountCheck, recipient, swapData)
}

// TesseraSwapWithAllowances is a paid mutator transaction binding the contract method 0x3ae8b298.
//
// Solidity: function tesseraSwapWithAllowances(address tokenIn, address tokenOut, int256 amountSpecified, uint256 amountCheck, address recipient, bytes swapData) returns()
func (_Tessera *TesseraSession) TesseraSwapWithAllowances(tokenIn common.Address, tokenOut common.Address, amountSpecified *big.Int, amountCheck *big.Int, recipient common.Address, swapData []byte) (*types.Transaction, error) {
	return _Tessera.Contract.TesseraSwapWithAllowances(&_Tessera.TransactOpts, tokenIn, tokenOut, amountSpecified, amountCheck, recipient, swapData)
}

// TesseraSwapWithAllowances is a paid mutator transaction binding the contract method 0x3ae8b298.
//
// Solidity: function tesseraSwapWithAllowances(address tokenIn, address tokenOut, int256 amountSpecified, uint256 amountCheck, address recipient, bytes swapData) returns()
func (_Tessera *TesseraTransactorSession) TesseraSwapWithAllowances(tokenIn common.Address, tokenOut common.Address, amountSpecified *big.Int, amountCheck *big.Int, recipient common.Address, swapData []byte) (*types.Transaction, error) {
	return _Tessera.Contract.TesseraSwapWithAllowances(&_Tessera.TransactOpts, tokenIn, tokenOut, amountSpecified, amountCheck, recipient, swapData)
}
