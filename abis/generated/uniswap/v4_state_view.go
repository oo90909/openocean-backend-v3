// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// UniswapV4StateViewMetaData contains all meta data concerning the UniswapV4StateView contract.
var UniswapV4StateViewMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIPoolManager\",\"name\":\"_poolManager\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"}],\"name\":\"getFeeGrowthGlobals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"feeGrowthGlobal0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthGlobal1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"}],\"name\":\"getFeeGrowthInside\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside0X128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside1X128\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"}],\"name\":\"getLiquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"positionId\",\"type\":\"bytes32\"}],\"name\":\"getPositionInfo\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside0LastX128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside1LastX128\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"name\":\"getPositionInfo\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside0LastX128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside1LastX128\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"positionId\",\"type\":\"bytes32\"}],\"name\":\"getPositionLiquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"}],\"name\":\"getSlot0\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"lpFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int16\",\"name\":\"tick\",\"type\":\"int16\"}],\"name\":\"getTickBitmap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tickBitmap\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"getTickFeeGrowthOutside\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside0X128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside1X128\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"getTickInfo\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside0X128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside1X128\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"getTickLiquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolManager\",\"outputs\":[{\"internalType\":\"contractIPoolManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// UniswapV4StateViewABI is the input ABI used to generate the binding from.
// Deprecated: Use UniswapV4StateViewMetaData.ABI instead.
var UniswapV4StateViewABI = UniswapV4StateViewMetaData.ABI

// UniswapV4StateView is an auto generated Go binding around an Ethereum contract.
type UniswapV4StateView struct {
	UniswapV4StateViewCaller     // Read-only binding to the contract
	UniswapV4StateViewTransactor // Write-only binding to the contract
	UniswapV4StateViewFilterer   // Log filterer for contract events
}

// UniswapV4StateViewCaller is an auto generated read-only Go binding around an Ethereum contract.
type UniswapV4StateViewCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UniswapV4StateViewTransactor is an auto generated write-only Go binding around an Ethereum contract.
type UniswapV4StateViewTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UniswapV4StateViewFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type UniswapV4StateViewFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UniswapV4StateViewSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type UniswapV4StateViewSession struct {
	Contract     *UniswapV4StateView // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// UniswapV4StateViewCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type UniswapV4StateViewCallerSession struct {
	Contract *UniswapV4StateViewCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// UniswapV4StateViewTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type UniswapV4StateViewTransactorSession struct {
	Contract     *UniswapV4StateViewTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// UniswapV4StateViewRaw is an auto generated low-level Go binding around an Ethereum contract.
type UniswapV4StateViewRaw struct {
	Contract *UniswapV4StateView // Generic contract binding to access the raw methods on
}

// UniswapV4StateViewCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type UniswapV4StateViewCallerRaw struct {
	Contract *UniswapV4StateViewCaller // Generic read-only contract binding to access the raw methods on
}

// UniswapV4StateViewTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type UniswapV4StateViewTransactorRaw struct {
	Contract *UniswapV4StateViewTransactor // Generic write-only contract binding to access the raw methods on
}

// NewUniswapV4StateView creates a new instance of UniswapV4StateView, bound to a specific deployed contract.
func NewUniswapV4StateView(address common.Address, backend bind.ContractBackend) (*UniswapV4StateView, error) {
	contract, err := bindUniswapV4StateView(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &UniswapV4StateView{UniswapV4StateViewCaller: UniswapV4StateViewCaller{contract: contract}, UniswapV4StateViewTransactor: UniswapV4StateViewTransactor{contract: contract}, UniswapV4StateViewFilterer: UniswapV4StateViewFilterer{contract: contract}}, nil
}

// NewUniswapV4StateViewCaller creates a new read-only instance of UniswapV4StateView, bound to a specific deployed contract.
func NewUniswapV4StateViewCaller(address common.Address, caller bind.ContractCaller) (*UniswapV4StateViewCaller, error) {
	contract, err := bindUniswapV4StateView(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &UniswapV4StateViewCaller{contract: contract}, nil
}

// NewUniswapV4StateViewTransactor creates a new write-only instance of UniswapV4StateView, bound to a specific deployed contract.
func NewUniswapV4StateViewTransactor(address common.Address, transactor bind.ContractTransactor) (*UniswapV4StateViewTransactor, error) {
	contract, err := bindUniswapV4StateView(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &UniswapV4StateViewTransactor{contract: contract}, nil
}

// NewUniswapV4StateViewFilterer creates a new log filterer instance of UniswapV4StateView, bound to a specific deployed contract.
func NewUniswapV4StateViewFilterer(address common.Address, filterer bind.ContractFilterer) (*UniswapV4StateViewFilterer, error) {
	contract, err := bindUniswapV4StateView(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &UniswapV4StateViewFilterer{contract: contract}, nil
}

// bindUniswapV4StateView binds a generic wrapper to an already deployed contract.
func bindUniswapV4StateView(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := UniswapV4StateViewMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_UniswapV4StateView *UniswapV4StateViewRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _UniswapV4StateView.Contract.UniswapV4StateViewCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_UniswapV4StateView *UniswapV4StateViewRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UniswapV4StateView.Contract.UniswapV4StateViewTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_UniswapV4StateView *UniswapV4StateViewRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _UniswapV4StateView.Contract.UniswapV4StateViewTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_UniswapV4StateView *UniswapV4StateViewCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _UniswapV4StateView.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_UniswapV4StateView *UniswapV4StateViewTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UniswapV4StateView.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_UniswapV4StateView *UniswapV4StateViewTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _UniswapV4StateView.Contract.contract.Transact(opts, method, params...)
}

// GetFeeGrowthGlobals is a free data retrieval call binding the contract method 0x9ec538c8.
//
// Solidity: function getFeeGrowthGlobals(bytes32 poolId) view returns(uint256 feeGrowthGlobal0, uint256 feeGrowthGlobal1)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetFeeGrowthGlobals(opts *bind.CallOpts, poolId [32]byte) (struct {
	FeeGrowthGlobal0 *big.Int
	FeeGrowthGlobal1 *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getFeeGrowthGlobals", poolId)

	outstruct := new(struct {
		FeeGrowthGlobal0 *big.Int
		FeeGrowthGlobal1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeGrowthGlobal0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthGlobal1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFeeGrowthGlobals is a free data retrieval call binding the contract method 0x9ec538c8.
//
// Solidity: function getFeeGrowthGlobals(bytes32 poolId) view returns(uint256 feeGrowthGlobal0, uint256 feeGrowthGlobal1)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetFeeGrowthGlobals(poolId [32]byte) (struct {
	FeeGrowthGlobal0 *big.Int
	FeeGrowthGlobal1 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetFeeGrowthGlobals(&_UniswapV4StateView.CallOpts, poolId)
}

// GetFeeGrowthGlobals is a free data retrieval call binding the contract method 0x9ec538c8.
//
// Solidity: function getFeeGrowthGlobals(bytes32 poolId) view returns(uint256 feeGrowthGlobal0, uint256 feeGrowthGlobal1)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetFeeGrowthGlobals(poolId [32]byte) (struct {
	FeeGrowthGlobal0 *big.Int
	FeeGrowthGlobal1 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetFeeGrowthGlobals(&_UniswapV4StateView.CallOpts, poolId)
}

// GetFeeGrowthInside is a free data retrieval call binding the contract method 0x53e9c1fb.
//
// Solidity: function getFeeGrowthInside(bytes32 poolId, int24 tickLower, int24 tickUpper) view returns(uint256 feeGrowthInside0X128, uint256 feeGrowthInside1X128)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetFeeGrowthInside(opts *bind.CallOpts, poolId [32]byte, tickLower *big.Int, tickUpper *big.Int) (struct {
	FeeGrowthInside0X128 *big.Int
	FeeGrowthInside1X128 *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getFeeGrowthInside", poolId, tickLower, tickUpper)

	outstruct := new(struct {
		FeeGrowthInside0X128 *big.Int
		FeeGrowthInside1X128 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeGrowthInside0X128 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthInside1X128 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFeeGrowthInside is a free data retrieval call binding the contract method 0x53e9c1fb.
//
// Solidity: function getFeeGrowthInside(bytes32 poolId, int24 tickLower, int24 tickUpper) view returns(uint256 feeGrowthInside0X128, uint256 feeGrowthInside1X128)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetFeeGrowthInside(poolId [32]byte, tickLower *big.Int, tickUpper *big.Int) (struct {
	FeeGrowthInside0X128 *big.Int
	FeeGrowthInside1X128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetFeeGrowthInside(&_UniswapV4StateView.CallOpts, poolId, tickLower, tickUpper)
}

// GetFeeGrowthInside is a free data retrieval call binding the contract method 0x53e9c1fb.
//
// Solidity: function getFeeGrowthInside(bytes32 poolId, int24 tickLower, int24 tickUpper) view returns(uint256 feeGrowthInside0X128, uint256 feeGrowthInside1X128)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetFeeGrowthInside(poolId [32]byte, tickLower *big.Int, tickUpper *big.Int) (struct {
	FeeGrowthInside0X128 *big.Int
	FeeGrowthInside1X128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetFeeGrowthInside(&_UniswapV4StateView.CallOpts, poolId, tickLower, tickUpper)
}

// GetLiquidity is a free data retrieval call binding the contract method 0xfa6793d5.
//
// Solidity: function getLiquidity(bytes32 poolId) view returns(uint128 liquidity)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetLiquidity(opts *bind.CallOpts, poolId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getLiquidity", poolId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLiquidity is a free data retrieval call binding the contract method 0xfa6793d5.
//
// Solidity: function getLiquidity(bytes32 poolId) view returns(uint128 liquidity)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetLiquidity(poolId [32]byte) (*big.Int, error) {
	return _UniswapV4StateView.Contract.GetLiquidity(&_UniswapV4StateView.CallOpts, poolId)
}

// GetLiquidity is a free data retrieval call binding the contract method 0xfa6793d5.
//
// Solidity: function getLiquidity(bytes32 poolId) view returns(uint128 liquidity)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetLiquidity(poolId [32]byte) (*big.Int, error) {
	return _UniswapV4StateView.Contract.GetLiquidity(&_UniswapV4StateView.CallOpts, poolId)
}

// GetPositionInfo is a free data retrieval call binding the contract method 0x97fd7b42.
//
// Solidity: function getPositionInfo(bytes32 poolId, bytes32 positionId) view returns(uint128 liquidity, uint256 feeGrowthInside0LastX128, uint256 feeGrowthInside1LastX128)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetPositionInfo(opts *bind.CallOpts, poolId [32]byte, positionId [32]byte) (struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getPositionInfo", poolId, positionId)

	outstruct := new(struct {
		Liquidity                *big.Int
		FeeGrowthInside0LastX128 *big.Int
		FeeGrowthInside1LastX128 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Liquidity = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthInside0LastX128 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthInside1LastX128 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPositionInfo is a free data retrieval call binding the contract method 0x97fd7b42.
//
// Solidity: function getPositionInfo(bytes32 poolId, bytes32 positionId) view returns(uint128 liquidity, uint256 feeGrowthInside0LastX128, uint256 feeGrowthInside1LastX128)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetPositionInfo(poolId [32]byte, positionId [32]byte) (struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetPositionInfo(&_UniswapV4StateView.CallOpts, poolId, positionId)
}

// GetPositionInfo is a free data retrieval call binding the contract method 0x97fd7b42.
//
// Solidity: function getPositionInfo(bytes32 poolId, bytes32 positionId) view returns(uint128 liquidity, uint256 feeGrowthInside0LastX128, uint256 feeGrowthInside1LastX128)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetPositionInfo(poolId [32]byte, positionId [32]byte) (struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetPositionInfo(&_UniswapV4StateView.CallOpts, poolId, positionId)
}

// GetPositionInfo0 is a free data retrieval call binding the contract method 0xdacf1d2f.
//
// Solidity: function getPositionInfo(bytes32 poolId, address owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns(uint128 liquidity, uint256 feeGrowthInside0LastX128, uint256 feeGrowthInside1LastX128)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetPositionInfo0(opts *bind.CallOpts, poolId [32]byte, owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getPositionInfo0", poolId, owner, tickLower, tickUpper, salt)

	outstruct := new(struct {
		Liquidity                *big.Int
		FeeGrowthInside0LastX128 *big.Int
		FeeGrowthInside1LastX128 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Liquidity = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthInside0LastX128 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthInside1LastX128 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPositionInfo0 is a free data retrieval call binding the contract method 0xdacf1d2f.
//
// Solidity: function getPositionInfo(bytes32 poolId, address owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns(uint128 liquidity, uint256 feeGrowthInside0LastX128, uint256 feeGrowthInside1LastX128)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetPositionInfo0(poolId [32]byte, owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetPositionInfo0(&_UniswapV4StateView.CallOpts, poolId, owner, tickLower, tickUpper, salt)
}

// GetPositionInfo0 is a free data retrieval call binding the contract method 0xdacf1d2f.
//
// Solidity: function getPositionInfo(bytes32 poolId, address owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns(uint128 liquidity, uint256 feeGrowthInside0LastX128, uint256 feeGrowthInside1LastX128)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetPositionInfo0(poolId [32]byte, owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetPositionInfo0(&_UniswapV4StateView.CallOpts, poolId, owner, tickLower, tickUpper, salt)
}

// GetPositionLiquidity is a free data retrieval call binding the contract method 0xf0928f29.
//
// Solidity: function getPositionLiquidity(bytes32 poolId, bytes32 positionId) view returns(uint128 liquidity)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetPositionLiquidity(opts *bind.CallOpts, poolId [32]byte, positionId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getPositionLiquidity", poolId, positionId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPositionLiquidity is a free data retrieval call binding the contract method 0xf0928f29.
//
// Solidity: function getPositionLiquidity(bytes32 poolId, bytes32 positionId) view returns(uint128 liquidity)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetPositionLiquidity(poolId [32]byte, positionId [32]byte) (*big.Int, error) {
	return _UniswapV4StateView.Contract.GetPositionLiquidity(&_UniswapV4StateView.CallOpts, poolId, positionId)
}

// GetPositionLiquidity is a free data retrieval call binding the contract method 0xf0928f29.
//
// Solidity: function getPositionLiquidity(bytes32 poolId, bytes32 positionId) view returns(uint128 liquidity)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetPositionLiquidity(poolId [32]byte, positionId [32]byte) (*big.Int, error) {
	return _UniswapV4StateView.Contract.GetPositionLiquidity(&_UniswapV4StateView.CallOpts, poolId, positionId)
}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 poolId) view returns(uint160 sqrtPriceX96, int24 tick, uint24 protocolFee, uint24 lpFee)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetSlot0(opts *bind.CallOpts, poolId [32]byte) (struct {
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	LpFee        *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getSlot0", poolId)

	outstruct := new(struct {
		SqrtPriceX96 *big.Int
		Tick         *big.Int
		ProtocolFee  *big.Int
		LpFee        *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtPriceX96 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Tick = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ProtocolFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.LpFee = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 poolId) view returns(uint160 sqrtPriceX96, int24 tick, uint24 protocolFee, uint24 lpFee)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetSlot0(poolId [32]byte) (struct {
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	LpFee        *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetSlot0(&_UniswapV4StateView.CallOpts, poolId)
}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 poolId) view returns(uint160 sqrtPriceX96, int24 tick, uint24 protocolFee, uint24 lpFee)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetSlot0(poolId [32]byte) (struct {
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	LpFee        *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetSlot0(&_UniswapV4StateView.CallOpts, poolId)
}

// GetTickBitmap is a free data retrieval call binding the contract method 0x1c7ccb4c.
//
// Solidity: function getTickBitmap(bytes32 poolId, int16 tick) view returns(uint256 tickBitmap)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetTickBitmap(opts *bind.CallOpts, poolId [32]byte, tick int16) (*big.Int, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getTickBitmap", poolId, tick)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTickBitmap is a free data retrieval call binding the contract method 0x1c7ccb4c.
//
// Solidity: function getTickBitmap(bytes32 poolId, int16 tick) view returns(uint256 tickBitmap)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetTickBitmap(poolId [32]byte, tick int16) (*big.Int, error) {
	return _UniswapV4StateView.Contract.GetTickBitmap(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickBitmap is a free data retrieval call binding the contract method 0x1c7ccb4c.
//
// Solidity: function getTickBitmap(bytes32 poolId, int16 tick) view returns(uint256 tickBitmap)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetTickBitmap(poolId [32]byte, tick int16) (*big.Int, error) {
	return _UniswapV4StateView.Contract.GetTickBitmap(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickFeeGrowthOutside is a free data retrieval call binding the contract method 0x8a2bb9e6.
//
// Solidity: function getTickFeeGrowthOutside(bytes32 poolId, int24 tick) view returns(uint256 feeGrowthOutside0X128, uint256 feeGrowthOutside1X128)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetTickFeeGrowthOutside(opts *bind.CallOpts, poolId [32]byte, tick *big.Int) (struct {
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getTickFeeGrowthOutside", poolId, tick)

	outstruct := new(struct {
		FeeGrowthOutside0X128 *big.Int
		FeeGrowthOutside1X128 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeGrowthOutside0X128 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthOutside1X128 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTickFeeGrowthOutside is a free data retrieval call binding the contract method 0x8a2bb9e6.
//
// Solidity: function getTickFeeGrowthOutside(bytes32 poolId, int24 tick) view returns(uint256 feeGrowthOutside0X128, uint256 feeGrowthOutside1X128)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetTickFeeGrowthOutside(poolId [32]byte, tick *big.Int) (struct {
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetTickFeeGrowthOutside(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickFeeGrowthOutside is a free data retrieval call binding the contract method 0x8a2bb9e6.
//
// Solidity: function getTickFeeGrowthOutside(bytes32 poolId, int24 tick) view returns(uint256 feeGrowthOutside0X128, uint256 feeGrowthOutside1X128)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetTickFeeGrowthOutside(poolId [32]byte, tick *big.Int) (struct {
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetTickFeeGrowthOutside(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickInfo is a free data retrieval call binding the contract method 0x7c40f1fe.
//
// Solidity: function getTickInfo(bytes32 poolId, int24 tick) view returns(uint128 liquidityGross, int128 liquidityNet, uint256 feeGrowthOutside0X128, uint256 feeGrowthOutside1X128)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetTickInfo(opts *bind.CallOpts, poolId [32]byte, tick *big.Int) (struct {
	LiquidityGross        *big.Int
	LiquidityNet          *big.Int
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getTickInfo", poolId, tick)

	outstruct := new(struct {
		LiquidityGross        *big.Int
		LiquidityNet          *big.Int
		FeeGrowthOutside0X128 *big.Int
		FeeGrowthOutside1X128 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LiquidityGross = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LiquidityNet = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthOutside0X128 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthOutside1X128 = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTickInfo is a free data retrieval call binding the contract method 0x7c40f1fe.
//
// Solidity: function getTickInfo(bytes32 poolId, int24 tick) view returns(uint128 liquidityGross, int128 liquidityNet, uint256 feeGrowthOutside0X128, uint256 feeGrowthOutside1X128)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetTickInfo(poolId [32]byte, tick *big.Int) (struct {
	LiquidityGross        *big.Int
	LiquidityNet          *big.Int
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetTickInfo(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickInfo is a free data retrieval call binding the contract method 0x7c40f1fe.
//
// Solidity: function getTickInfo(bytes32 poolId, int24 tick) view returns(uint128 liquidityGross, int128 liquidityNet, uint256 feeGrowthOutside0X128, uint256 feeGrowthOutside1X128)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetTickInfo(poolId [32]byte, tick *big.Int) (struct {
	LiquidityGross        *big.Int
	LiquidityNet          *big.Int
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetTickInfo(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickLiquidity is a free data retrieval call binding the contract method 0xcaedab54.
//
// Solidity: function getTickLiquidity(bytes32 poolId, int24 tick) view returns(uint128 liquidityGross, int128 liquidityNet)
func (_UniswapV4StateView *UniswapV4StateViewCaller) GetTickLiquidity(opts *bind.CallOpts, poolId [32]byte, tick *big.Int) (struct {
	LiquidityGross *big.Int
	LiquidityNet   *big.Int
}, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "getTickLiquidity", poolId, tick)

	outstruct := new(struct {
		LiquidityGross *big.Int
		LiquidityNet   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LiquidityGross = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LiquidityNet = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTickLiquidity is a free data retrieval call binding the contract method 0xcaedab54.
//
// Solidity: function getTickLiquidity(bytes32 poolId, int24 tick) view returns(uint128 liquidityGross, int128 liquidityNet)
func (_UniswapV4StateView *UniswapV4StateViewSession) GetTickLiquidity(poolId [32]byte, tick *big.Int) (struct {
	LiquidityGross *big.Int
	LiquidityNet   *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetTickLiquidity(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// GetTickLiquidity is a free data retrieval call binding the contract method 0xcaedab54.
//
// Solidity: function getTickLiquidity(bytes32 poolId, int24 tick) view returns(uint128 liquidityGross, int128 liquidityNet)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) GetTickLiquidity(poolId [32]byte, tick *big.Int) (struct {
	LiquidityGross *big.Int
	LiquidityNet   *big.Int
}, error) {
	return _UniswapV4StateView.Contract.GetTickLiquidity(&_UniswapV4StateView.CallOpts, poolId, tick)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_UniswapV4StateView *UniswapV4StateViewCaller) PoolManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _UniswapV4StateView.contract.Call(opts, &out, "poolManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_UniswapV4StateView *UniswapV4StateViewSession) PoolManager() (common.Address, error) {
	return _UniswapV4StateView.Contract.PoolManager(&_UniswapV4StateView.CallOpts)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_UniswapV4StateView *UniswapV4StateViewCallerSession) PoolManager() (common.Address, error) {
	return _UniswapV4StateView.Contract.PoolManager(&_UniswapV4StateView.CallOpts)
}
