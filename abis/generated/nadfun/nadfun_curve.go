// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package nadfun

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

// IBondingCurveAntiSnipingConfig is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveAntiSnipingConfig struct {
	MaxPenaltyBlocks *big.Int
	PenaltyBlocks    []*big.Int
	PenaltyRates     []*big.Int
}

// IBondingCurveConfig is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveConfig struct {
	VirtualMonReserve   *big.Int
	VirtualTokenReserve *big.Int
	TargetTokenAmount   *big.Int
}

// IBondingCurveFeeConfig is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveFeeConfig struct {
	DeployFeeAmount   *big.Int
	GraduateFeeAmount *big.Int
	ProtocolFee       *big.Int
}

// IBondingCurveSetConfigParams is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveSetConfigParams struct {
	Config            IBondingCurveConfig
	FeeConfig         IBondingCurveFeeConfig
	AntiSnipingConfig IBondingCurveAntiSnipingConfig
}

// IBondingCurveTokenCreationParams is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveTokenCreationParams struct {
	Creator  common.Address
	Name     string
	Symbol   string
	TokenURI string
	Salt     [32]byte
	ActionId uint8
}

// NadFunCurveMetaData contains all meta data concerning the NadFunCurve contract.
var NadFunCurveMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"buy\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"amountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"calculateFeeAmount\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"config\",\"inputs\":[],\"outputs\":[{\"name\":\"virtualMonReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"virtualTokenReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"targetTokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"create\",\"inputs\":[{\"name\":\"params\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.TokenCreationParams\",\"components\":[{\"name\":\"creator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"symbol\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"tokenURI\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"salt\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"actionId\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]}],\"outputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"pool\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"createdAt\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"curves\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"realMonReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"realTokenReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"virtualMonReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"virtualTokenReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"k\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"targetTokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initVirtualMonReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initVirtualTokenReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"feeConfig\",\"inputs\":[],\"outputs\":[{\"name\":\"deployFeeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"graduateFeeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"protocolFee\",\"type\":\"uint24\",\"internalType\":\"uint24\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"foundationTreasury\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"graduate\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isGraduated\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isLocked\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"sell\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"amountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setConfig\",\"inputs\":[{\"name\":\"params\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.SetConfigParams\",\"components\":[{\"name\":\"config\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.Config\",\"components\":[{\"name\":\"virtualMonReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"virtualTokenReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"targetTokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"feeConfig\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.FeeConfig\",\"components\":[{\"name\":\"deployFeeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"graduateFeeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"protocolFee\",\"type\":\"uint24\",\"internalType\":\"uint24\"}]},{\"name\":\"antiSnipingConfig\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.AntiSnipingConfig\",\"components\":[{\"name\":\"maxPenaltyBlocks\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"penaltyBlocks\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"penaltyRates\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}]}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"wMon\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"wMonReserve\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"CurveBuy\",\"inputs\":[{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amountIn\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amountOut\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CurveCreate\",\"inputs\":[{\"name\":\"creator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pool\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"name\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"symbol\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"tokenURI\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"virtualMon\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"virtualToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"targetTokenAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CurveGraduate\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pool\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CurveSell\",\"inputs\":[{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amountIn\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amountOut\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CurveSync\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"realMonReserve\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"realTokenReserve\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"virtualMonReserve\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"virtualTokenReserve\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CurveTokenLocked\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetConfig\",\"inputs\":[{\"name\":\"params\",\"type\":\"tuple\",\"indexed\":false,\"internalType\":\"structIBondingCurve.SetConfigParams\",\"components\":[{\"name\":\"config\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.Config\",\"components\":[{\"name\":\"virtualMonReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"virtualTokenReserve\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"targetTokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"feeConfig\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.FeeConfig\",\"components\":[{\"name\":\"deployFeeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"graduateFeeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"protocolFee\",\"type\":\"uint24\",\"internalType\":\"uint24\"}]},{\"name\":\"antiSnipingConfig\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurve.AntiSnipingConfig\",\"components\":[{\"name\":\"maxPenaltyBlocks\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"penaltyBlocks\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"penaltyRates\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}]}]}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AlreadyGraduated\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AlreadySet\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"BondingCurveLocked\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"BondingCurveNotLocked\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientFee\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientWMon\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAmountIn\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAntiSnipingConfig\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidFeeConfig\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidKValue\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidName\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPenaltyRate\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSymbol\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidToken\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OverFlow\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"TargetAmountOverflow\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]}]",
}

// NadFunCurveABI is the input ABI used to generate the binding from.
// Deprecated: Use NadFunCurveMetaData.ABI instead.
var NadFunCurveABI = NadFunCurveMetaData.ABI

// NadFunCurve is an auto generated Go binding around an Ethereum contract.
type NadFunCurve struct {
	NadFunCurveCaller     // Read-only binding to the contract
	NadFunCurveTransactor // Write-only binding to the contract
	NadFunCurveFilterer   // Log filterer for contract events
}

// NadFunCurveCaller is an auto generated read-only Go binding around an Ethereum contract.
type NadFunCurveCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunCurveTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NadFunCurveTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunCurveFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NadFunCurveFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunCurveSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NadFunCurveSession struct {
	Contract     *NadFunCurve      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NadFunCurveCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NadFunCurveCallerSession struct {
	Contract *NadFunCurveCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// NadFunCurveTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NadFunCurveTransactorSession struct {
	Contract     *NadFunCurveTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// NadFunCurveRaw is an auto generated low-level Go binding around an Ethereum contract.
type NadFunCurveRaw struct {
	Contract *NadFunCurve // Generic contract binding to access the raw methods on
}

// NadFunCurveCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NadFunCurveCallerRaw struct {
	Contract *NadFunCurveCaller // Generic read-only contract binding to access the raw methods on
}

// NadFunCurveTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NadFunCurveTransactorRaw struct {
	Contract *NadFunCurveTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNadFunCurve creates a new instance of NadFunCurve, bound to a specific deployed contract.
func NewNadFunCurve(address common.Address, backend bind.ContractBackend) (*NadFunCurve, error) {
	contract, err := bindNadFunCurve(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NadFunCurve{NadFunCurveCaller: NadFunCurveCaller{contract: contract}, NadFunCurveTransactor: NadFunCurveTransactor{contract: contract}, NadFunCurveFilterer: NadFunCurveFilterer{contract: contract}}, nil
}

// NewNadFunCurveCaller creates a new read-only instance of NadFunCurve, bound to a specific deployed contract.
func NewNadFunCurveCaller(address common.Address, caller bind.ContractCaller) (*NadFunCurveCaller, error) {
	contract, err := bindNadFunCurve(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCaller{contract: contract}, nil
}

// NewNadFunCurveTransactor creates a new write-only instance of NadFunCurve, bound to a specific deployed contract.
func NewNadFunCurveTransactor(address common.Address, transactor bind.ContractTransactor) (*NadFunCurveTransactor, error) {
	contract, err := bindNadFunCurve(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveTransactor{contract: contract}, nil
}

// NewNadFunCurveFilterer creates a new log filterer instance of NadFunCurve, bound to a specific deployed contract.
func NewNadFunCurveFilterer(address common.Address, filterer bind.ContractFilterer) (*NadFunCurveFilterer, error) {
	contract, err := bindNadFunCurve(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveFilterer{contract: contract}, nil
}

// bindNadFunCurve binds a generic wrapper to an already deployed contract.
func bindNadFunCurve(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NadFunCurveMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NadFunCurve *NadFunCurveRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NadFunCurve.Contract.NadFunCurveCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NadFunCurve *NadFunCurveRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NadFunCurve.Contract.NadFunCurveTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NadFunCurve *NadFunCurveRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NadFunCurve.Contract.NadFunCurveTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NadFunCurve *NadFunCurveCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NadFunCurve.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NadFunCurve *NadFunCurveTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NadFunCurve.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NadFunCurve *NadFunCurveTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NadFunCurve.Contract.contract.Transact(opts, method, params...)
}

// CalculateFeeAmount is a free data retrieval call binding the contract method 0x178f7b40.
//
// Solidity: function calculateFeeAmount(uint256 amount) view returns(uint256 feeAmount)
func (_NadFunCurve *NadFunCurveCaller) CalculateFeeAmount(opts *bind.CallOpts, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "calculateFeeAmount", amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateFeeAmount is a free data retrieval call binding the contract method 0x178f7b40.
//
// Solidity: function calculateFeeAmount(uint256 amount) view returns(uint256 feeAmount)
func (_NadFunCurve *NadFunCurveSession) CalculateFeeAmount(amount *big.Int) (*big.Int, error) {
	return _NadFunCurve.Contract.CalculateFeeAmount(&_NadFunCurve.CallOpts, amount)
}

// CalculateFeeAmount is a free data retrieval call binding the contract method 0x178f7b40.
//
// Solidity: function calculateFeeAmount(uint256 amount) view returns(uint256 feeAmount)
func (_NadFunCurve *NadFunCurveCallerSession) CalculateFeeAmount(amount *big.Int) (*big.Int, error) {
	return _NadFunCurve.Contract.CalculateFeeAmount(&_NadFunCurve.CallOpts, amount)
}

// Config is a free data retrieval call binding the contract method 0x79502c55.
//
// Solidity: function config() view returns(uint256 virtualMonReserve, uint256 virtualTokenReserve, uint256 targetTokenAmount)
func (_NadFunCurve *NadFunCurveCaller) Config(opts *bind.CallOpts) (struct {
	VirtualMonReserve   *big.Int
	VirtualTokenReserve *big.Int
	TargetTokenAmount   *big.Int
}, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "config")

	outstruct := new(struct {
		VirtualMonReserve   *big.Int
		VirtualTokenReserve *big.Int
		TargetTokenAmount   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.VirtualMonReserve = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.VirtualTokenReserve = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TargetTokenAmount = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Config is a free data retrieval call binding the contract method 0x79502c55.
//
// Solidity: function config() view returns(uint256 virtualMonReserve, uint256 virtualTokenReserve, uint256 targetTokenAmount)
func (_NadFunCurve *NadFunCurveSession) Config() (struct {
	VirtualMonReserve   *big.Int
	VirtualTokenReserve *big.Int
	TargetTokenAmount   *big.Int
}, error) {
	return _NadFunCurve.Contract.Config(&_NadFunCurve.CallOpts)
}

// Config is a free data retrieval call binding the contract method 0x79502c55.
//
// Solidity: function config() view returns(uint256 virtualMonReserve, uint256 virtualTokenReserve, uint256 targetTokenAmount)
func (_NadFunCurve *NadFunCurveCallerSession) Config() (struct {
	VirtualMonReserve   *big.Int
	VirtualTokenReserve *big.Int
	TargetTokenAmount   *big.Int
}, error) {
	return _NadFunCurve.Contract.Config(&_NadFunCurve.CallOpts)
}

// CreatedAt is a free data retrieval call binding the contract method 0x9095fc0f.
//
// Solidity: function createdAt(address token) view returns(uint256)
func (_NadFunCurve *NadFunCurveCaller) CreatedAt(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "createdAt", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CreatedAt is a free data retrieval call binding the contract method 0x9095fc0f.
//
// Solidity: function createdAt(address token) view returns(uint256)
func (_NadFunCurve *NadFunCurveSession) CreatedAt(token common.Address) (*big.Int, error) {
	return _NadFunCurve.Contract.CreatedAt(&_NadFunCurve.CallOpts, token)
}

// CreatedAt is a free data retrieval call binding the contract method 0x9095fc0f.
//
// Solidity: function createdAt(address token) view returns(uint256)
func (_NadFunCurve *NadFunCurveCallerSession) CreatedAt(token common.Address) (*big.Int, error) {
	return _NadFunCurve.Contract.CreatedAt(&_NadFunCurve.CallOpts, token)
}

// Curves is a free data retrieval call binding the contract method 0x2cc3dc6e.
//
// Solidity: function curves(address token) view returns(uint256 realMonReserve, uint256 realTokenReserve, uint256 virtualMonReserve, uint256 virtualTokenReserve, uint256 k, uint256 targetTokenAmount, uint256 initVirtualMonReserve, uint256 initVirtualTokenReserve)
func (_NadFunCurve *NadFunCurveCaller) Curves(opts *bind.CallOpts, token common.Address) (struct {
	RealMonReserve          *big.Int
	RealTokenReserve        *big.Int
	VirtualMonReserve       *big.Int
	VirtualTokenReserve     *big.Int
	K                       *big.Int
	TargetTokenAmount       *big.Int
	InitVirtualMonReserve   *big.Int
	InitVirtualTokenReserve *big.Int
}, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "curves", token)

	outstruct := new(struct {
		RealMonReserve          *big.Int
		RealTokenReserve        *big.Int
		VirtualMonReserve       *big.Int
		VirtualTokenReserve     *big.Int
		K                       *big.Int
		TargetTokenAmount       *big.Int
		InitVirtualMonReserve   *big.Int
		InitVirtualTokenReserve *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.RealMonReserve = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.RealTokenReserve = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.VirtualMonReserve = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.VirtualTokenReserve = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.K = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.TargetTokenAmount = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.InitVirtualMonReserve = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.InitVirtualTokenReserve = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Curves is a free data retrieval call binding the contract method 0x2cc3dc6e.
//
// Solidity: function curves(address token) view returns(uint256 realMonReserve, uint256 realTokenReserve, uint256 virtualMonReserve, uint256 virtualTokenReserve, uint256 k, uint256 targetTokenAmount, uint256 initVirtualMonReserve, uint256 initVirtualTokenReserve)
func (_NadFunCurve *NadFunCurveSession) Curves(token common.Address) (struct {
	RealMonReserve          *big.Int
	RealTokenReserve        *big.Int
	VirtualMonReserve       *big.Int
	VirtualTokenReserve     *big.Int
	K                       *big.Int
	TargetTokenAmount       *big.Int
	InitVirtualMonReserve   *big.Int
	InitVirtualTokenReserve *big.Int
}, error) {
	return _NadFunCurve.Contract.Curves(&_NadFunCurve.CallOpts, token)
}

// Curves is a free data retrieval call binding the contract method 0x2cc3dc6e.
//
// Solidity: function curves(address token) view returns(uint256 realMonReserve, uint256 realTokenReserve, uint256 virtualMonReserve, uint256 virtualTokenReserve, uint256 k, uint256 targetTokenAmount, uint256 initVirtualMonReserve, uint256 initVirtualTokenReserve)
func (_NadFunCurve *NadFunCurveCallerSession) Curves(token common.Address) (struct {
	RealMonReserve          *big.Int
	RealTokenReserve        *big.Int
	VirtualMonReserve       *big.Int
	VirtualTokenReserve     *big.Int
	K                       *big.Int
	TargetTokenAmount       *big.Int
	InitVirtualMonReserve   *big.Int
	InitVirtualTokenReserve *big.Int
}, error) {
	return _NadFunCurve.Contract.Curves(&_NadFunCurve.CallOpts, token)
}

// FeeConfig is a free data retrieval call binding the contract method 0x1e5eb1d0.
//
// Solidity: function feeConfig() view returns(uint256 deployFeeAmount, uint256 graduateFeeAmount, uint24 protocolFee)
func (_NadFunCurve *NadFunCurveCaller) FeeConfig(opts *bind.CallOpts) (struct {
	DeployFeeAmount   *big.Int
	GraduateFeeAmount *big.Int
	ProtocolFee       *big.Int
}, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "feeConfig")

	outstruct := new(struct {
		DeployFeeAmount   *big.Int
		GraduateFeeAmount *big.Int
		ProtocolFee       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.DeployFeeAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.GraduateFeeAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ProtocolFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// FeeConfig is a free data retrieval call binding the contract method 0x1e5eb1d0.
//
// Solidity: function feeConfig() view returns(uint256 deployFeeAmount, uint256 graduateFeeAmount, uint24 protocolFee)
func (_NadFunCurve *NadFunCurveSession) FeeConfig() (struct {
	DeployFeeAmount   *big.Int
	GraduateFeeAmount *big.Int
	ProtocolFee       *big.Int
}, error) {
	return _NadFunCurve.Contract.FeeConfig(&_NadFunCurve.CallOpts)
}

// FeeConfig is a free data retrieval call binding the contract method 0x1e5eb1d0.
//
// Solidity: function feeConfig() view returns(uint256 deployFeeAmount, uint256 graduateFeeAmount, uint24 protocolFee)
func (_NadFunCurve *NadFunCurveCallerSession) FeeConfig() (struct {
	DeployFeeAmount   *big.Int
	GraduateFeeAmount *big.Int
	ProtocolFee       *big.Int
}, error) {
	return _NadFunCurve.Contract.FeeConfig(&_NadFunCurve.CallOpts)
}

// FoundationTreasury is a free data retrieval call binding the contract method 0xce7ee5ac.
//
// Solidity: function foundationTreasury() view returns(address)
func (_NadFunCurve *NadFunCurveCaller) FoundationTreasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "foundationTreasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FoundationTreasury is a free data retrieval call binding the contract method 0xce7ee5ac.
//
// Solidity: function foundationTreasury() view returns(address)
func (_NadFunCurve *NadFunCurveSession) FoundationTreasury() (common.Address, error) {
	return _NadFunCurve.Contract.FoundationTreasury(&_NadFunCurve.CallOpts)
}

// FoundationTreasury is a free data retrieval call binding the contract method 0xce7ee5ac.
//
// Solidity: function foundationTreasury() view returns(address)
func (_NadFunCurve *NadFunCurveCallerSession) FoundationTreasury() (common.Address, error) {
	return _NadFunCurve.Contract.FoundationTreasury(&_NadFunCurve.CallOpts)
}

// IsGraduated is a free data retrieval call binding the contract method 0x68a4c8b7.
//
// Solidity: function isGraduated(address token) view returns(bool)
func (_NadFunCurve *NadFunCurveCaller) IsGraduated(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "isGraduated", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsGraduated is a free data retrieval call binding the contract method 0x68a4c8b7.
//
// Solidity: function isGraduated(address token) view returns(bool)
func (_NadFunCurve *NadFunCurveSession) IsGraduated(token common.Address) (bool, error) {
	return _NadFunCurve.Contract.IsGraduated(&_NadFunCurve.CallOpts, token)
}

// IsGraduated is a free data retrieval call binding the contract method 0x68a4c8b7.
//
// Solidity: function isGraduated(address token) view returns(bool)
func (_NadFunCurve *NadFunCurveCallerSession) IsGraduated(token common.Address) (bool, error) {
	return _NadFunCurve.Contract.IsGraduated(&_NadFunCurve.CallOpts, token)
}

// IsLocked is a free data retrieval call binding the contract method 0x4a4fbeec.
//
// Solidity: function isLocked(address token) view returns(bool)
func (_NadFunCurve *NadFunCurveCaller) IsLocked(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "isLocked", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsLocked is a free data retrieval call binding the contract method 0x4a4fbeec.
//
// Solidity: function isLocked(address token) view returns(bool)
func (_NadFunCurve *NadFunCurveSession) IsLocked(token common.Address) (bool, error) {
	return _NadFunCurve.Contract.IsLocked(&_NadFunCurve.CallOpts, token)
}

// IsLocked is a free data retrieval call binding the contract method 0x4a4fbeec.
//
// Solidity: function isLocked(address token) view returns(bool)
func (_NadFunCurve *NadFunCurveCallerSession) IsLocked(token common.Address) (bool, error) {
	return _NadFunCurve.Contract.IsLocked(&_NadFunCurve.CallOpts, token)
}

// WMon is a free data retrieval call binding the contract method 0xfa3e77d6.
//
// Solidity: function wMon() view returns(address)
func (_NadFunCurve *NadFunCurveCaller) WMon(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "wMon")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WMon is a free data retrieval call binding the contract method 0xfa3e77d6.
//
// Solidity: function wMon() view returns(address)
func (_NadFunCurve *NadFunCurveSession) WMon() (common.Address, error) {
	return _NadFunCurve.Contract.WMon(&_NadFunCurve.CallOpts)
}

// WMon is a free data retrieval call binding the contract method 0xfa3e77d6.
//
// Solidity: function wMon() view returns(address)
func (_NadFunCurve *NadFunCurveCallerSession) WMon() (common.Address, error) {
	return _NadFunCurve.Contract.WMon(&_NadFunCurve.CallOpts)
}

// WMonReserve is a free data retrieval call binding the contract method 0xc104d4aa.
//
// Solidity: function wMonReserve() view returns(uint256)
func (_NadFunCurve *NadFunCurveCaller) WMonReserve(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _NadFunCurve.contract.Call(opts, &out, "wMonReserve")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WMonReserve is a free data retrieval call binding the contract method 0xc104d4aa.
//
// Solidity: function wMonReserve() view returns(uint256)
func (_NadFunCurve *NadFunCurveSession) WMonReserve() (*big.Int, error) {
	return _NadFunCurve.Contract.WMonReserve(&_NadFunCurve.CallOpts)
}

// WMonReserve is a free data retrieval call binding the contract method 0xc104d4aa.
//
// Solidity: function wMonReserve() view returns(uint256)
func (_NadFunCurve *NadFunCurveCallerSession) WMonReserve() (*big.Int, error) {
	return _NadFunCurve.Contract.WMonReserve(&_NadFunCurve.CallOpts)
}

// Buy is a paid mutator transaction binding the contract method 0xad7fadc5.
//
// Solidity: function buy(address to, address token) returns(uint256 amountOut)
func (_NadFunCurve *NadFunCurveTransactor) Buy(opts *bind.TransactOpts, to common.Address, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.contract.Transact(opts, "buy", to, token)
}

// Buy is a paid mutator transaction binding the contract method 0xad7fadc5.
//
// Solidity: function buy(address to, address token) returns(uint256 amountOut)
func (_NadFunCurve *NadFunCurveSession) Buy(to common.Address, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Buy(&_NadFunCurve.TransactOpts, to, token)
}

// Buy is a paid mutator transaction binding the contract method 0xad7fadc5.
//
// Solidity: function buy(address to, address token) returns(uint256 amountOut)
func (_NadFunCurve *NadFunCurveTransactorSession) Buy(to common.Address, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Buy(&_NadFunCurve.TransactOpts, to, token)
}

// Create is a paid mutator transaction binding the contract method 0xa21aaae9.
//
// Solidity: function create((address,string,string,string,bytes32,uint8) params) returns(address token, address pool)
func (_NadFunCurve *NadFunCurveTransactor) Create(opts *bind.TransactOpts, params IBondingCurveTokenCreationParams) (*types.Transaction, error) {
	return _NadFunCurve.contract.Transact(opts, "create", params)
}

// Create is a paid mutator transaction binding the contract method 0xa21aaae9.
//
// Solidity: function create((address,string,string,string,bytes32,uint8) params) returns(address token, address pool)
func (_NadFunCurve *NadFunCurveSession) Create(params IBondingCurveTokenCreationParams) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Create(&_NadFunCurve.TransactOpts, params)
}

// Create is a paid mutator transaction binding the contract method 0xa21aaae9.
//
// Solidity: function create((address,string,string,string,bytes32,uint8) params) returns(address token, address pool)
func (_NadFunCurve *NadFunCurveTransactorSession) Create(params IBondingCurveTokenCreationParams) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Create(&_NadFunCurve.TransactOpts, params)
}

// Graduate is a paid mutator transaction binding the contract method 0xff6d8d05.
//
// Solidity: function graduate(address token) returns()
func (_NadFunCurve *NadFunCurveTransactor) Graduate(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.contract.Transact(opts, "graduate", token)
}

// Graduate is a paid mutator transaction binding the contract method 0xff6d8d05.
//
// Solidity: function graduate(address token) returns()
func (_NadFunCurve *NadFunCurveSession) Graduate(token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Graduate(&_NadFunCurve.TransactOpts, token)
}

// Graduate is a paid mutator transaction binding the contract method 0xff6d8d05.
//
// Solidity: function graduate(address token) returns()
func (_NadFunCurve *NadFunCurveTransactorSession) Graduate(token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Graduate(&_NadFunCurve.TransactOpts, token)
}

// Sell is a paid mutator transaction binding the contract method 0xca150fde.
//
// Solidity: function sell(address to, address token) returns(uint256 amountOut)
func (_NadFunCurve *NadFunCurveTransactor) Sell(opts *bind.TransactOpts, to common.Address, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.contract.Transact(opts, "sell", to, token)
}

// Sell is a paid mutator transaction binding the contract method 0xca150fde.
//
// Solidity: function sell(address to, address token) returns(uint256 amountOut)
func (_NadFunCurve *NadFunCurveSession) Sell(to common.Address, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Sell(&_NadFunCurve.TransactOpts, to, token)
}

// Sell is a paid mutator transaction binding the contract method 0xca150fde.
//
// Solidity: function sell(address to, address token) returns(uint256 amountOut)
func (_NadFunCurve *NadFunCurveTransactorSession) Sell(to common.Address, token common.Address) (*types.Transaction, error) {
	return _NadFunCurve.Contract.Sell(&_NadFunCurve.TransactOpts, to, token)
}

// SetConfig is a paid mutator transaction binding the contract method 0xfeda82f7.
//
// Solidity: function setConfig(((uint256,uint256,uint256),(uint256,uint256,uint24),(uint256,uint256[],uint256[])) params) returns()
func (_NadFunCurve *NadFunCurveTransactor) SetConfig(opts *bind.TransactOpts, params IBondingCurveSetConfigParams) (*types.Transaction, error) {
	return _NadFunCurve.contract.Transact(opts, "setConfig", params)
}

// SetConfig is a paid mutator transaction binding the contract method 0xfeda82f7.
//
// Solidity: function setConfig(((uint256,uint256,uint256),(uint256,uint256,uint24),(uint256,uint256[],uint256[])) params) returns()
func (_NadFunCurve *NadFunCurveSession) SetConfig(params IBondingCurveSetConfigParams) (*types.Transaction, error) {
	return _NadFunCurve.Contract.SetConfig(&_NadFunCurve.TransactOpts, params)
}

// SetConfig is a paid mutator transaction binding the contract method 0xfeda82f7.
//
// Solidity: function setConfig(((uint256,uint256,uint256),(uint256,uint256,uint24),(uint256,uint256[],uint256[])) params) returns()
func (_NadFunCurve *NadFunCurveTransactorSession) SetConfig(params IBondingCurveSetConfigParams) (*types.Transaction, error) {
	return _NadFunCurve.Contract.SetConfig(&_NadFunCurve.TransactOpts, params)
}

// NadFunCurveCurveBuyIterator is returned from FilterCurveBuy and is used to iterate over the raw logs and unpacked data for CurveBuy events raised by the NadFunCurve contract.
type NadFunCurveCurveBuyIterator struct {
	Event *NadFunCurveCurveBuy // Event containing the contract specifics and raw log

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
func (it *NadFunCurveCurveBuyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveCurveBuy)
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
		it.Event = new(NadFunCurveCurveBuy)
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
func (it *NadFunCurveCurveBuyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveCurveBuyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveCurveBuy represents a CurveBuy event raised by the NadFunCurve contract.
type NadFunCurveCurveBuy struct {
	Sender    common.Address
	Token     common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCurveBuy is a free log retrieval operation binding the contract event 0x00a7ba871905cb955432583640b5c9fc6bdd27d36884ab2b5420839224638862.
//
// Solidity: event CurveBuy(address indexed sender, address indexed token, uint256 amountIn, uint256 amountOut)
func (_NadFunCurve *NadFunCurveFilterer) FilterCurveBuy(opts *bind.FilterOpts, sender []common.Address, token []common.Address) (*NadFunCurveCurveBuyIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "CurveBuy", senderRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCurveBuyIterator{contract: _NadFunCurve.contract, event: "CurveBuy", logs: logs, sub: sub}, nil
}

// WatchCurveBuy is a free log subscription operation binding the contract event 0x00a7ba871905cb955432583640b5c9fc6bdd27d36884ab2b5420839224638862.
//
// Solidity: event CurveBuy(address indexed sender, address indexed token, uint256 amountIn, uint256 amountOut)
func (_NadFunCurve *NadFunCurveFilterer) WatchCurveBuy(opts *bind.WatchOpts, sink chan<- *NadFunCurveCurveBuy, sender []common.Address, token []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "CurveBuy", senderRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveCurveBuy)
				if err := _NadFunCurve.contract.UnpackLog(event, "CurveBuy", log); err != nil {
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

// ParseCurveBuy is a log parse operation binding the contract event 0x00a7ba871905cb955432583640b5c9fc6bdd27d36884ab2b5420839224638862.
//
// Solidity: event CurveBuy(address indexed sender, address indexed token, uint256 amountIn, uint256 amountOut)
func (_NadFunCurve *NadFunCurveFilterer) ParseCurveBuy(log types.Log) (*NadFunCurveCurveBuy, error) {
	event := new(NadFunCurveCurveBuy)
	if err := _NadFunCurve.contract.UnpackLog(event, "CurveBuy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NadFunCurveCurveCreateIterator is returned from FilterCurveCreate and is used to iterate over the raw logs and unpacked data for CurveCreate events raised by the NadFunCurve contract.
type NadFunCurveCurveCreateIterator struct {
	Event *NadFunCurveCurveCreate // Event containing the contract specifics and raw log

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
func (it *NadFunCurveCurveCreateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveCurveCreate)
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
		it.Event = new(NadFunCurveCurveCreate)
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
func (it *NadFunCurveCurveCreateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveCurveCreateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveCurveCreate represents a CurveCreate event raised by the NadFunCurve contract.
type NadFunCurveCurveCreate struct {
	Creator           common.Address
	Token             common.Address
	Pool              common.Address
	Name              string
	Symbol            string
	TokenURI          string
	VirtualMon        *big.Int
	VirtualToken      *big.Int
	TargetTokenAmount *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterCurveCreate is a free log retrieval operation binding the contract event 0xd37e3f4f651fe74251701614dbeac478f5a0d29068e87bbe44e5026d166abca9.
//
// Solidity: event CurveCreate(address indexed creator, address indexed token, address indexed pool, string name, string symbol, string tokenURI, uint256 virtualMon, uint256 virtualToken, uint256 targetTokenAmount)
func (_NadFunCurve *NadFunCurveFilterer) FilterCurveCreate(opts *bind.FilterOpts, creator []common.Address, token []common.Address, pool []common.Address) (*NadFunCurveCurveCreateIterator, error) {

	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "CurveCreate", creatorRule, tokenRule, poolRule)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCurveCreateIterator{contract: _NadFunCurve.contract, event: "CurveCreate", logs: logs, sub: sub}, nil
}

// WatchCurveCreate is a free log subscription operation binding the contract event 0xd37e3f4f651fe74251701614dbeac478f5a0d29068e87bbe44e5026d166abca9.
//
// Solidity: event CurveCreate(address indexed creator, address indexed token, address indexed pool, string name, string symbol, string tokenURI, uint256 virtualMon, uint256 virtualToken, uint256 targetTokenAmount)
func (_NadFunCurve *NadFunCurveFilterer) WatchCurveCreate(opts *bind.WatchOpts, sink chan<- *NadFunCurveCurveCreate, creator []common.Address, token []common.Address, pool []common.Address) (event.Subscription, error) {

	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "CurveCreate", creatorRule, tokenRule, poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveCurveCreate)
				if err := _NadFunCurve.contract.UnpackLog(event, "CurveCreate", log); err != nil {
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

// ParseCurveCreate is a log parse operation binding the contract event 0xd37e3f4f651fe74251701614dbeac478f5a0d29068e87bbe44e5026d166abca9.
//
// Solidity: event CurveCreate(address indexed creator, address indexed token, address indexed pool, string name, string symbol, string tokenURI, uint256 virtualMon, uint256 virtualToken, uint256 targetTokenAmount)
func (_NadFunCurve *NadFunCurveFilterer) ParseCurveCreate(log types.Log) (*NadFunCurveCurveCreate, error) {
	event := new(NadFunCurveCurveCreate)
	if err := _NadFunCurve.contract.UnpackLog(event, "CurveCreate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NadFunCurveCurveGraduateIterator is returned from FilterCurveGraduate and is used to iterate over the raw logs and unpacked data for CurveGraduate events raised by the NadFunCurve contract.
type NadFunCurveCurveGraduateIterator struct {
	Event *NadFunCurveCurveGraduate // Event containing the contract specifics and raw log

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
func (it *NadFunCurveCurveGraduateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveCurveGraduate)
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
		it.Event = new(NadFunCurveCurveGraduate)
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
func (it *NadFunCurveCurveGraduateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveCurveGraduateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveCurveGraduate represents a CurveGraduate event raised by the NadFunCurve contract.
type NadFunCurveCurveGraduate struct {
	Token common.Address
	Pool  common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterCurveGraduate is a free log retrieval operation binding the contract event 0xa1cae252e597e19f398a442722a17a17e62d17f9d4f3656786e18aabcd428908.
//
// Solidity: event CurveGraduate(address indexed token, address indexed pool)
func (_NadFunCurve *NadFunCurveFilterer) FilterCurveGraduate(opts *bind.FilterOpts, token []common.Address, pool []common.Address) (*NadFunCurveCurveGraduateIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "CurveGraduate", tokenRule, poolRule)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCurveGraduateIterator{contract: _NadFunCurve.contract, event: "CurveGraduate", logs: logs, sub: sub}, nil
}

// WatchCurveGraduate is a free log subscription operation binding the contract event 0xa1cae252e597e19f398a442722a17a17e62d17f9d4f3656786e18aabcd428908.
//
// Solidity: event CurveGraduate(address indexed token, address indexed pool)
func (_NadFunCurve *NadFunCurveFilterer) WatchCurveGraduate(opts *bind.WatchOpts, sink chan<- *NadFunCurveCurveGraduate, token []common.Address, pool []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "CurveGraduate", tokenRule, poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveCurveGraduate)
				if err := _NadFunCurve.contract.UnpackLog(event, "CurveGraduate", log); err != nil {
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

// ParseCurveGraduate is a log parse operation binding the contract event 0xa1cae252e597e19f398a442722a17a17e62d17f9d4f3656786e18aabcd428908.
//
// Solidity: event CurveGraduate(address indexed token, address indexed pool)
func (_NadFunCurve *NadFunCurveFilterer) ParseCurveGraduate(log types.Log) (*NadFunCurveCurveGraduate, error) {
	event := new(NadFunCurveCurveGraduate)
	if err := _NadFunCurve.contract.UnpackLog(event, "CurveGraduate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NadFunCurveCurveSellIterator is returned from FilterCurveSell and is used to iterate over the raw logs and unpacked data for CurveSell events raised by the NadFunCurve contract.
type NadFunCurveCurveSellIterator struct {
	Event *NadFunCurveCurveSell // Event containing the contract specifics and raw log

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
func (it *NadFunCurveCurveSellIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveCurveSell)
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
		it.Event = new(NadFunCurveCurveSell)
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
func (it *NadFunCurveCurveSellIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveCurveSellIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveCurveSell represents a CurveSell event raised by the NadFunCurve contract.
type NadFunCurveCurveSell struct {
	Sender    common.Address
	Token     common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCurveSell is a free log retrieval operation binding the contract event 0x0eb25df0e2137de8ce042eeaf39080d25f0c8d451372c99db69a4c0a298d0fa1.
//
// Solidity: event CurveSell(address indexed sender, address indexed token, uint256 amountIn, uint256 amountOut)
func (_NadFunCurve *NadFunCurveFilterer) FilterCurveSell(opts *bind.FilterOpts, sender []common.Address, token []common.Address) (*NadFunCurveCurveSellIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "CurveSell", senderRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCurveSellIterator{contract: _NadFunCurve.contract, event: "CurveSell", logs: logs, sub: sub}, nil
}

// WatchCurveSell is a free log subscription operation binding the contract event 0x0eb25df0e2137de8ce042eeaf39080d25f0c8d451372c99db69a4c0a298d0fa1.
//
// Solidity: event CurveSell(address indexed sender, address indexed token, uint256 amountIn, uint256 amountOut)
func (_NadFunCurve *NadFunCurveFilterer) WatchCurveSell(opts *bind.WatchOpts, sink chan<- *NadFunCurveCurveSell, sender []common.Address, token []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "CurveSell", senderRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveCurveSell)
				if err := _NadFunCurve.contract.UnpackLog(event, "CurveSell", log); err != nil {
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

// ParseCurveSell is a log parse operation binding the contract event 0x0eb25df0e2137de8ce042eeaf39080d25f0c8d451372c99db69a4c0a298d0fa1.
//
// Solidity: event CurveSell(address indexed sender, address indexed token, uint256 amountIn, uint256 amountOut)
func (_NadFunCurve *NadFunCurveFilterer) ParseCurveSell(log types.Log) (*NadFunCurveCurveSell, error) {
	event := new(NadFunCurveCurveSell)
	if err := _NadFunCurve.contract.UnpackLog(event, "CurveSell", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NadFunCurveCurveSyncIterator is returned from FilterCurveSync and is used to iterate over the raw logs and unpacked data for CurveSync events raised by the NadFunCurve contract.
type NadFunCurveCurveSyncIterator struct {
	Event *NadFunCurveCurveSync // Event containing the contract specifics and raw log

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
func (it *NadFunCurveCurveSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveCurveSync)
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
		it.Event = new(NadFunCurveCurveSync)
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
func (it *NadFunCurveCurveSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveCurveSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveCurveSync represents a CurveSync event raised by the NadFunCurve contract.
type NadFunCurveCurveSync struct {
	Token               common.Address
	RealMonReserve      *big.Int
	RealTokenReserve    *big.Int
	VirtualMonReserve   *big.Int
	VirtualTokenReserve *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterCurveSync is a free log retrieval operation binding the contract event 0xfd4bb47bd45abdbdb2ecd61052c9571773f9cde876e2a7745f488c20b30ab10a.
//
// Solidity: event CurveSync(address indexed token, uint256 realMonReserve, uint256 realTokenReserve, uint256 virtualMonReserve, uint256 virtualTokenReserve)
func (_NadFunCurve *NadFunCurveFilterer) FilterCurveSync(opts *bind.FilterOpts, token []common.Address) (*NadFunCurveCurveSyncIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "CurveSync", tokenRule)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCurveSyncIterator{contract: _NadFunCurve.contract, event: "CurveSync", logs: logs, sub: sub}, nil
}

// WatchCurveSync is a free log subscription operation binding the contract event 0xfd4bb47bd45abdbdb2ecd61052c9571773f9cde876e2a7745f488c20b30ab10a.
//
// Solidity: event CurveSync(address indexed token, uint256 realMonReserve, uint256 realTokenReserve, uint256 virtualMonReserve, uint256 virtualTokenReserve)
func (_NadFunCurve *NadFunCurveFilterer) WatchCurveSync(opts *bind.WatchOpts, sink chan<- *NadFunCurveCurveSync, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "CurveSync", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveCurveSync)
				if err := _NadFunCurve.contract.UnpackLog(event, "CurveSync", log); err != nil {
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

// ParseCurveSync is a log parse operation binding the contract event 0xfd4bb47bd45abdbdb2ecd61052c9571773f9cde876e2a7745f488c20b30ab10a.
//
// Solidity: event CurveSync(address indexed token, uint256 realMonReserve, uint256 realTokenReserve, uint256 virtualMonReserve, uint256 virtualTokenReserve)
func (_NadFunCurve *NadFunCurveFilterer) ParseCurveSync(log types.Log) (*NadFunCurveCurveSync, error) {
	event := new(NadFunCurveCurveSync)
	if err := _NadFunCurve.contract.UnpackLog(event, "CurveSync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NadFunCurveCurveTokenLockedIterator is returned from FilterCurveTokenLocked and is used to iterate over the raw logs and unpacked data for CurveTokenLocked events raised by the NadFunCurve contract.
type NadFunCurveCurveTokenLockedIterator struct {
	Event *NadFunCurveCurveTokenLocked // Event containing the contract specifics and raw log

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
func (it *NadFunCurveCurveTokenLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveCurveTokenLocked)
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
		it.Event = new(NadFunCurveCurveTokenLocked)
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
func (it *NadFunCurveCurveTokenLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveCurveTokenLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveCurveTokenLocked represents a CurveTokenLocked event raised by the NadFunCurve contract.
type NadFunCurveCurveTokenLocked struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterCurveTokenLocked is a free log retrieval operation binding the contract event 0xa9aaee0c81575bef307b11099af1a555ba16588e3b35cf930ee8c08f979b1a4a.
//
// Solidity: event CurveTokenLocked(address indexed token)
func (_NadFunCurve *NadFunCurveFilterer) FilterCurveTokenLocked(opts *bind.FilterOpts, token []common.Address) (*NadFunCurveCurveTokenLockedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "CurveTokenLocked", tokenRule)
	if err != nil {
		return nil, err
	}
	return &NadFunCurveCurveTokenLockedIterator{contract: _NadFunCurve.contract, event: "CurveTokenLocked", logs: logs, sub: sub}, nil
}

// WatchCurveTokenLocked is a free log subscription operation binding the contract event 0xa9aaee0c81575bef307b11099af1a555ba16588e3b35cf930ee8c08f979b1a4a.
//
// Solidity: event CurveTokenLocked(address indexed token)
func (_NadFunCurve *NadFunCurveFilterer) WatchCurveTokenLocked(opts *bind.WatchOpts, sink chan<- *NadFunCurveCurveTokenLocked, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "CurveTokenLocked", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveCurveTokenLocked)
				if err := _NadFunCurve.contract.UnpackLog(event, "CurveTokenLocked", log); err != nil {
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

// ParseCurveTokenLocked is a log parse operation binding the contract event 0xa9aaee0c81575bef307b11099af1a555ba16588e3b35cf930ee8c08f979b1a4a.
//
// Solidity: event CurveTokenLocked(address indexed token)
func (_NadFunCurve *NadFunCurveFilterer) ParseCurveTokenLocked(log types.Log) (*NadFunCurveCurveTokenLocked, error) {
	event := new(NadFunCurveCurveTokenLocked)
	if err := _NadFunCurve.contract.UnpackLog(event, "CurveTokenLocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NadFunCurveSetConfigIterator is returned from FilterSetConfig and is used to iterate over the raw logs and unpacked data for SetConfig events raised by the NadFunCurve contract.
type NadFunCurveSetConfigIterator struct {
	Event *NadFunCurveSetConfig // Event containing the contract specifics and raw log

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
func (it *NadFunCurveSetConfigIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NadFunCurveSetConfig)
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
		it.Event = new(NadFunCurveSetConfig)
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
func (it *NadFunCurveSetConfigIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NadFunCurveSetConfigIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NadFunCurveSetConfig represents a SetConfig event raised by the NadFunCurve contract.
type NadFunCurveSetConfig struct {
	Params IBondingCurveSetConfigParams
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSetConfig is a free log retrieval operation binding the contract event 0x38c6f46f7284d1c4440097c539a4a6566bd4810f5b157f5d7d0cf59f6180798e.
//
// Solidity: event SetConfig(((uint256,uint256,uint256),(uint256,uint256,uint24),(uint256,uint256[],uint256[])) params)
func (_NadFunCurve *NadFunCurveFilterer) FilterSetConfig(opts *bind.FilterOpts) (*NadFunCurveSetConfigIterator, error) {

	logs, sub, err := _NadFunCurve.contract.FilterLogs(opts, "SetConfig")
	if err != nil {
		return nil, err
	}
	return &NadFunCurveSetConfigIterator{contract: _NadFunCurve.contract, event: "SetConfig", logs: logs, sub: sub}, nil
}

// WatchSetConfig is a free log subscription operation binding the contract event 0x38c6f46f7284d1c4440097c539a4a6566bd4810f5b157f5d7d0cf59f6180798e.
//
// Solidity: event SetConfig(((uint256,uint256,uint256),(uint256,uint256,uint24),(uint256,uint256[],uint256[])) params)
func (_NadFunCurve *NadFunCurveFilterer) WatchSetConfig(opts *bind.WatchOpts, sink chan<- *NadFunCurveSetConfig) (event.Subscription, error) {

	logs, sub, err := _NadFunCurve.contract.WatchLogs(opts, "SetConfig")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NadFunCurveSetConfig)
				if err := _NadFunCurve.contract.UnpackLog(event, "SetConfig", log); err != nil {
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

// ParseSetConfig is a log parse operation binding the contract event 0x38c6f46f7284d1c4440097c539a4a6566bd4810f5b157f5d7d0cf59f6180798e.
//
// Solidity: event SetConfig(((uint256,uint256,uint256),(uint256,uint256,uint24),(uint256,uint256[],uint256[])) params)
func (_NadFunCurve *NadFunCurveFilterer) ParseSetConfig(log types.Log) (*NadFunCurveSetConfig, error) {
	event := new(NadFunCurveSetConfig)
	if err := _NadFunCurve.contract.UnpackLog(event, "SetConfig", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
