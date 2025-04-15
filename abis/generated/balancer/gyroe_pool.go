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

// GyroECLPMathDerivedParams is an auto generated low-level Go binding around an user-defined struct.
type GyroECLPMathDerivedParams struct {
	TauAlpha GyroECLPMathVector2
	TauBeta  GyroECLPMathVector2
	U        *big.Int
	V        *big.Int
	W        *big.Int
	Z        *big.Int
	DSq      *big.Int
}

// GyroECLPMathParams is an auto generated low-level Go binding around an user-defined struct.
type GyroECLPMathParams struct {
	Alpha  *big.Int
	Beta   *big.Int
	C      *big.Int
	S      *big.Int
	Lambda *big.Int
}

// GyroECLPMathVector2 is an auto generated low-level Go binding around an user-defined struct.
type GyroECLPMathVector2 struct {
	X *big.Int
	Y *big.Int
}

// BalancerV2GyroEPoolMetaData contains all meta data concerning the BalancerV2GyroEPool contract.
var BalancerV2GyroEPoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"capManager\",\"type\":\"address\"}],\"name\":\"CapManagerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"derivedParamsValidated\",\"type\":\"bool\"}],\"name\":\"ECLPDerivedParamsValidated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paramsValidated\",\"type\":\"bool\"}],\"name\":\"ECLPParamsValidated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"invariantAfterJoin\",\"type\":\"uint256\"}],\"name\":\"InvariantAterInitializeJoin\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldInvariant\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newInvariant\",\"type\":\"uint256\"}],\"name\":\"InvariantOldAndNew\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPauseManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPauseManager\",\"type\":\"address\"}],\"name\":\"PauseManagerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"PausedLocally\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"components\":[{\"internalType\":\"int256\",\"name\":\"x\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"indexed\":false,\"internalType\":\"structGyroECLPMath.Vector2\",\"name\":\"invariant\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"SwapParams\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"UnpausedLocally\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"capManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pauseManager\",\"type\":\"address\"}],\"name\":\"changePauseManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getECLPParams\",\"outputs\":[{\"components\":[{\"internalType\":\"int256\",\"name\":\"alpha\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"beta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"c\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"s\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"lambda\",\"type\":\"int256\"}],\"internalType\":\"structGyroECLPMath.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"int256\",\"name\":\"x\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"internalType\":\"structGyroECLPMath.Vector2\",\"name\":\"tauAlpha\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int256\",\"name\":\"x\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"internalType\":\"structGyroECLPMath.Vector2\",\"name\":\"tauBeta\",\"type\":\"tuple\"},{\"internalType\":\"int256\",\"name\":\"u\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"v\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"w\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"z\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"dSq\",\"type\":\"int256\"}],\"internalType\":\"structGyroECLPMath.DerivedParams\",\"name\":\"d\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMiscData\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"logInvariant\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logTotalSupply\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"oracleSampleCreationTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleIndex\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"oracleEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNormalizedWeights\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodEndTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"spotPrice\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenRates\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rate0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rate1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gyroConfig\",\"outputs\":[{\"internalType\":\"contractIGyroConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onExitPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onJoinPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"dueProtocolFeeAmounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryExit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryJoin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rateProvider0\",\"outputs\":[{\"internalType\":\"contractIRateProvider\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rateProvider1\",\"outputs\":[{\"internalType\":\"contractIRateProvider\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_capManager\",\"type\":\"address\"}],\"name\":\"setCapManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setSwapFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BalancerV2GyroEPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV2GyroEPoolMetaData.ABI instead.
var BalancerV2GyroEPoolABI = BalancerV2GyroEPoolMetaData.ABI

// BalancerV2GyroEPool is an auto generated Go binding around an Ethereum contract.
type BalancerV2GyroEPool struct {
	BalancerV2GyroEPoolCaller     // Read-only binding to the contract
	BalancerV2GyroEPoolTransactor // Write-only binding to the contract
	BalancerV2GyroEPoolFilterer   // Log filterer for contract events
}

// BalancerV2GyroEPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV2GyroEPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2GyroEPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV2GyroEPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2GyroEPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV2GyroEPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2GyroEPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV2GyroEPoolSession struct {
	Contract     *BalancerV2GyroEPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// BalancerV2GyroEPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV2GyroEPoolCallerSession struct {
	Contract *BalancerV2GyroEPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// BalancerV2GyroEPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV2GyroEPoolTransactorSession struct {
	Contract     *BalancerV2GyroEPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// BalancerV2GyroEPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV2GyroEPoolRaw struct {
	Contract *BalancerV2GyroEPool // Generic contract binding to access the raw methods on
}

// BalancerV2GyroEPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV2GyroEPoolCallerRaw struct {
	Contract *BalancerV2GyroEPoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV2GyroEPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV2GyroEPoolTransactorRaw struct {
	Contract *BalancerV2GyroEPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV2GyroEPool creates a new instance of BalancerV2GyroEPool, bound to a specific deployed contract.
func NewBalancerV2GyroEPool(address common.Address, backend bind.ContractBackend) (*BalancerV2GyroEPool, error) {
	contract, err := bindBalancerV2GyroEPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPool{BalancerV2GyroEPoolCaller: BalancerV2GyroEPoolCaller{contract: contract}, BalancerV2GyroEPoolTransactor: BalancerV2GyroEPoolTransactor{contract: contract}, BalancerV2GyroEPoolFilterer: BalancerV2GyroEPoolFilterer{contract: contract}}, nil
}

// NewBalancerV2GyroEPoolCaller creates a new read-only instance of BalancerV2GyroEPool, bound to a specific deployed contract.
func NewBalancerV2GyroEPoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV2GyroEPoolCaller, error) {
	contract, err := bindBalancerV2GyroEPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolCaller{contract: contract}, nil
}

// NewBalancerV2GyroEPoolTransactor creates a new write-only instance of BalancerV2GyroEPool, bound to a specific deployed contract.
func NewBalancerV2GyroEPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV2GyroEPoolTransactor, error) {
	contract, err := bindBalancerV2GyroEPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolTransactor{contract: contract}, nil
}

// NewBalancerV2GyroEPoolFilterer creates a new log filterer instance of BalancerV2GyroEPool, bound to a specific deployed contract.
func NewBalancerV2GyroEPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV2GyroEPoolFilterer, error) {
	contract, err := bindBalancerV2GyroEPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolFilterer{contract: contract}, nil
}

// bindBalancerV2GyroEPool binds a generic wrapper to an already deployed contract.
func bindBalancerV2GyroEPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV2GyroEPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2GyroEPool.Contract.BalancerV2GyroEPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.BalancerV2GyroEPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.BalancerV2GyroEPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2GyroEPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2GyroEPool.Contract.DOMAINSEPARATOR(&_BalancerV2GyroEPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2GyroEPool.Contract.DOMAINSEPARATOR(&_BalancerV2GyroEPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.Allowance(&_BalancerV2GyroEPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.Allowance(&_BalancerV2GyroEPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.BalanceOf(&_BalancerV2GyroEPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.BalanceOf(&_BalancerV2GyroEPool.CallOpts, account)
}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) CapManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "capManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) CapManager() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.CapManager(&_BalancerV2GyroEPool.CallOpts)
}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) CapManager() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.CapManager(&_BalancerV2GyroEPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Decimals() (uint8, error) {
	return _BalancerV2GyroEPool.Contract.Decimals(&_BalancerV2GyroEPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) Decimals() (uint8, error) {
	return _BalancerV2GyroEPool.Contract.Decimals(&_BalancerV2GyroEPool.CallOpts)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2GyroEPool.Contract.GetActionId(&_BalancerV2GyroEPool.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2GyroEPool.Contract.GetActionId(&_BalancerV2GyroEPool.CallOpts, selector)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GetAuthorizer(&_BalancerV2GyroEPool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GetAuthorizer(&_BalancerV2GyroEPool.CallOpts)
}

// GetECLPParams is a free data retrieval call binding the contract method 0x7be219a2.
//
// Solidity: function getECLPParams() view returns((int256,int256,int256,int256,int256) params, ((int256,int256),(int256,int256),int256,int256,int256,int256,int256) d)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetECLPParams(opts *bind.CallOpts) (struct {
	Params GyroECLPMathParams
	D      GyroECLPMathDerivedParams
}, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getECLPParams")

	outstruct := new(struct {
		Params GyroECLPMathParams
		D      GyroECLPMathDerivedParams
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Params = *abi.ConvertType(out[0], new(GyroECLPMathParams)).(*GyroECLPMathParams)
	outstruct.D = *abi.ConvertType(out[1], new(GyroECLPMathDerivedParams)).(*GyroECLPMathDerivedParams)

	return *outstruct, err

}

// GetECLPParams is a free data retrieval call binding the contract method 0x7be219a2.
//
// Solidity: function getECLPParams() view returns((int256,int256,int256,int256,int256) params, ((int256,int256),(int256,int256),int256,int256,int256,int256,int256) d)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetECLPParams() (struct {
	Params GyroECLPMathParams
	D      GyroECLPMathDerivedParams
}, error) {
	return _BalancerV2GyroEPool.Contract.GetECLPParams(&_BalancerV2GyroEPool.CallOpts)
}

// GetECLPParams is a free data retrieval call binding the contract method 0x7be219a2.
//
// Solidity: function getECLPParams() view returns((int256,int256,int256,int256,int256) params, ((int256,int256),(int256,int256),int256,int256,int256,int256,int256) d)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetECLPParams() (struct {
	Params GyroECLPMathParams
	D      GyroECLPMathDerivedParams
}, error) {
	return _BalancerV2GyroEPool.Contract.GetECLPParams(&_BalancerV2GyroEPool.CallOpts)
}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetInvariant(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getInvariant")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetInvariant() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetInvariant(&_BalancerV2GyroEPool.CallOpts)
}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetInvariant() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetInvariant(&_BalancerV2GyroEPool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetLastInvariant(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getLastInvariant")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetLastInvariant() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetLastInvariant(&_BalancerV2GyroEPool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetLastInvariant() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetLastInvariant(&_BalancerV2GyroEPool.CallOpts)
}

// GetMiscData is a free data retrieval call binding the contract method 0x4a6b0b15.
//
// Solidity: function getMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled, uint256 swapFeePercentage)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetMiscData(opts *bind.CallOpts) (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
	SwapFeePercentage             *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getMiscData")

	outstruct := new(struct {
		LogInvariant                  *big.Int
		LogTotalSupply                *big.Int
		OracleSampleCreationTimestamp *big.Int
		OracleIndex                   *big.Int
		OracleEnabled                 bool
		SwapFeePercentage             *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LogInvariant = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LogTotalSupply = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.OracleSampleCreationTimestamp = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OracleIndex = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.OracleEnabled = *abi.ConvertType(out[4], new(bool)).(*bool)
	outstruct.SwapFeePercentage = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetMiscData is a free data retrieval call binding the contract method 0x4a6b0b15.
//
// Solidity: function getMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled, uint256 swapFeePercentage)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetMiscData() (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
	SwapFeePercentage             *big.Int
}, error) {
	return _BalancerV2GyroEPool.Contract.GetMiscData(&_BalancerV2GyroEPool.CallOpts)
}

// GetMiscData is a free data retrieval call binding the contract method 0x4a6b0b15.
//
// Solidity: function getMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled, uint256 swapFeePercentage)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetMiscData() (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
	SwapFeePercentage             *big.Int
}, error) {
	return _BalancerV2GyroEPool.Contract.GetMiscData(&_BalancerV2GyroEPool.CallOpts)
}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetNormalizedWeights(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getNormalizedWeights")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetNormalizedWeights() ([]*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetNormalizedWeights(&_BalancerV2GyroEPool.CallOpts)
}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetNormalizedWeights() ([]*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetNormalizedWeights(&_BalancerV2GyroEPool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetOwner() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GetOwner(&_BalancerV2GyroEPool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetOwner() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GetOwner(&_BalancerV2GyroEPool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetPausedState(opts *bind.CallOpts) (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getPausedState")

	outstruct := new(struct {
		Paused              bool
		PauseWindowEndTime  *big.Int
		BufferPeriodEndTime *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Paused = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.PauseWindowEndTime = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BufferPeriodEndTime = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2GyroEPool.Contract.GetPausedState(&_BalancerV2GyroEPool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2GyroEPool.Contract.GetPausedState(&_BalancerV2GyroEPool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetPoolId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getPoolId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2GyroEPool.Contract.GetPoolId(&_BalancerV2GyroEPool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2GyroEPool.Contract.GetPoolId(&_BalancerV2GyroEPool.CallOpts)
}

// GetPrice is a free data retrieval call binding the contract method 0x98d5fdca.
//
// Solidity: function getPrice() view returns(uint256 spotPrice)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice is a free data retrieval call binding the contract method 0x98d5fdca.
//
// Solidity: function getPrice() view returns(uint256 spotPrice)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetPrice() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetPrice(&_BalancerV2GyroEPool.CallOpts)
}

// GetPrice is a free data retrieval call binding the contract method 0x98d5fdca.
//
// Solidity: function getPrice() view returns(uint256 spotPrice)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetPrice() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetPrice(&_BalancerV2GyroEPool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetRate() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetRate(&_BalancerV2GyroEPool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetRate() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetRate(&_BalancerV2GyroEPool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetSwapFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getSwapFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetSwapFeePercentage(&_BalancerV2GyroEPool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.GetSwapFeePercentage(&_BalancerV2GyroEPool.CallOpts)
}

// GetTokenRates is a free data retrieval call binding the contract method 0x702ec091.
//
// Solidity: function getTokenRates() view returns(uint256 rate0, uint256 rate1)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetTokenRates(opts *bind.CallOpts) (struct {
	Rate0 *big.Int
	Rate1 *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getTokenRates")

	outstruct := new(struct {
		Rate0 *big.Int
		Rate1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Rate0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Rate1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTokenRates is a free data retrieval call binding the contract method 0x702ec091.
//
// Solidity: function getTokenRates() view returns(uint256 rate0, uint256 rate1)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetTokenRates() (struct {
	Rate0 *big.Int
	Rate1 *big.Int
}, error) {
	return _BalancerV2GyroEPool.Contract.GetTokenRates(&_BalancerV2GyroEPool.CallOpts)
}

// GetTokenRates is a free data retrieval call binding the contract method 0x702ec091.
//
// Solidity: function getTokenRates() view returns(uint256 rate0, uint256 rate1)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetTokenRates() (struct {
	Rate0 *big.Int
	Rate1 *big.Int
}, error) {
	return _BalancerV2GyroEPool.Contract.GetTokenRates(&_BalancerV2GyroEPool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GetVault() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GetVault(&_BalancerV2GyroEPool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GetVault() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GetVault(&_BalancerV2GyroEPool.CallOpts)
}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) GyroConfig(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "gyroConfig")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) GyroConfig() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GyroConfig(&_BalancerV2GyroEPool.CallOpts)
}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) GyroConfig() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.GyroConfig(&_BalancerV2GyroEPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Name() (string, error) {
	return _BalancerV2GyroEPool.Contract.Name(&_BalancerV2GyroEPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) Name() (string, error) {
	return _BalancerV2GyroEPool.Contract.Name(&_BalancerV2GyroEPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.Nonces(&_BalancerV2GyroEPool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.Nonces(&_BalancerV2GyroEPool.CallOpts, owner)
}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) PauseManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "pauseManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) PauseManager() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.PauseManager(&_BalancerV2GyroEPool.CallOpts)
}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) PauseManager() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.PauseManager(&_BalancerV2GyroEPool.CallOpts)
}

// RateProvider0 is a free data retrieval call binding the contract method 0x828a7c34.
//
// Solidity: function rateProvider0() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) RateProvider0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "rateProvider0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RateProvider0 is a free data retrieval call binding the contract method 0x828a7c34.
//
// Solidity: function rateProvider0() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) RateProvider0() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.RateProvider0(&_BalancerV2GyroEPool.CallOpts)
}

// RateProvider0 is a free data retrieval call binding the contract method 0x828a7c34.
//
// Solidity: function rateProvider0() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) RateProvider0() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.RateProvider0(&_BalancerV2GyroEPool.CallOpts)
}

// RateProvider1 is a free data retrieval call binding the contract method 0x62ced092.
//
// Solidity: function rateProvider1() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) RateProvider1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "rateProvider1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RateProvider1 is a free data retrieval call binding the contract method 0x62ced092.
//
// Solidity: function rateProvider1() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) RateProvider1() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.RateProvider1(&_BalancerV2GyroEPool.CallOpts)
}

// RateProvider1 is a free data retrieval call binding the contract method 0x62ced092.
//
// Solidity: function rateProvider1() view returns(address)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) RateProvider1() (common.Address, error) {
	return _BalancerV2GyroEPool.Contract.RateProvider1(&_BalancerV2GyroEPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Symbol() (string, error) {
	return _BalancerV2GyroEPool.Contract.Symbol(&_BalancerV2GyroEPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) Symbol() (string, error) {
	return _BalancerV2GyroEPool.Contract.Symbol(&_BalancerV2GyroEPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2GyroEPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.TotalSupply(&_BalancerV2GyroEPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2GyroEPool.Contract.TotalSupply(&_BalancerV2GyroEPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Approve(&_BalancerV2GyroEPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Approve(&_BalancerV2GyroEPool.TransactOpts, spender, amount)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) ChangePauseManager(opts *bind.TransactOpts, _pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "changePauseManager", _pauseManager)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) ChangePauseManager(_pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.ChangePauseManager(&_BalancerV2GyroEPool.TransactOpts, _pauseManager)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) ChangePauseManager(_pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.ChangePauseManager(&_BalancerV2GyroEPool.TransactOpts, _pauseManager)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "decreaseAllowance", spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.DecreaseAllowance(&_BalancerV2GyroEPool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.DecreaseAllowance(&_BalancerV2GyroEPool.TransactOpts, spender, amount)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.IncreaseAllowance(&_BalancerV2GyroEPool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.IncreaseAllowance(&_BalancerV2GyroEPool.TransactOpts, spender, addedValue)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) OnExitPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "onExitPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.OnExitPool(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.OnExitPool(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) OnJoinPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "onJoinPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.OnJoinPool(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.OnJoinPool(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Pause() (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Pause(&_BalancerV2GyroEPool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) Pause() (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Pause(&_BalancerV2GyroEPool.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Permit(&_BalancerV2GyroEPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Permit(&_BalancerV2GyroEPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) QueryExit(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "queryExit", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.QueryExit(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.QueryExit(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) QueryJoin(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "queryJoin", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.QueryJoin(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.QueryJoin(&_BalancerV2GyroEPool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) SetCapManager(opts *bind.TransactOpts, _capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "setCapManager", _capManager)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) SetCapManager(_capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.SetCapManager(&_BalancerV2GyroEPool.TransactOpts, _capManager)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) SetCapManager(_capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.SetCapManager(&_BalancerV2GyroEPool.TransactOpts, _capManager)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) SetPaused(opts *bind.TransactOpts, paused bool) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "setPaused", paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.SetPaused(&_BalancerV2GyroEPool.TransactOpts, paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.SetPaused(&_BalancerV2GyroEPool.TransactOpts, paused)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) SetSwapFeePercentage(opts *bind.TransactOpts, swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "setSwapFeePercentage", swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.SetSwapFeePercentage(&_BalancerV2GyroEPool.TransactOpts, swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.SetSwapFeePercentage(&_BalancerV2GyroEPool.TransactOpts, swapFeePercentage)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Transfer(&_BalancerV2GyroEPool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Transfer(&_BalancerV2GyroEPool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.TransferFrom(&_BalancerV2GyroEPool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.TransferFrom(&_BalancerV2GyroEPool.TransactOpts, sender, recipient, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2GyroEPool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Unpause(&_BalancerV2GyroEPool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2GyroEPool.Contract.Unpause(&_BalancerV2GyroEPool.TransactOpts)
}

// BalancerV2GyroEPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolApprovalIterator struct {
	Event *BalancerV2GyroEPoolApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolApproval)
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
		it.Event = new(BalancerV2GyroEPoolApproval)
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
func (it *BalancerV2GyroEPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolApproval represents a Approval event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*BalancerV2GyroEPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolApprovalIterator{contract: _BalancerV2GyroEPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolApproval)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseApproval(log types.Log) (*BalancerV2GyroEPoolApproval, error) {
	event := new(BalancerV2GyroEPoolApproval)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolCapManagerUpdatedIterator is returned from FilterCapManagerUpdated and is used to iterate over the raw logs and unpacked data for CapManagerUpdated events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolCapManagerUpdatedIterator struct {
	Event *BalancerV2GyroEPoolCapManagerUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolCapManagerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolCapManagerUpdated)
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
		it.Event = new(BalancerV2GyroEPoolCapManagerUpdated)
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
func (it *BalancerV2GyroEPoolCapManagerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolCapManagerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolCapManagerUpdated represents a CapManagerUpdated event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolCapManagerUpdated struct {
	CapManager common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCapManagerUpdated is a free log retrieval operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterCapManagerUpdated(opts *bind.FilterOpts) (*BalancerV2GyroEPoolCapManagerUpdatedIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "CapManagerUpdated")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolCapManagerUpdatedIterator{contract: _BalancerV2GyroEPool.contract, event: "CapManagerUpdated", logs: logs, sub: sub}, nil
}

// WatchCapManagerUpdated is a free log subscription operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchCapManagerUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolCapManagerUpdated) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "CapManagerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolCapManagerUpdated)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "CapManagerUpdated", log); err != nil {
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

// ParseCapManagerUpdated is a log parse operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseCapManagerUpdated(log types.Log) (*BalancerV2GyroEPoolCapManagerUpdated, error) {
	event := new(BalancerV2GyroEPoolCapManagerUpdated)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "CapManagerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator is returned from FilterECLPDerivedParamsValidated and is used to iterate over the raw logs and unpacked data for ECLPDerivedParamsValidated events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator struct {
	Event *BalancerV2GyroEPoolECLPDerivedParamsValidated // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolECLPDerivedParamsValidated)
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
		it.Event = new(BalancerV2GyroEPoolECLPDerivedParamsValidated)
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
func (it *BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolECLPDerivedParamsValidated represents a ECLPDerivedParamsValidated event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolECLPDerivedParamsValidated struct {
	DerivedParamsValidated bool
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterECLPDerivedParamsValidated is a free log retrieval operation binding the contract event 0x614fd1489cdee8181582fbbc1933d6870cd06c6f22d314b97a650ffa547c6ccd.
//
// Solidity: event ECLPDerivedParamsValidated(bool derivedParamsValidated)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterECLPDerivedParamsValidated(opts *bind.FilterOpts) (*BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "ECLPDerivedParamsValidated")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolECLPDerivedParamsValidatedIterator{contract: _BalancerV2GyroEPool.contract, event: "ECLPDerivedParamsValidated", logs: logs, sub: sub}, nil
}

// WatchECLPDerivedParamsValidated is a free log subscription operation binding the contract event 0x614fd1489cdee8181582fbbc1933d6870cd06c6f22d314b97a650ffa547c6ccd.
//
// Solidity: event ECLPDerivedParamsValidated(bool derivedParamsValidated)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchECLPDerivedParamsValidated(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolECLPDerivedParamsValidated) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "ECLPDerivedParamsValidated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolECLPDerivedParamsValidated)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "ECLPDerivedParamsValidated", log); err != nil {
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

// ParseECLPDerivedParamsValidated is a log parse operation binding the contract event 0x614fd1489cdee8181582fbbc1933d6870cd06c6f22d314b97a650ffa547c6ccd.
//
// Solidity: event ECLPDerivedParamsValidated(bool derivedParamsValidated)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseECLPDerivedParamsValidated(log types.Log) (*BalancerV2GyroEPoolECLPDerivedParamsValidated, error) {
	event := new(BalancerV2GyroEPoolECLPDerivedParamsValidated)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "ECLPDerivedParamsValidated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolECLPParamsValidatedIterator is returned from FilterECLPParamsValidated and is used to iterate over the raw logs and unpacked data for ECLPParamsValidated events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolECLPParamsValidatedIterator struct {
	Event *BalancerV2GyroEPoolECLPParamsValidated // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolECLPParamsValidatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolECLPParamsValidated)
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
		it.Event = new(BalancerV2GyroEPoolECLPParamsValidated)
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
func (it *BalancerV2GyroEPoolECLPParamsValidatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolECLPParamsValidatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolECLPParamsValidated represents a ECLPParamsValidated event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolECLPParamsValidated struct {
	ParamsValidated bool
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterECLPParamsValidated is a free log retrieval operation binding the contract event 0xf468331437e1ec2fec64fc27f23a28b085a09e90f385338d4b58cb6386079777.
//
// Solidity: event ECLPParamsValidated(bool paramsValidated)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterECLPParamsValidated(opts *bind.FilterOpts) (*BalancerV2GyroEPoolECLPParamsValidatedIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "ECLPParamsValidated")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolECLPParamsValidatedIterator{contract: _BalancerV2GyroEPool.contract, event: "ECLPParamsValidated", logs: logs, sub: sub}, nil
}

// WatchECLPParamsValidated is a free log subscription operation binding the contract event 0xf468331437e1ec2fec64fc27f23a28b085a09e90f385338d4b58cb6386079777.
//
// Solidity: event ECLPParamsValidated(bool paramsValidated)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchECLPParamsValidated(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolECLPParamsValidated) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "ECLPParamsValidated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolECLPParamsValidated)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "ECLPParamsValidated", log); err != nil {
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

// ParseECLPParamsValidated is a log parse operation binding the contract event 0xf468331437e1ec2fec64fc27f23a28b085a09e90f385338d4b58cb6386079777.
//
// Solidity: event ECLPParamsValidated(bool paramsValidated)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseECLPParamsValidated(log types.Log) (*BalancerV2GyroEPoolECLPParamsValidated, error) {
	event := new(BalancerV2GyroEPoolECLPParamsValidated)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "ECLPParamsValidated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolInvariantAterInitializeJoinIterator is returned from FilterInvariantAterInitializeJoin and is used to iterate over the raw logs and unpacked data for InvariantAterInitializeJoin events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolInvariantAterInitializeJoinIterator struct {
	Event *BalancerV2GyroEPoolInvariantAterInitializeJoin // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolInvariantAterInitializeJoinIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolInvariantAterInitializeJoin)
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
		it.Event = new(BalancerV2GyroEPoolInvariantAterInitializeJoin)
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
func (it *BalancerV2GyroEPoolInvariantAterInitializeJoinIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolInvariantAterInitializeJoinIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolInvariantAterInitializeJoin represents a InvariantAterInitializeJoin event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolInvariantAterInitializeJoin struct {
	InvariantAfterJoin *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterInvariantAterInitializeJoin is a free log retrieval operation binding the contract event 0xaf65f1a72bf4f8bc48e8153858e1f7b307ce39c88361a677c0a79c2a1ae571ef.
//
// Solidity: event InvariantAterInitializeJoin(uint256 invariantAfterJoin)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterInvariantAterInitializeJoin(opts *bind.FilterOpts) (*BalancerV2GyroEPoolInvariantAterInitializeJoinIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "InvariantAterInitializeJoin")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolInvariantAterInitializeJoinIterator{contract: _BalancerV2GyroEPool.contract, event: "InvariantAterInitializeJoin", logs: logs, sub: sub}, nil
}

// WatchInvariantAterInitializeJoin is a free log subscription operation binding the contract event 0xaf65f1a72bf4f8bc48e8153858e1f7b307ce39c88361a677c0a79c2a1ae571ef.
//
// Solidity: event InvariantAterInitializeJoin(uint256 invariantAfterJoin)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchInvariantAterInitializeJoin(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolInvariantAterInitializeJoin) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "InvariantAterInitializeJoin")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolInvariantAterInitializeJoin)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "InvariantAterInitializeJoin", log); err != nil {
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

// ParseInvariantAterInitializeJoin is a log parse operation binding the contract event 0xaf65f1a72bf4f8bc48e8153858e1f7b307ce39c88361a677c0a79c2a1ae571ef.
//
// Solidity: event InvariantAterInitializeJoin(uint256 invariantAfterJoin)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseInvariantAterInitializeJoin(log types.Log) (*BalancerV2GyroEPoolInvariantAterInitializeJoin, error) {
	event := new(BalancerV2GyroEPoolInvariantAterInitializeJoin)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "InvariantAterInitializeJoin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolInvariantOldAndNewIterator is returned from FilterInvariantOldAndNew and is used to iterate over the raw logs and unpacked data for InvariantOldAndNew events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolInvariantOldAndNewIterator struct {
	Event *BalancerV2GyroEPoolInvariantOldAndNew // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolInvariantOldAndNewIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolInvariantOldAndNew)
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
		it.Event = new(BalancerV2GyroEPoolInvariantOldAndNew)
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
func (it *BalancerV2GyroEPoolInvariantOldAndNewIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolInvariantOldAndNewIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolInvariantOldAndNew represents a InvariantOldAndNew event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolInvariantOldAndNew struct {
	OldInvariant *big.Int
	NewInvariant *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterInvariantOldAndNew is a free log retrieval operation binding the contract event 0xe1d39caf039c7dc6f364b1e29d1e67c4e330003a43f4991d50cf3e8840d95eac.
//
// Solidity: event InvariantOldAndNew(uint256 oldInvariant, uint256 newInvariant)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterInvariantOldAndNew(opts *bind.FilterOpts) (*BalancerV2GyroEPoolInvariantOldAndNewIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "InvariantOldAndNew")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolInvariantOldAndNewIterator{contract: _BalancerV2GyroEPool.contract, event: "InvariantOldAndNew", logs: logs, sub: sub}, nil
}

// WatchInvariantOldAndNew is a free log subscription operation binding the contract event 0xe1d39caf039c7dc6f364b1e29d1e67c4e330003a43f4991d50cf3e8840d95eac.
//
// Solidity: event InvariantOldAndNew(uint256 oldInvariant, uint256 newInvariant)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchInvariantOldAndNew(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolInvariantOldAndNew) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "InvariantOldAndNew")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolInvariantOldAndNew)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "InvariantOldAndNew", log); err != nil {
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

// ParseInvariantOldAndNew is a log parse operation binding the contract event 0xe1d39caf039c7dc6f364b1e29d1e67c4e330003a43f4991d50cf3e8840d95eac.
//
// Solidity: event InvariantOldAndNew(uint256 oldInvariant, uint256 newInvariant)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseInvariantOldAndNew(log types.Log) (*BalancerV2GyroEPoolInvariantOldAndNew, error) {
	event := new(BalancerV2GyroEPoolInvariantOldAndNew)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "InvariantOldAndNew", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolPauseManagerChangedIterator is returned from FilterPauseManagerChanged and is used to iterate over the raw logs and unpacked data for PauseManagerChanged events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolPauseManagerChangedIterator struct {
	Event *BalancerV2GyroEPoolPauseManagerChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolPauseManagerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolPauseManagerChanged)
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
		it.Event = new(BalancerV2GyroEPoolPauseManagerChanged)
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
func (it *BalancerV2GyroEPoolPauseManagerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolPauseManagerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolPauseManagerChanged represents a PauseManagerChanged event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolPauseManagerChanged struct {
	OldPauseManager common.Address
	NewPauseManager common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPauseManagerChanged is a free log retrieval operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterPauseManagerChanged(opts *bind.FilterOpts) (*BalancerV2GyroEPoolPauseManagerChangedIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "PauseManagerChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolPauseManagerChangedIterator{contract: _BalancerV2GyroEPool.contract, event: "PauseManagerChanged", logs: logs, sub: sub}, nil
}

// WatchPauseManagerChanged is a free log subscription operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchPauseManagerChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolPauseManagerChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "PauseManagerChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolPauseManagerChanged)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "PauseManagerChanged", log); err != nil {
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

// ParsePauseManagerChanged is a log parse operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParsePauseManagerChanged(log types.Log) (*BalancerV2GyroEPoolPauseManagerChanged, error) {
	event := new(BalancerV2GyroEPoolPauseManagerChanged)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "PauseManagerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolPausedLocallyIterator is returned from FilterPausedLocally and is used to iterate over the raw logs and unpacked data for PausedLocally events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolPausedLocallyIterator struct {
	Event *BalancerV2GyroEPoolPausedLocally // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolPausedLocallyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolPausedLocally)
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
		it.Event = new(BalancerV2GyroEPoolPausedLocally)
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
func (it *BalancerV2GyroEPoolPausedLocallyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolPausedLocallyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolPausedLocally represents a PausedLocally event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolPausedLocally struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPausedLocally is a free log retrieval operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterPausedLocally(opts *bind.FilterOpts) (*BalancerV2GyroEPoolPausedLocallyIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "PausedLocally")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolPausedLocallyIterator{contract: _BalancerV2GyroEPool.contract, event: "PausedLocally", logs: logs, sub: sub}, nil
}

// WatchPausedLocally is a free log subscription operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchPausedLocally(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolPausedLocally) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "PausedLocally")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolPausedLocally)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "PausedLocally", log); err != nil {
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

// ParsePausedLocally is a log parse operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParsePausedLocally(log types.Log) (*BalancerV2GyroEPoolPausedLocally, error) {
	event := new(BalancerV2GyroEPoolPausedLocally)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "PausedLocally", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolPausedStateChangedIterator is returned from FilterPausedStateChanged and is used to iterate over the raw logs and unpacked data for PausedStateChanged events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolPausedStateChangedIterator struct {
	Event *BalancerV2GyroEPoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolPausedStateChanged)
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
		it.Event = new(BalancerV2GyroEPoolPausedStateChanged)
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
func (it *BalancerV2GyroEPoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolPausedStateChanged represents a PausedStateChanged event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedStateChanged is a free log retrieval operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterPausedStateChanged(opts *bind.FilterOpts) (*BalancerV2GyroEPoolPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolPausedStateChangedIterator{contract: _BalancerV2GyroEPool.contract, event: "PausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPausedStateChanged is a free log subscription operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolPausedStateChanged)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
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

// ParsePausedStateChanged is a log parse operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParsePausedStateChanged(log types.Log) (*BalancerV2GyroEPoolPausedStateChanged, error) {
	event := new(BalancerV2GyroEPoolPausedStateChanged)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolSwapFeePercentageChangedIterator struct {
	Event *BalancerV2GyroEPoolSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolSwapFeePercentageChanged)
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
		it.Event = new(BalancerV2GyroEPoolSwapFeePercentageChanged)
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
func (it *BalancerV2GyroEPoolSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolSwapFeePercentageChanged struct {
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts) (*BalancerV2GyroEPoolSwapFeePercentageChangedIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolSwapFeePercentageChangedIterator{contract: _BalancerV2GyroEPool.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolSwapFeePercentageChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolSwapFeePercentageChanged)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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

// ParseSwapFeePercentageChanged is a log parse operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV2GyroEPoolSwapFeePercentageChanged, error) {
	event := new(BalancerV2GyroEPoolSwapFeePercentageChanged)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolSwapParamsIterator is returned from FilterSwapParams and is used to iterate over the raw logs and unpacked data for SwapParams events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolSwapParamsIterator struct {
	Event *BalancerV2GyroEPoolSwapParams // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolSwapParamsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolSwapParams)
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
		it.Event = new(BalancerV2GyroEPoolSwapParams)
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
func (it *BalancerV2GyroEPoolSwapParamsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolSwapParamsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolSwapParams represents a SwapParams event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolSwapParams struct {
	Balances  []*big.Int
	Invariant GyroECLPMathVector2
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapParams is a free log retrieval operation binding the contract event 0x4e1d56f7310a8c32b2267f756b19ba65019b4890068ce114a25009abe54de5ba.
//
// Solidity: event SwapParams(uint256[] balances, (int256,int256) invariant, uint256 amount)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterSwapParams(opts *bind.FilterOpts) (*BalancerV2GyroEPoolSwapParamsIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "SwapParams")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolSwapParamsIterator{contract: _BalancerV2GyroEPool.contract, event: "SwapParams", logs: logs, sub: sub}, nil
}

// WatchSwapParams is a free log subscription operation binding the contract event 0x4e1d56f7310a8c32b2267f756b19ba65019b4890068ce114a25009abe54de5ba.
//
// Solidity: event SwapParams(uint256[] balances, (int256,int256) invariant, uint256 amount)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchSwapParams(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolSwapParams) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "SwapParams")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolSwapParams)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "SwapParams", log); err != nil {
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

// ParseSwapParams is a log parse operation binding the contract event 0x4e1d56f7310a8c32b2267f756b19ba65019b4890068ce114a25009abe54de5ba.
//
// Solidity: event SwapParams(uint256[] balances, (int256,int256) invariant, uint256 amount)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseSwapParams(log types.Log) (*BalancerV2GyroEPoolSwapParams, error) {
	event := new(BalancerV2GyroEPoolSwapParams)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "SwapParams", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolTransferIterator struct {
	Event *BalancerV2GyroEPoolTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolTransfer)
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
		it.Event = new(BalancerV2GyroEPoolTransfer)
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
func (it *BalancerV2GyroEPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolTransfer represents a Transfer event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*BalancerV2GyroEPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolTransferIterator{contract: _BalancerV2GyroEPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolTransfer)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseTransfer(log types.Log) (*BalancerV2GyroEPoolTransfer, error) {
	event := new(BalancerV2GyroEPoolTransfer)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2GyroEPoolUnpausedLocallyIterator is returned from FilterUnpausedLocally and is used to iterate over the raw logs and unpacked data for UnpausedLocally events raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolUnpausedLocallyIterator struct {
	Event *BalancerV2GyroEPoolUnpausedLocally // Event containing the contract specifics and raw log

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
func (it *BalancerV2GyroEPoolUnpausedLocallyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2GyroEPoolUnpausedLocally)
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
		it.Event = new(BalancerV2GyroEPoolUnpausedLocally)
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
func (it *BalancerV2GyroEPoolUnpausedLocallyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2GyroEPoolUnpausedLocallyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2GyroEPoolUnpausedLocally represents a UnpausedLocally event raised by the BalancerV2GyroEPool contract.
type BalancerV2GyroEPoolUnpausedLocally struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterUnpausedLocally is a free log retrieval operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) FilterUnpausedLocally(opts *bind.FilterOpts) (*BalancerV2GyroEPoolUnpausedLocallyIterator, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.FilterLogs(opts, "UnpausedLocally")
	if err != nil {
		return nil, err
	}
	return &BalancerV2GyroEPoolUnpausedLocallyIterator{contract: _BalancerV2GyroEPool.contract, event: "UnpausedLocally", logs: logs, sub: sub}, nil
}

// WatchUnpausedLocally is a free log subscription operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) WatchUnpausedLocally(opts *bind.WatchOpts, sink chan<- *BalancerV2GyroEPoolUnpausedLocally) (event.Subscription, error) {

	logs, sub, err := _BalancerV2GyroEPool.contract.WatchLogs(opts, "UnpausedLocally")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2GyroEPoolUnpausedLocally)
				if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "UnpausedLocally", log); err != nil {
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

// ParseUnpausedLocally is a log parse operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2GyroEPool *BalancerV2GyroEPoolFilterer) ParseUnpausedLocally(log types.Log) (*BalancerV2GyroEPoolUnpausedLocally, error) {
	event := new(BalancerV2GyroEPoolUnpausedLocally)
	if err := _BalancerV2GyroEPool.contract.UnpackLog(event, "UnpausedLocally", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
