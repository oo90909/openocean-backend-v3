// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package gambit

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

// DataSoreMetaData contains all meta data concerning the DataSore contract.
var DataSoreMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRoleStore\",\"name\":\"_roleStore\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"msgSender\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"role\",\"type\":\"string\"}],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"}],\"name\":\"addAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"value\",\"type\":\"bytes32\"}],\"name\":\"addBytes32\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"addUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"addressArrayValues\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"addressValues\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"}],\"name\":\"applyBoundedDeltaToUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"}],\"name\":\"applyDeltaToInt\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"},{\"internalType\":\"string\",\"name\":\"errorMessage\",\"type\":\"string\"}],\"name\":\"applyDeltaToUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"applyDeltaToUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"boolArrayValues\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"boolValues\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"bytes32ArrayValues\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"bytes32Values\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"}],\"name\":\"containsAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"value\",\"type\":\"bytes32\"}],\"name\":\"containsBytes32\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"containsUint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"}],\"name\":\"decrementInt\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"decrementUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getAddressArray\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"}],\"name\":\"getAddressCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"end\",\"type\":\"uint256\"}],\"name\":\"getAddressValuesAt\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getBoolArray\",\"outputs\":[{\"internalType\":\"bool[]\",\"name\":\"\",\"type\":\"bool[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getBytes32\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getBytes32Array\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"}],\"name\":\"getBytes32Count\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"end\",\"type\":\"uint256\"}],\"name\":\"getBytes32ValuesAt\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getInt\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getIntArray\",\"outputs\":[{\"internalType\":\"int256[]\",\"name\":\"\",\"type\":\"int256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getString\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getStringArray\",\"outputs\":[{\"internalType\":\"string[]\",\"name\":\"\",\"type\":\"string[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"getUintArray\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"}],\"name\":\"getUintCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"end\",\"type\":\"uint256\"}],\"name\":\"getUintValuesAt\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"}],\"name\":\"incrementInt\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"incrementUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"intArrayValues\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"intValues\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"}],\"name\":\"removeAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeAddressArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeBoolArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"value\",\"type\":\"bytes32\"}],\"name\":\"removeBytes32\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeBytes32\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeBytes32Array\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeInt\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeIntArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeString\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeStringArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"setKey\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"removeUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"removeUintArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"roleStore\",\"outputs\":[{\"internalType\":\"contractRoleStore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"}],\"name\":\"setAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"value\",\"type\":\"address[]\"}],\"name\":\"setAddressArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"bool\",\"name\":\"value\",\"type\":\"bool\"}],\"name\":\"setBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"bool[]\",\"name\":\"value\",\"type\":\"bool[]\"}],\"name\":\"setBoolArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"value\",\"type\":\"bytes32\"}],\"name\":\"setBytes32\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32[]\",\"name\":\"value\",\"type\":\"bytes32[]\"}],\"name\":\"setBytes32Array\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"}],\"name\":\"setInt\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"int256[]\",\"name\":\"value\",\"type\":\"int256[]\"}],\"name\":\"setIntArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"name\":\"setString\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"string[]\",\"name\":\"value\",\"type\":\"string[]\"}],\"name\":\"setStringArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"setUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"value\",\"type\":\"uint256[]\"}],\"name\":\"setUintArray\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"stringArrayValues\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"stringValues\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"uintArrayValues\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"uintValues\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// DataSoreABI is the input ABI used to generate the binding from.
// Deprecated: Use DataSoreMetaData.ABI instead.
var DataSoreABI = DataSoreMetaData.ABI

// DataSore is an auto generated Go binding around an Ethereum contract.
type DataSore struct {
	DataSoreCaller     // Read-only binding to the contract
	DataSoreTransactor // Write-only binding to the contract
	DataSoreFilterer   // Log filterer for contract events
}

// DataSoreCaller is an auto generated read-only Go binding around an Ethereum contract.
type DataSoreCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DataSoreTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DataSoreTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DataSoreFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DataSoreFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DataSoreSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DataSoreSession struct {
	Contract     *DataSore           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DataSoreCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DataSoreCallerSession struct {
	Contract *DataSoreCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// DataSoreTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DataSoreTransactorSession struct {
	Contract     *DataSoreTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DataSoreRaw is an auto generated low-level Go binding around an Ethereum contract.
type DataSoreRaw struct {
	Contract *DataSore // Generic contract binding to access the raw methods on
}

// DataSoreCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DataSoreCallerRaw struct {
	Contract *DataSoreCaller // Generic read-only contract binding to access the raw methods on
}

// DataSoreTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DataSoreTransactorRaw struct {
	Contract *DataSoreTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDataSore creates a new instance of DataSore, bound to a specific deployed contract.
func NewDataSore(address common.Address, backend bind.ContractBackend) (*DataSore, error) {
	contract, err := bindDataSore(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DataSore{DataSoreCaller: DataSoreCaller{contract: contract}, DataSoreTransactor: DataSoreTransactor{contract: contract}, DataSoreFilterer: DataSoreFilterer{contract: contract}}, nil
}

// NewDataSoreCaller creates a new read-only instance of DataSore, bound to a specific deployed contract.
func NewDataSoreCaller(address common.Address, caller bind.ContractCaller) (*DataSoreCaller, error) {
	contract, err := bindDataSore(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DataSoreCaller{contract: contract}, nil
}

// NewDataSoreTransactor creates a new write-only instance of DataSore, bound to a specific deployed contract.
func NewDataSoreTransactor(address common.Address, transactor bind.ContractTransactor) (*DataSoreTransactor, error) {
	contract, err := bindDataSore(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DataSoreTransactor{contract: contract}, nil
}

// NewDataSoreFilterer creates a new log filterer instance of DataSore, bound to a specific deployed contract.
func NewDataSoreFilterer(address common.Address, filterer bind.ContractFilterer) (*DataSoreFilterer, error) {
	contract, err := bindDataSore(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DataSoreFilterer{contract: contract}, nil
}

// bindDataSore binds a generic wrapper to an already deployed contract.
func bindDataSore(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DataSoreMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DataSore *DataSoreRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DataSore.Contract.DataSoreCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DataSore *DataSoreRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DataSore.Contract.DataSoreTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DataSore *DataSoreRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DataSore.Contract.DataSoreTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DataSore *DataSoreCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DataSore.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DataSore *DataSoreTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DataSore.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DataSore *DataSoreTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DataSore.Contract.contract.Transact(opts, method, params...)
}

// AddressArrayValues is a free data retrieval call binding the contract method 0x22f87464.
//
// Solidity: function addressArrayValues(bytes32 , uint256 ) view returns(address)
func (_DataSore *DataSoreCaller) AddressArrayValues(opts *bind.CallOpts, arg0 [32]byte, arg1 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "addressArrayValues", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AddressArrayValues is a free data retrieval call binding the contract method 0x22f87464.
//
// Solidity: function addressArrayValues(bytes32 , uint256 ) view returns(address)
func (_DataSore *DataSoreSession) AddressArrayValues(arg0 [32]byte, arg1 *big.Int) (common.Address, error) {
	return _DataSore.Contract.AddressArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// AddressArrayValues is a free data retrieval call binding the contract method 0x22f87464.
//
// Solidity: function addressArrayValues(bytes32 , uint256 ) view returns(address)
func (_DataSore *DataSoreCallerSession) AddressArrayValues(arg0 [32]byte, arg1 *big.Int) (common.Address, error) {
	return _DataSore.Contract.AddressArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// AddressValues is a free data retrieval call binding the contract method 0x22538dae.
//
// Solidity: function addressValues(bytes32 ) view returns(address)
func (_DataSore *DataSoreCaller) AddressValues(opts *bind.CallOpts, arg0 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "addressValues", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AddressValues is a free data retrieval call binding the contract method 0x22538dae.
//
// Solidity: function addressValues(bytes32 ) view returns(address)
func (_DataSore *DataSoreSession) AddressValues(arg0 [32]byte) (common.Address, error) {
	return _DataSore.Contract.AddressValues(&_DataSore.CallOpts, arg0)
}

// AddressValues is a free data retrieval call binding the contract method 0x22538dae.
//
// Solidity: function addressValues(bytes32 ) view returns(address)
func (_DataSore *DataSoreCallerSession) AddressValues(arg0 [32]byte) (common.Address, error) {
	return _DataSore.Contract.AddressValues(&_DataSore.CallOpts, arg0)
}

// BoolArrayValues is a free data retrieval call binding the contract method 0x80aacdcd.
//
// Solidity: function boolArrayValues(bytes32 , uint256 ) view returns(bool)
func (_DataSore *DataSoreCaller) BoolArrayValues(opts *bind.CallOpts, arg0 [32]byte, arg1 *big.Int) (bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "boolArrayValues", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// BoolArrayValues is a free data retrieval call binding the contract method 0x80aacdcd.
//
// Solidity: function boolArrayValues(bytes32 , uint256 ) view returns(bool)
func (_DataSore *DataSoreSession) BoolArrayValues(arg0 [32]byte, arg1 *big.Int) (bool, error) {
	return _DataSore.Contract.BoolArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// BoolArrayValues is a free data retrieval call binding the contract method 0x80aacdcd.
//
// Solidity: function boolArrayValues(bytes32 , uint256 ) view returns(bool)
func (_DataSore *DataSoreCallerSession) BoolArrayValues(arg0 [32]byte, arg1 *big.Int) (bool, error) {
	return _DataSore.Contract.BoolArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// BoolValues is a free data retrieval call binding the contract method 0x44a242b1.
//
// Solidity: function boolValues(bytes32 ) view returns(bool)
func (_DataSore *DataSoreCaller) BoolValues(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "boolValues", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// BoolValues is a free data retrieval call binding the contract method 0x44a242b1.
//
// Solidity: function boolValues(bytes32 ) view returns(bool)
func (_DataSore *DataSoreSession) BoolValues(arg0 [32]byte) (bool, error) {
	return _DataSore.Contract.BoolValues(&_DataSore.CallOpts, arg0)
}

// BoolValues is a free data retrieval call binding the contract method 0x44a242b1.
//
// Solidity: function boolValues(bytes32 ) view returns(bool)
func (_DataSore *DataSoreCallerSession) BoolValues(arg0 [32]byte) (bool, error) {
	return _DataSore.Contract.BoolValues(&_DataSore.CallOpts, arg0)
}

// Bytes32ArrayValues is a free data retrieval call binding the contract method 0xbf498dd3.
//
// Solidity: function bytes32ArrayValues(bytes32 , uint256 ) view returns(bytes32)
func (_DataSore *DataSoreCaller) Bytes32ArrayValues(opts *bind.CallOpts, arg0 [32]byte, arg1 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "bytes32ArrayValues", arg0, arg1)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Bytes32ArrayValues is a free data retrieval call binding the contract method 0xbf498dd3.
//
// Solidity: function bytes32ArrayValues(bytes32 , uint256 ) view returns(bytes32)
func (_DataSore *DataSoreSession) Bytes32ArrayValues(arg0 [32]byte, arg1 *big.Int) ([32]byte, error) {
	return _DataSore.Contract.Bytes32ArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// Bytes32ArrayValues is a free data retrieval call binding the contract method 0xbf498dd3.
//
// Solidity: function bytes32ArrayValues(bytes32 , uint256 ) view returns(bytes32)
func (_DataSore *DataSoreCallerSession) Bytes32ArrayValues(arg0 [32]byte, arg1 *big.Int) ([32]byte, error) {
	return _DataSore.Contract.Bytes32ArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// Bytes32Values is a free data retrieval call binding the contract method 0xd52852af.
//
// Solidity: function bytes32Values(bytes32 ) view returns(bytes32)
func (_DataSore *DataSoreCaller) Bytes32Values(opts *bind.CallOpts, arg0 [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "bytes32Values", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Bytes32Values is a free data retrieval call binding the contract method 0xd52852af.
//
// Solidity: function bytes32Values(bytes32 ) view returns(bytes32)
func (_DataSore *DataSoreSession) Bytes32Values(arg0 [32]byte) ([32]byte, error) {
	return _DataSore.Contract.Bytes32Values(&_DataSore.CallOpts, arg0)
}

// Bytes32Values is a free data retrieval call binding the contract method 0xd52852af.
//
// Solidity: function bytes32Values(bytes32 ) view returns(bytes32)
func (_DataSore *DataSoreCallerSession) Bytes32Values(arg0 [32]byte) ([32]byte, error) {
	return _DataSore.Contract.Bytes32Values(&_DataSore.CallOpts, arg0)
}

// ContainsAddress is a free data retrieval call binding the contract method 0xc769d1a1.
//
// Solidity: function containsAddress(bytes32 setKey, address value) view returns(bool)
func (_DataSore *DataSoreCaller) ContainsAddress(opts *bind.CallOpts, setKey [32]byte, value common.Address) (bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "containsAddress", setKey, value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ContainsAddress is a free data retrieval call binding the contract method 0xc769d1a1.
//
// Solidity: function containsAddress(bytes32 setKey, address value) view returns(bool)
func (_DataSore *DataSoreSession) ContainsAddress(setKey [32]byte, value common.Address) (bool, error) {
	return _DataSore.Contract.ContainsAddress(&_DataSore.CallOpts, setKey, value)
}

// ContainsAddress is a free data retrieval call binding the contract method 0xc769d1a1.
//
// Solidity: function containsAddress(bytes32 setKey, address value) view returns(bool)
func (_DataSore *DataSoreCallerSession) ContainsAddress(setKey [32]byte, value common.Address) (bool, error) {
	return _DataSore.Contract.ContainsAddress(&_DataSore.CallOpts, setKey, value)
}

// ContainsBytes32 is a free data retrieval call binding the contract method 0x91d4403c.
//
// Solidity: function containsBytes32(bytes32 setKey, bytes32 value) view returns(bool)
func (_DataSore *DataSoreCaller) ContainsBytes32(opts *bind.CallOpts, setKey [32]byte, value [32]byte) (bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "containsBytes32", setKey, value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ContainsBytes32 is a free data retrieval call binding the contract method 0x91d4403c.
//
// Solidity: function containsBytes32(bytes32 setKey, bytes32 value) view returns(bool)
func (_DataSore *DataSoreSession) ContainsBytes32(setKey [32]byte, value [32]byte) (bool, error) {
	return _DataSore.Contract.ContainsBytes32(&_DataSore.CallOpts, setKey, value)
}

// ContainsBytes32 is a free data retrieval call binding the contract method 0x91d4403c.
//
// Solidity: function containsBytes32(bytes32 setKey, bytes32 value) view returns(bool)
func (_DataSore *DataSoreCallerSession) ContainsBytes32(setKey [32]byte, value [32]byte) (bool, error) {
	return _DataSore.Contract.ContainsBytes32(&_DataSore.CallOpts, setKey, value)
}

// ContainsUint is a free data retrieval call binding the contract method 0x310b8882.
//
// Solidity: function containsUint(bytes32 setKey, uint256 value) view returns(bool)
func (_DataSore *DataSoreCaller) ContainsUint(opts *bind.CallOpts, setKey [32]byte, value *big.Int) (bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "containsUint", setKey, value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ContainsUint is a free data retrieval call binding the contract method 0x310b8882.
//
// Solidity: function containsUint(bytes32 setKey, uint256 value) view returns(bool)
func (_DataSore *DataSoreSession) ContainsUint(setKey [32]byte, value *big.Int) (bool, error) {
	return _DataSore.Contract.ContainsUint(&_DataSore.CallOpts, setKey, value)
}

// ContainsUint is a free data retrieval call binding the contract method 0x310b8882.
//
// Solidity: function containsUint(bytes32 setKey, uint256 value) view returns(bool)
func (_DataSore *DataSoreCallerSession) ContainsUint(setKey [32]byte, value *big.Int) (bool, error) {
	return _DataSore.Contract.ContainsUint(&_DataSore.CallOpts, setKey, value)
}

// GetAddress is a free data retrieval call binding the contract method 0x21f8a721.
//
// Solidity: function getAddress(bytes32 key) view returns(address)
func (_DataSore *DataSoreCaller) GetAddress(opts *bind.CallOpts, key [32]byte) (common.Address, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getAddress", key)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAddress is a free data retrieval call binding the contract method 0x21f8a721.
//
// Solidity: function getAddress(bytes32 key) view returns(address)
func (_DataSore *DataSoreSession) GetAddress(key [32]byte) (common.Address, error) {
	return _DataSore.Contract.GetAddress(&_DataSore.CallOpts, key)
}

// GetAddress is a free data retrieval call binding the contract method 0x21f8a721.
//
// Solidity: function getAddress(bytes32 key) view returns(address)
func (_DataSore *DataSoreCallerSession) GetAddress(key [32]byte) (common.Address, error) {
	return _DataSore.Contract.GetAddress(&_DataSore.CallOpts, key)
}

// GetAddressArray is a free data retrieval call binding the contract method 0x5948f733.
//
// Solidity: function getAddressArray(bytes32 key) view returns(address[])
func (_DataSore *DataSoreCaller) GetAddressArray(opts *bind.CallOpts, key [32]byte) ([]common.Address, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getAddressArray", key)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAddressArray is a free data retrieval call binding the contract method 0x5948f733.
//
// Solidity: function getAddressArray(bytes32 key) view returns(address[])
func (_DataSore *DataSoreSession) GetAddressArray(key [32]byte) ([]common.Address, error) {
	return _DataSore.Contract.GetAddressArray(&_DataSore.CallOpts, key)
}

// GetAddressArray is a free data retrieval call binding the contract method 0x5948f733.
//
// Solidity: function getAddressArray(bytes32 key) view returns(address[])
func (_DataSore *DataSoreCallerSession) GetAddressArray(key [32]byte) ([]common.Address, error) {
	return _DataSore.Contract.GetAddressArray(&_DataSore.CallOpts, key)
}

// GetAddressCount is a free data retrieval call binding the contract method 0x35ea8059.
//
// Solidity: function getAddressCount(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreCaller) GetAddressCount(opts *bind.CallOpts, setKey [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getAddressCount", setKey)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAddressCount is a free data retrieval call binding the contract method 0x35ea8059.
//
// Solidity: function getAddressCount(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreSession) GetAddressCount(setKey [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetAddressCount(&_DataSore.CallOpts, setKey)
}

// GetAddressCount is a free data retrieval call binding the contract method 0x35ea8059.
//
// Solidity: function getAddressCount(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreCallerSession) GetAddressCount(setKey [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetAddressCount(&_DataSore.CallOpts, setKey)
}

// GetAddressValuesAt is a free data retrieval call binding the contract method 0xe7e4148e.
//
// Solidity: function getAddressValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(address[])
func (_DataSore *DataSoreCaller) GetAddressValuesAt(opts *bind.CallOpts, setKey [32]byte, start *big.Int, end *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getAddressValuesAt", setKey, start, end)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAddressValuesAt is a free data retrieval call binding the contract method 0xe7e4148e.
//
// Solidity: function getAddressValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(address[])
func (_DataSore *DataSoreSession) GetAddressValuesAt(setKey [32]byte, start *big.Int, end *big.Int) ([]common.Address, error) {
	return _DataSore.Contract.GetAddressValuesAt(&_DataSore.CallOpts, setKey, start, end)
}

// GetAddressValuesAt is a free data retrieval call binding the contract method 0xe7e4148e.
//
// Solidity: function getAddressValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(address[])
func (_DataSore *DataSoreCallerSession) GetAddressValuesAt(setKey [32]byte, start *big.Int, end *big.Int) ([]common.Address, error) {
	return _DataSore.Contract.GetAddressValuesAt(&_DataSore.CallOpts, setKey, start, end)
}

// GetBool is a free data retrieval call binding the contract method 0x7ae1cfca.
//
// Solidity: function getBool(bytes32 key) view returns(bool)
func (_DataSore *DataSoreCaller) GetBool(opts *bind.CallOpts, key [32]byte) (bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getBool", key)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetBool is a free data retrieval call binding the contract method 0x7ae1cfca.
//
// Solidity: function getBool(bytes32 key) view returns(bool)
func (_DataSore *DataSoreSession) GetBool(key [32]byte) (bool, error) {
	return _DataSore.Contract.GetBool(&_DataSore.CallOpts, key)
}

// GetBool is a free data retrieval call binding the contract method 0x7ae1cfca.
//
// Solidity: function getBool(bytes32 key) view returns(bool)
func (_DataSore *DataSoreCallerSession) GetBool(key [32]byte) (bool, error) {
	return _DataSore.Contract.GetBool(&_DataSore.CallOpts, key)
}

// GetBoolArray is a free data retrieval call binding the contract method 0x116bb929.
//
// Solidity: function getBoolArray(bytes32 key) view returns(bool[])
func (_DataSore *DataSoreCaller) GetBoolArray(opts *bind.CallOpts, key [32]byte) ([]bool, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getBoolArray", key)

	if err != nil {
		return *new([]bool), err
	}

	out0 := *abi.ConvertType(out[0], new([]bool)).(*[]bool)

	return out0, err

}

// GetBoolArray is a free data retrieval call binding the contract method 0x116bb929.
//
// Solidity: function getBoolArray(bytes32 key) view returns(bool[])
func (_DataSore *DataSoreSession) GetBoolArray(key [32]byte) ([]bool, error) {
	return _DataSore.Contract.GetBoolArray(&_DataSore.CallOpts, key)
}

// GetBoolArray is a free data retrieval call binding the contract method 0x116bb929.
//
// Solidity: function getBoolArray(bytes32 key) view returns(bool[])
func (_DataSore *DataSoreCallerSession) GetBoolArray(key [32]byte) ([]bool, error) {
	return _DataSore.Contract.GetBoolArray(&_DataSore.CallOpts, key)
}

// GetBytes32 is a free data retrieval call binding the contract method 0xa6ed563e.
//
// Solidity: function getBytes32(bytes32 key) view returns(bytes32)
func (_DataSore *DataSoreCaller) GetBytes32(opts *bind.CallOpts, key [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getBytes32", key)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetBytes32 is a free data retrieval call binding the contract method 0xa6ed563e.
//
// Solidity: function getBytes32(bytes32 key) view returns(bytes32)
func (_DataSore *DataSoreSession) GetBytes32(key [32]byte) ([32]byte, error) {
	return _DataSore.Contract.GetBytes32(&_DataSore.CallOpts, key)
}

// GetBytes32 is a free data retrieval call binding the contract method 0xa6ed563e.
//
// Solidity: function getBytes32(bytes32 key) view returns(bytes32)
func (_DataSore *DataSoreCallerSession) GetBytes32(key [32]byte) ([32]byte, error) {
	return _DataSore.Contract.GetBytes32(&_DataSore.CallOpts, key)
}

// GetBytes32Array is a free data retrieval call binding the contract method 0xdd031997.
//
// Solidity: function getBytes32Array(bytes32 key) view returns(bytes32[])
func (_DataSore *DataSoreCaller) GetBytes32Array(opts *bind.CallOpts, key [32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getBytes32Array", key)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetBytes32Array is a free data retrieval call binding the contract method 0xdd031997.
//
// Solidity: function getBytes32Array(bytes32 key) view returns(bytes32[])
func (_DataSore *DataSoreSession) GetBytes32Array(key [32]byte) ([][32]byte, error) {
	return _DataSore.Contract.GetBytes32Array(&_DataSore.CallOpts, key)
}

// GetBytes32Array is a free data retrieval call binding the contract method 0xdd031997.
//
// Solidity: function getBytes32Array(bytes32 key) view returns(bytes32[])
func (_DataSore *DataSoreCallerSession) GetBytes32Array(key [32]byte) ([][32]byte, error) {
	return _DataSore.Contract.GetBytes32Array(&_DataSore.CallOpts, key)
}

// GetBytes32Count is a free data retrieval call binding the contract method 0xf3903b9f.
//
// Solidity: function getBytes32Count(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreCaller) GetBytes32Count(opts *bind.CallOpts, setKey [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getBytes32Count", setKey)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBytes32Count is a free data retrieval call binding the contract method 0xf3903b9f.
//
// Solidity: function getBytes32Count(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreSession) GetBytes32Count(setKey [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetBytes32Count(&_DataSore.CallOpts, setKey)
}

// GetBytes32Count is a free data retrieval call binding the contract method 0xf3903b9f.
//
// Solidity: function getBytes32Count(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreCallerSession) GetBytes32Count(setKey [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetBytes32Count(&_DataSore.CallOpts, setKey)
}

// GetBytes32ValuesAt is a free data retrieval call binding the contract method 0xf069052a.
//
// Solidity: function getBytes32ValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(bytes32[])
func (_DataSore *DataSoreCaller) GetBytes32ValuesAt(opts *bind.CallOpts, setKey [32]byte, start *big.Int, end *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getBytes32ValuesAt", setKey, start, end)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetBytes32ValuesAt is a free data retrieval call binding the contract method 0xf069052a.
//
// Solidity: function getBytes32ValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(bytes32[])
func (_DataSore *DataSoreSession) GetBytes32ValuesAt(setKey [32]byte, start *big.Int, end *big.Int) ([][32]byte, error) {
	return _DataSore.Contract.GetBytes32ValuesAt(&_DataSore.CallOpts, setKey, start, end)
}

// GetBytes32ValuesAt is a free data retrieval call binding the contract method 0xf069052a.
//
// Solidity: function getBytes32ValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(bytes32[])
func (_DataSore *DataSoreCallerSession) GetBytes32ValuesAt(setKey [32]byte, start *big.Int, end *big.Int) ([][32]byte, error) {
	return _DataSore.Contract.GetBytes32ValuesAt(&_DataSore.CallOpts, setKey, start, end)
}

// GetInt is a free data retrieval call binding the contract method 0xdc97d962.
//
// Solidity: function getInt(bytes32 key) view returns(int256)
func (_DataSore *DataSoreCaller) GetInt(opts *bind.CallOpts, key [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getInt", key)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetInt is a free data retrieval call binding the contract method 0xdc97d962.
//
// Solidity: function getInt(bytes32 key) view returns(int256)
func (_DataSore *DataSoreSession) GetInt(key [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetInt(&_DataSore.CallOpts, key)
}

// GetInt is a free data retrieval call binding the contract method 0xdc97d962.
//
// Solidity: function getInt(bytes32 key) view returns(int256)
func (_DataSore *DataSoreCallerSession) GetInt(key [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetInt(&_DataSore.CallOpts, key)
}

// GetIntArray is a free data retrieval call binding the contract method 0x2d2899b6.
//
// Solidity: function getIntArray(bytes32 key) view returns(int256[])
func (_DataSore *DataSoreCaller) GetIntArray(opts *bind.CallOpts, key [32]byte) ([]*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getIntArray", key)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetIntArray is a free data retrieval call binding the contract method 0x2d2899b6.
//
// Solidity: function getIntArray(bytes32 key) view returns(int256[])
func (_DataSore *DataSoreSession) GetIntArray(key [32]byte) ([]*big.Int, error) {
	return _DataSore.Contract.GetIntArray(&_DataSore.CallOpts, key)
}

// GetIntArray is a free data retrieval call binding the contract method 0x2d2899b6.
//
// Solidity: function getIntArray(bytes32 key) view returns(int256[])
func (_DataSore *DataSoreCallerSession) GetIntArray(key [32]byte) ([]*big.Int, error) {
	return _DataSore.Contract.GetIntArray(&_DataSore.CallOpts, key)
}

// GetString is a free data retrieval call binding the contract method 0x986e791a.
//
// Solidity: function getString(bytes32 key) view returns(string)
func (_DataSore *DataSoreCaller) GetString(opts *bind.CallOpts, key [32]byte) (string, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getString", key)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// GetString is a free data retrieval call binding the contract method 0x986e791a.
//
// Solidity: function getString(bytes32 key) view returns(string)
func (_DataSore *DataSoreSession) GetString(key [32]byte) (string, error) {
	return _DataSore.Contract.GetString(&_DataSore.CallOpts, key)
}

// GetString is a free data retrieval call binding the contract method 0x986e791a.
//
// Solidity: function getString(bytes32 key) view returns(string)
func (_DataSore *DataSoreCallerSession) GetString(key [32]byte) (string, error) {
	return _DataSore.Contract.GetString(&_DataSore.CallOpts, key)
}

// GetStringArray is a free data retrieval call binding the contract method 0x01677da2.
//
// Solidity: function getStringArray(bytes32 key) view returns(string[])
func (_DataSore *DataSoreCaller) GetStringArray(opts *bind.CallOpts, key [32]byte) ([]string, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getStringArray", key)

	if err != nil {
		return *new([]string), err
	}

	out0 := *abi.ConvertType(out[0], new([]string)).(*[]string)

	return out0, err

}

// GetStringArray is a free data retrieval call binding the contract method 0x01677da2.
//
// Solidity: function getStringArray(bytes32 key) view returns(string[])
func (_DataSore *DataSoreSession) GetStringArray(key [32]byte) ([]string, error) {
	return _DataSore.Contract.GetStringArray(&_DataSore.CallOpts, key)
}

// GetStringArray is a free data retrieval call binding the contract method 0x01677da2.
//
// Solidity: function getStringArray(bytes32 key) view returns(string[])
func (_DataSore *DataSoreCallerSession) GetStringArray(key [32]byte) ([]string, error) {
	return _DataSore.Contract.GetStringArray(&_DataSore.CallOpts, key)
}

// GetUint is a free data retrieval call binding the contract method 0xbd02d0f5.
//
// Solidity: function getUint(bytes32 key) view returns(uint256)
func (_DataSore *DataSoreCaller) GetUint(opts *bind.CallOpts, key [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getUint", key)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUint is a free data retrieval call binding the contract method 0xbd02d0f5.
//
// Solidity: function getUint(bytes32 key) view returns(uint256)
func (_DataSore *DataSoreSession) GetUint(key [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetUint(&_DataSore.CallOpts, key)
}

// GetUint is a free data retrieval call binding the contract method 0xbd02d0f5.
//
// Solidity: function getUint(bytes32 key) view returns(uint256)
func (_DataSore *DataSoreCallerSession) GetUint(key [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetUint(&_DataSore.CallOpts, key)
}

// GetUintArray is a free data retrieval call binding the contract method 0x86ac6bdf.
//
// Solidity: function getUintArray(bytes32 key) view returns(uint256[])
func (_DataSore *DataSoreCaller) GetUintArray(opts *bind.CallOpts, key [32]byte) ([]*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getUintArray", key)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetUintArray is a free data retrieval call binding the contract method 0x86ac6bdf.
//
// Solidity: function getUintArray(bytes32 key) view returns(uint256[])
func (_DataSore *DataSoreSession) GetUintArray(key [32]byte) ([]*big.Int, error) {
	return _DataSore.Contract.GetUintArray(&_DataSore.CallOpts, key)
}

// GetUintArray is a free data retrieval call binding the contract method 0x86ac6bdf.
//
// Solidity: function getUintArray(bytes32 key) view returns(uint256[])
func (_DataSore *DataSoreCallerSession) GetUintArray(key [32]byte) ([]*big.Int, error) {
	return _DataSore.Contract.GetUintArray(&_DataSore.CallOpts, key)
}

// GetUintCount is a free data retrieval call binding the contract method 0x065f21a7.
//
// Solidity: function getUintCount(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreCaller) GetUintCount(opts *bind.CallOpts, setKey [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getUintCount", setKey)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUintCount is a free data retrieval call binding the contract method 0x065f21a7.
//
// Solidity: function getUintCount(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreSession) GetUintCount(setKey [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetUintCount(&_DataSore.CallOpts, setKey)
}

// GetUintCount is a free data retrieval call binding the contract method 0x065f21a7.
//
// Solidity: function getUintCount(bytes32 setKey) view returns(uint256)
func (_DataSore *DataSoreCallerSession) GetUintCount(setKey [32]byte) (*big.Int, error) {
	return _DataSore.Contract.GetUintCount(&_DataSore.CallOpts, setKey)
}

// GetUintValuesAt is a free data retrieval call binding the contract method 0x7026d42c.
//
// Solidity: function getUintValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(uint256[])
func (_DataSore *DataSoreCaller) GetUintValuesAt(opts *bind.CallOpts, setKey [32]byte, start *big.Int, end *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "getUintValuesAt", setKey, start, end)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetUintValuesAt is a free data retrieval call binding the contract method 0x7026d42c.
//
// Solidity: function getUintValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(uint256[])
func (_DataSore *DataSoreSession) GetUintValuesAt(setKey [32]byte, start *big.Int, end *big.Int) ([]*big.Int, error) {
	return _DataSore.Contract.GetUintValuesAt(&_DataSore.CallOpts, setKey, start, end)
}

// GetUintValuesAt is a free data retrieval call binding the contract method 0x7026d42c.
//
// Solidity: function getUintValuesAt(bytes32 setKey, uint256 start, uint256 end) view returns(uint256[])
func (_DataSore *DataSoreCallerSession) GetUintValuesAt(setKey [32]byte, start *big.Int, end *big.Int) ([]*big.Int, error) {
	return _DataSore.Contract.GetUintValuesAt(&_DataSore.CallOpts, setKey, start, end)
}

// IntArrayValues is a free data retrieval call binding the contract method 0x6339734d.
//
// Solidity: function intArrayValues(bytes32 , uint256 ) view returns(int256)
func (_DataSore *DataSoreCaller) IntArrayValues(opts *bind.CallOpts, arg0 [32]byte, arg1 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "intArrayValues", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// IntArrayValues is a free data retrieval call binding the contract method 0x6339734d.
//
// Solidity: function intArrayValues(bytes32 , uint256 ) view returns(int256)
func (_DataSore *DataSoreSession) IntArrayValues(arg0 [32]byte, arg1 *big.Int) (*big.Int, error) {
	return _DataSore.Contract.IntArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// IntArrayValues is a free data retrieval call binding the contract method 0x6339734d.
//
// Solidity: function intArrayValues(bytes32 , uint256 ) view returns(int256)
func (_DataSore *DataSoreCallerSession) IntArrayValues(arg0 [32]byte, arg1 *big.Int) (*big.Int, error) {
	return _DataSore.Contract.IntArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// IntValues is a free data retrieval call binding the contract method 0x743df325.
//
// Solidity: function intValues(bytes32 ) view returns(int256)
func (_DataSore *DataSoreCaller) IntValues(opts *bind.CallOpts, arg0 [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "intValues", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// IntValues is a free data retrieval call binding the contract method 0x743df325.
//
// Solidity: function intValues(bytes32 ) view returns(int256)
func (_DataSore *DataSoreSession) IntValues(arg0 [32]byte) (*big.Int, error) {
	return _DataSore.Contract.IntValues(&_DataSore.CallOpts, arg0)
}

// IntValues is a free data retrieval call binding the contract method 0x743df325.
//
// Solidity: function intValues(bytes32 ) view returns(int256)
func (_DataSore *DataSoreCallerSession) IntValues(arg0 [32]byte) (*big.Int, error) {
	return _DataSore.Contract.IntValues(&_DataSore.CallOpts, arg0)
}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_DataSore *DataSoreCaller) RoleStore(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "roleStore")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_DataSore *DataSoreSession) RoleStore() (common.Address, error) {
	return _DataSore.Contract.RoleStore(&_DataSore.CallOpts)
}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_DataSore *DataSoreCallerSession) RoleStore() (common.Address, error) {
	return _DataSore.Contract.RoleStore(&_DataSore.CallOpts)
}

// StringArrayValues is a free data retrieval call binding the contract method 0xb8320a08.
//
// Solidity: function stringArrayValues(bytes32 , uint256 ) view returns(string)
func (_DataSore *DataSoreCaller) StringArrayValues(opts *bind.CallOpts, arg0 [32]byte, arg1 *big.Int) (string, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "stringArrayValues", arg0, arg1)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// StringArrayValues is a free data retrieval call binding the contract method 0xb8320a08.
//
// Solidity: function stringArrayValues(bytes32 , uint256 ) view returns(string)
func (_DataSore *DataSoreSession) StringArrayValues(arg0 [32]byte, arg1 *big.Int) (string, error) {
	return _DataSore.Contract.StringArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// StringArrayValues is a free data retrieval call binding the contract method 0xb8320a08.
//
// Solidity: function stringArrayValues(bytes32 , uint256 ) view returns(string)
func (_DataSore *DataSoreCallerSession) StringArrayValues(arg0 [32]byte, arg1 *big.Int) (string, error) {
	return _DataSore.Contract.StringArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// StringValues is a free data retrieval call binding the contract method 0xf15caeac.
//
// Solidity: function stringValues(bytes32 ) view returns(string)
func (_DataSore *DataSoreCaller) StringValues(opts *bind.CallOpts, arg0 [32]byte) (string, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "stringValues", arg0)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// StringValues is a free data retrieval call binding the contract method 0xf15caeac.
//
// Solidity: function stringValues(bytes32 ) view returns(string)
func (_DataSore *DataSoreSession) StringValues(arg0 [32]byte) (string, error) {
	return _DataSore.Contract.StringValues(&_DataSore.CallOpts, arg0)
}

// StringValues is a free data retrieval call binding the contract method 0xf15caeac.
//
// Solidity: function stringValues(bytes32 ) view returns(string)
func (_DataSore *DataSoreCallerSession) StringValues(arg0 [32]byte) (string, error) {
	return _DataSore.Contract.StringValues(&_DataSore.CallOpts, arg0)
}

// UintArrayValues is a free data retrieval call binding the contract method 0xc4f00fde.
//
// Solidity: function uintArrayValues(bytes32 , uint256 ) view returns(uint256)
func (_DataSore *DataSoreCaller) UintArrayValues(opts *bind.CallOpts, arg0 [32]byte, arg1 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "uintArrayValues", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UintArrayValues is a free data retrieval call binding the contract method 0xc4f00fde.
//
// Solidity: function uintArrayValues(bytes32 , uint256 ) view returns(uint256)
func (_DataSore *DataSoreSession) UintArrayValues(arg0 [32]byte, arg1 *big.Int) (*big.Int, error) {
	return _DataSore.Contract.UintArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// UintArrayValues is a free data retrieval call binding the contract method 0xc4f00fde.
//
// Solidity: function uintArrayValues(bytes32 , uint256 ) view returns(uint256)
func (_DataSore *DataSoreCallerSession) UintArrayValues(arg0 [32]byte, arg1 *big.Int) (*big.Int, error) {
	return _DataSore.Contract.UintArrayValues(&_DataSore.CallOpts, arg0, arg1)
}

// UintValues is a free data retrieval call binding the contract method 0xd38eebc7.
//
// Solidity: function uintValues(bytes32 ) view returns(uint256)
func (_DataSore *DataSoreCaller) UintValues(opts *bind.CallOpts, arg0 [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DataSore.contract.Call(opts, &out, "uintValues", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UintValues is a free data retrieval call binding the contract method 0xd38eebc7.
//
// Solidity: function uintValues(bytes32 ) view returns(uint256)
func (_DataSore *DataSoreSession) UintValues(arg0 [32]byte) (*big.Int, error) {
	return _DataSore.Contract.UintValues(&_DataSore.CallOpts, arg0)
}

// UintValues is a free data retrieval call binding the contract method 0xd38eebc7.
//
// Solidity: function uintValues(bytes32 ) view returns(uint256)
func (_DataSore *DataSoreCallerSession) UintValues(arg0 [32]byte) (*big.Int, error) {
	return _DataSore.Contract.UintValues(&_DataSore.CallOpts, arg0)
}

// AddAddress is a paid mutator transaction binding the contract method 0xb348e639.
//
// Solidity: function addAddress(bytes32 setKey, address value) returns()
func (_DataSore *DataSoreTransactor) AddAddress(opts *bind.TransactOpts, setKey [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "addAddress", setKey, value)
}

// AddAddress is a paid mutator transaction binding the contract method 0xb348e639.
//
// Solidity: function addAddress(bytes32 setKey, address value) returns()
func (_DataSore *DataSoreSession) AddAddress(setKey [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.AddAddress(&_DataSore.TransactOpts, setKey, value)
}

// AddAddress is a paid mutator transaction binding the contract method 0xb348e639.
//
// Solidity: function addAddress(bytes32 setKey, address value) returns()
func (_DataSore *DataSoreTransactorSession) AddAddress(setKey [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.AddAddress(&_DataSore.TransactOpts, setKey, value)
}

// AddBytes32 is a paid mutator transaction binding the contract method 0xc80f4c62.
//
// Solidity: function addBytes32(bytes32 setKey, bytes32 value) returns()
func (_DataSore *DataSoreTransactor) AddBytes32(opts *bind.TransactOpts, setKey [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "addBytes32", setKey, value)
}

// AddBytes32 is a paid mutator transaction binding the contract method 0xc80f4c62.
//
// Solidity: function addBytes32(bytes32 setKey, bytes32 value) returns()
func (_DataSore *DataSoreSession) AddBytes32(setKey [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.AddBytes32(&_DataSore.TransactOpts, setKey, value)
}

// AddBytes32 is a paid mutator transaction binding the contract method 0xc80f4c62.
//
// Solidity: function addBytes32(bytes32 setKey, bytes32 value) returns()
func (_DataSore *DataSoreTransactorSession) AddBytes32(setKey [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.AddBytes32(&_DataSore.TransactOpts, setKey, value)
}

// AddUint is a paid mutator transaction binding the contract method 0xadb353dc.
//
// Solidity: function addUint(bytes32 setKey, uint256 value) returns()
func (_DataSore *DataSoreTransactor) AddUint(opts *bind.TransactOpts, setKey [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "addUint", setKey, value)
}

// AddUint is a paid mutator transaction binding the contract method 0xadb353dc.
//
// Solidity: function addUint(bytes32 setKey, uint256 value) returns()
func (_DataSore *DataSoreSession) AddUint(setKey [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.AddUint(&_DataSore.TransactOpts, setKey, value)
}

// AddUint is a paid mutator transaction binding the contract method 0xadb353dc.
//
// Solidity: function addUint(bytes32 setKey, uint256 value) returns()
func (_DataSore *DataSoreTransactorSession) AddUint(setKey [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.AddUint(&_DataSore.TransactOpts, setKey, value)
}

// ApplyBoundedDeltaToUint is a paid mutator transaction binding the contract method 0x8ca498b0.
//
// Solidity: function applyBoundedDeltaToUint(bytes32 key, int256 value) returns(uint256)
func (_DataSore *DataSoreTransactor) ApplyBoundedDeltaToUint(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "applyBoundedDeltaToUint", key, value)
}

// ApplyBoundedDeltaToUint is a paid mutator transaction binding the contract method 0x8ca498b0.
//
// Solidity: function applyBoundedDeltaToUint(bytes32 key, int256 value) returns(uint256)
func (_DataSore *DataSoreSession) ApplyBoundedDeltaToUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyBoundedDeltaToUint(&_DataSore.TransactOpts, key, value)
}

// ApplyBoundedDeltaToUint is a paid mutator transaction binding the contract method 0x8ca498b0.
//
// Solidity: function applyBoundedDeltaToUint(bytes32 key, int256 value) returns(uint256)
func (_DataSore *DataSoreTransactorSession) ApplyBoundedDeltaToUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyBoundedDeltaToUint(&_DataSore.TransactOpts, key, value)
}

// ApplyDeltaToInt is a paid mutator transaction binding the contract method 0xe4e36c4e.
//
// Solidity: function applyDeltaToInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactor) ApplyDeltaToInt(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "applyDeltaToInt", key, value)
}

// ApplyDeltaToInt is a paid mutator transaction binding the contract method 0xe4e36c4e.
//
// Solidity: function applyDeltaToInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreSession) ApplyDeltaToInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyDeltaToInt(&_DataSore.TransactOpts, key, value)
}

// ApplyDeltaToInt is a paid mutator transaction binding the contract method 0xe4e36c4e.
//
// Solidity: function applyDeltaToInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactorSession) ApplyDeltaToInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyDeltaToInt(&_DataSore.TransactOpts, key, value)
}

// ApplyDeltaToUint is a paid mutator transaction binding the contract method 0x32f85bbf.
//
// Solidity: function applyDeltaToUint(bytes32 key, int256 value, string errorMessage) returns(uint256)
func (_DataSore *DataSoreTransactor) ApplyDeltaToUint(opts *bind.TransactOpts, key [32]byte, value *big.Int, errorMessage string) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "applyDeltaToUint", key, value, errorMessage)
}

// ApplyDeltaToUint is a paid mutator transaction binding the contract method 0x32f85bbf.
//
// Solidity: function applyDeltaToUint(bytes32 key, int256 value, string errorMessage) returns(uint256)
func (_DataSore *DataSoreSession) ApplyDeltaToUint(key [32]byte, value *big.Int, errorMessage string) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyDeltaToUint(&_DataSore.TransactOpts, key, value, errorMessage)
}

// ApplyDeltaToUint is a paid mutator transaction binding the contract method 0x32f85bbf.
//
// Solidity: function applyDeltaToUint(bytes32 key, int256 value, string errorMessage) returns(uint256)
func (_DataSore *DataSoreTransactorSession) ApplyDeltaToUint(key [32]byte, value *big.Int, errorMessage string) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyDeltaToUint(&_DataSore.TransactOpts, key, value, errorMessage)
}

// ApplyDeltaToUint0 is a paid mutator transaction binding the contract method 0x3dbacd1a.
//
// Solidity: function applyDeltaToUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactor) ApplyDeltaToUint0(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "applyDeltaToUint0", key, value)
}

// ApplyDeltaToUint0 is a paid mutator transaction binding the contract method 0x3dbacd1a.
//
// Solidity: function applyDeltaToUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreSession) ApplyDeltaToUint0(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyDeltaToUint0(&_DataSore.TransactOpts, key, value)
}

// ApplyDeltaToUint0 is a paid mutator transaction binding the contract method 0x3dbacd1a.
//
// Solidity: function applyDeltaToUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactorSession) ApplyDeltaToUint0(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.ApplyDeltaToUint0(&_DataSore.TransactOpts, key, value)
}

// DecrementInt is a paid mutator transaction binding the contract method 0x6fae54f0.
//
// Solidity: function decrementInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactor) DecrementInt(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "decrementInt", key, value)
}

// DecrementInt is a paid mutator transaction binding the contract method 0x6fae54f0.
//
// Solidity: function decrementInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreSession) DecrementInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.DecrementInt(&_DataSore.TransactOpts, key, value)
}

// DecrementInt is a paid mutator transaction binding the contract method 0x6fae54f0.
//
// Solidity: function decrementInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactorSession) DecrementInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.DecrementInt(&_DataSore.TransactOpts, key, value)
}

// DecrementUint is a paid mutator transaction binding the contract method 0xe98aabc1.
//
// Solidity: function decrementUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactor) DecrementUint(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "decrementUint", key, value)
}

// DecrementUint is a paid mutator transaction binding the contract method 0xe98aabc1.
//
// Solidity: function decrementUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreSession) DecrementUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.DecrementUint(&_DataSore.TransactOpts, key, value)
}

// DecrementUint is a paid mutator transaction binding the contract method 0xe98aabc1.
//
// Solidity: function decrementUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactorSession) DecrementUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.DecrementUint(&_DataSore.TransactOpts, key, value)
}

// IncrementInt is a paid mutator transaction binding the contract method 0xcbb093dd.
//
// Solidity: function incrementInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactor) IncrementInt(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "incrementInt", key, value)
}

// IncrementInt is a paid mutator transaction binding the contract method 0xcbb093dd.
//
// Solidity: function incrementInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreSession) IncrementInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.IncrementInt(&_DataSore.TransactOpts, key, value)
}

// IncrementInt is a paid mutator transaction binding the contract method 0xcbb093dd.
//
// Solidity: function incrementInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactorSession) IncrementInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.IncrementInt(&_DataSore.TransactOpts, key, value)
}

// IncrementUint is a paid mutator transaction binding the contract method 0x340dbab3.
//
// Solidity: function incrementUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactor) IncrementUint(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "incrementUint", key, value)
}

// IncrementUint is a paid mutator transaction binding the contract method 0x340dbab3.
//
// Solidity: function incrementUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreSession) IncrementUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.IncrementUint(&_DataSore.TransactOpts, key, value)
}

// IncrementUint is a paid mutator transaction binding the contract method 0x340dbab3.
//
// Solidity: function incrementUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactorSession) IncrementUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.IncrementUint(&_DataSore.TransactOpts, key, value)
}

// RemoveAddress is a paid mutator transaction binding the contract method 0x69721d41.
//
// Solidity: function removeAddress(bytes32 setKey, address value) returns()
func (_DataSore *DataSoreTransactor) RemoveAddress(opts *bind.TransactOpts, setKey [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeAddress", setKey, value)
}

// RemoveAddress is a paid mutator transaction binding the contract method 0x69721d41.
//
// Solidity: function removeAddress(bytes32 setKey, address value) returns()
func (_DataSore *DataSoreSession) RemoveAddress(setKey [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveAddress(&_DataSore.TransactOpts, setKey, value)
}

// RemoveAddress is a paid mutator transaction binding the contract method 0x69721d41.
//
// Solidity: function removeAddress(bytes32 setKey, address value) returns()
func (_DataSore *DataSoreTransactorSession) RemoveAddress(setKey [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveAddress(&_DataSore.TransactOpts, setKey, value)
}

// RemoveAddress0 is a paid mutator transaction binding the contract method 0x9faf6fb6.
//
// Solidity: function removeAddress(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveAddress0(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeAddress0", key)
}

// RemoveAddress0 is a paid mutator transaction binding the contract method 0x9faf6fb6.
//
// Solidity: function removeAddress(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveAddress0(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveAddress0(&_DataSore.TransactOpts, key)
}

// RemoveAddress0 is a paid mutator transaction binding the contract method 0x9faf6fb6.
//
// Solidity: function removeAddress(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveAddress0(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveAddress0(&_DataSore.TransactOpts, key)
}

// RemoveAddressArray is a paid mutator transaction binding the contract method 0xc1dc9182.
//
// Solidity: function removeAddressArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveAddressArray(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeAddressArray", key)
}

// RemoveAddressArray is a paid mutator transaction binding the contract method 0xc1dc9182.
//
// Solidity: function removeAddressArray(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveAddressArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveAddressArray(&_DataSore.TransactOpts, key)
}

// RemoveAddressArray is a paid mutator transaction binding the contract method 0xc1dc9182.
//
// Solidity: function removeAddressArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveAddressArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveAddressArray(&_DataSore.TransactOpts, key)
}

// RemoveBool is a paid mutator transaction binding the contract method 0x9fe7ac12.
//
// Solidity: function removeBool(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveBool(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeBool", key)
}

// RemoveBool is a paid mutator transaction binding the contract method 0x9fe7ac12.
//
// Solidity: function removeBool(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveBool(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBool(&_DataSore.TransactOpts, key)
}

// RemoveBool is a paid mutator transaction binding the contract method 0x9fe7ac12.
//
// Solidity: function removeBool(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveBool(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBool(&_DataSore.TransactOpts, key)
}

// RemoveBoolArray is a paid mutator transaction binding the contract method 0xf51fc0d9.
//
// Solidity: function removeBoolArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveBoolArray(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeBoolArray", key)
}

// RemoveBoolArray is a paid mutator transaction binding the contract method 0xf51fc0d9.
//
// Solidity: function removeBoolArray(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveBoolArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBoolArray(&_DataSore.TransactOpts, key)
}

// RemoveBoolArray is a paid mutator transaction binding the contract method 0xf51fc0d9.
//
// Solidity: function removeBoolArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveBoolArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBoolArray(&_DataSore.TransactOpts, key)
}

// RemoveBytes32 is a paid mutator transaction binding the contract method 0x9921c3cc.
//
// Solidity: function removeBytes32(bytes32 setKey, bytes32 value) returns()
func (_DataSore *DataSoreTransactor) RemoveBytes32(opts *bind.TransactOpts, setKey [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeBytes32", setKey, value)
}

// RemoveBytes32 is a paid mutator transaction binding the contract method 0x9921c3cc.
//
// Solidity: function removeBytes32(bytes32 setKey, bytes32 value) returns()
func (_DataSore *DataSoreSession) RemoveBytes32(setKey [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBytes32(&_DataSore.TransactOpts, setKey, value)
}

// RemoveBytes32 is a paid mutator transaction binding the contract method 0x9921c3cc.
//
// Solidity: function removeBytes32(bytes32 setKey, bytes32 value) returns()
func (_DataSore *DataSoreTransactorSession) RemoveBytes32(setKey [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBytes32(&_DataSore.TransactOpts, setKey, value)
}

// RemoveBytes320 is a paid mutator transaction binding the contract method 0xcf6a8722.
//
// Solidity: function removeBytes32(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveBytes320(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeBytes320", key)
}

// RemoveBytes320 is a paid mutator transaction binding the contract method 0xcf6a8722.
//
// Solidity: function removeBytes32(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveBytes320(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBytes320(&_DataSore.TransactOpts, key)
}

// RemoveBytes320 is a paid mutator transaction binding the contract method 0xcf6a8722.
//
// Solidity: function removeBytes32(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveBytes320(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBytes320(&_DataSore.TransactOpts, key)
}

// RemoveBytes32Array is a paid mutator transaction binding the contract method 0xbf7f035a.
//
// Solidity: function removeBytes32Array(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveBytes32Array(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeBytes32Array", key)
}

// RemoveBytes32Array is a paid mutator transaction binding the contract method 0xbf7f035a.
//
// Solidity: function removeBytes32Array(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveBytes32Array(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBytes32Array(&_DataSore.TransactOpts, key)
}

// RemoveBytes32Array is a paid mutator transaction binding the contract method 0xbf7f035a.
//
// Solidity: function removeBytes32Array(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveBytes32Array(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveBytes32Array(&_DataSore.TransactOpts, key)
}

// RemoveInt is a paid mutator transaction binding the contract method 0xe62461ce.
//
// Solidity: function removeInt(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveInt(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeInt", key)
}

// RemoveInt is a paid mutator transaction binding the contract method 0xe62461ce.
//
// Solidity: function removeInt(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveInt(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveInt(&_DataSore.TransactOpts, key)
}

// RemoveInt is a paid mutator transaction binding the contract method 0xe62461ce.
//
// Solidity: function removeInt(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveInt(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveInt(&_DataSore.TransactOpts, key)
}

// RemoveIntArray is a paid mutator transaction binding the contract method 0x499ea50e.
//
// Solidity: function removeIntArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveIntArray(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeIntArray", key)
}

// RemoveIntArray is a paid mutator transaction binding the contract method 0x499ea50e.
//
// Solidity: function removeIntArray(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveIntArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveIntArray(&_DataSore.TransactOpts, key)
}

// RemoveIntArray is a paid mutator transaction binding the contract method 0x499ea50e.
//
// Solidity: function removeIntArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveIntArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveIntArray(&_DataSore.TransactOpts, key)
}

// RemoveString is a paid mutator transaction binding the contract method 0xcc50eadd.
//
// Solidity: function removeString(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveString(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeString", key)
}

// RemoveString is a paid mutator transaction binding the contract method 0xcc50eadd.
//
// Solidity: function removeString(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveString(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveString(&_DataSore.TransactOpts, key)
}

// RemoveString is a paid mutator transaction binding the contract method 0xcc50eadd.
//
// Solidity: function removeString(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveString(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveString(&_DataSore.TransactOpts, key)
}

// RemoveStringArray is a paid mutator transaction binding the contract method 0xe208a70d.
//
// Solidity: function removeStringArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveStringArray(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeStringArray", key)
}

// RemoveStringArray is a paid mutator transaction binding the contract method 0xe208a70d.
//
// Solidity: function removeStringArray(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveStringArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveStringArray(&_DataSore.TransactOpts, key)
}

// RemoveStringArray is a paid mutator transaction binding the contract method 0xe208a70d.
//
// Solidity: function removeStringArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveStringArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveStringArray(&_DataSore.TransactOpts, key)
}

// RemoveUint is a paid mutator transaction binding the contract method 0x42c3bd96.
//
// Solidity: function removeUint(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveUint(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeUint", key)
}

// RemoveUint is a paid mutator transaction binding the contract method 0x42c3bd96.
//
// Solidity: function removeUint(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveUint(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveUint(&_DataSore.TransactOpts, key)
}

// RemoveUint is a paid mutator transaction binding the contract method 0x42c3bd96.
//
// Solidity: function removeUint(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveUint(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveUint(&_DataSore.TransactOpts, key)
}

// RemoveUint0 is a paid mutator transaction binding the contract method 0x93266f9a.
//
// Solidity: function removeUint(bytes32 setKey, uint256 value) returns()
func (_DataSore *DataSoreTransactor) RemoveUint0(opts *bind.TransactOpts, setKey [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeUint0", setKey, value)
}

// RemoveUint0 is a paid mutator transaction binding the contract method 0x93266f9a.
//
// Solidity: function removeUint(bytes32 setKey, uint256 value) returns()
func (_DataSore *DataSoreSession) RemoveUint0(setKey [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveUint0(&_DataSore.TransactOpts, setKey, value)
}

// RemoveUint0 is a paid mutator transaction binding the contract method 0x93266f9a.
//
// Solidity: function removeUint(bytes32 setKey, uint256 value) returns()
func (_DataSore *DataSoreTransactorSession) RemoveUint0(setKey [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveUint0(&_DataSore.TransactOpts, setKey, value)
}

// RemoveUintArray is a paid mutator transaction binding the contract method 0xbe43caa3.
//
// Solidity: function removeUintArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactor) RemoveUintArray(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "removeUintArray", key)
}

// RemoveUintArray is a paid mutator transaction binding the contract method 0xbe43caa3.
//
// Solidity: function removeUintArray(bytes32 key) returns()
func (_DataSore *DataSoreSession) RemoveUintArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveUintArray(&_DataSore.TransactOpts, key)
}

// RemoveUintArray is a paid mutator transaction binding the contract method 0xbe43caa3.
//
// Solidity: function removeUintArray(bytes32 key) returns()
func (_DataSore *DataSoreTransactorSession) RemoveUintArray(key [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.RemoveUintArray(&_DataSore.TransactOpts, key)
}

// SetAddress is a paid mutator transaction binding the contract method 0xca446dd9.
//
// Solidity: function setAddress(bytes32 key, address value) returns(address)
func (_DataSore *DataSoreTransactor) SetAddress(opts *bind.TransactOpts, key [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setAddress", key, value)
}

// SetAddress is a paid mutator transaction binding the contract method 0xca446dd9.
//
// Solidity: function setAddress(bytes32 key, address value) returns(address)
func (_DataSore *DataSoreSession) SetAddress(key [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.SetAddress(&_DataSore.TransactOpts, key, value)
}

// SetAddress is a paid mutator transaction binding the contract method 0xca446dd9.
//
// Solidity: function setAddress(bytes32 key, address value) returns(address)
func (_DataSore *DataSoreTransactorSession) SetAddress(key [32]byte, value common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.SetAddress(&_DataSore.TransactOpts, key, value)
}

// SetAddressArray is a paid mutator transaction binding the contract method 0xec672cf6.
//
// Solidity: function setAddressArray(bytes32 key, address[] value) returns()
func (_DataSore *DataSoreTransactor) SetAddressArray(opts *bind.TransactOpts, key [32]byte, value []common.Address) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setAddressArray", key, value)
}

// SetAddressArray is a paid mutator transaction binding the contract method 0xec672cf6.
//
// Solidity: function setAddressArray(bytes32 key, address[] value) returns()
func (_DataSore *DataSoreSession) SetAddressArray(key [32]byte, value []common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.SetAddressArray(&_DataSore.TransactOpts, key, value)
}

// SetAddressArray is a paid mutator transaction binding the contract method 0xec672cf6.
//
// Solidity: function setAddressArray(bytes32 key, address[] value) returns()
func (_DataSore *DataSoreTransactorSession) SetAddressArray(key [32]byte, value []common.Address) (*types.Transaction, error) {
	return _DataSore.Contract.SetAddressArray(&_DataSore.TransactOpts, key, value)
}

// SetBool is a paid mutator transaction binding the contract method 0xabfdcced.
//
// Solidity: function setBool(bytes32 key, bool value) returns(bool)
func (_DataSore *DataSoreTransactor) SetBool(opts *bind.TransactOpts, key [32]byte, value bool) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setBool", key, value)
}

// SetBool is a paid mutator transaction binding the contract method 0xabfdcced.
//
// Solidity: function setBool(bytes32 key, bool value) returns(bool)
func (_DataSore *DataSoreSession) SetBool(key [32]byte, value bool) (*types.Transaction, error) {
	return _DataSore.Contract.SetBool(&_DataSore.TransactOpts, key, value)
}

// SetBool is a paid mutator transaction binding the contract method 0xabfdcced.
//
// Solidity: function setBool(bytes32 key, bool value) returns(bool)
func (_DataSore *DataSoreTransactorSession) SetBool(key [32]byte, value bool) (*types.Transaction, error) {
	return _DataSore.Contract.SetBool(&_DataSore.TransactOpts, key, value)
}

// SetBoolArray is a paid mutator transaction binding the contract method 0x35d4d407.
//
// Solidity: function setBoolArray(bytes32 key, bool[] value) returns()
func (_DataSore *DataSoreTransactor) SetBoolArray(opts *bind.TransactOpts, key [32]byte, value []bool) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setBoolArray", key, value)
}

// SetBoolArray is a paid mutator transaction binding the contract method 0x35d4d407.
//
// Solidity: function setBoolArray(bytes32 key, bool[] value) returns()
func (_DataSore *DataSoreSession) SetBoolArray(key [32]byte, value []bool) (*types.Transaction, error) {
	return _DataSore.Contract.SetBoolArray(&_DataSore.TransactOpts, key, value)
}

// SetBoolArray is a paid mutator transaction binding the contract method 0x35d4d407.
//
// Solidity: function setBoolArray(bytes32 key, bool[] value) returns()
func (_DataSore *DataSoreTransactorSession) SetBoolArray(key [32]byte, value []bool) (*types.Transaction, error) {
	return _DataSore.Contract.SetBoolArray(&_DataSore.TransactOpts, key, value)
}

// SetBytes32 is a paid mutator transaction binding the contract method 0x4e91db08.
//
// Solidity: function setBytes32(bytes32 key, bytes32 value) returns(bytes32)
func (_DataSore *DataSoreTransactor) SetBytes32(opts *bind.TransactOpts, key [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setBytes32", key, value)
}

// SetBytes32 is a paid mutator transaction binding the contract method 0x4e91db08.
//
// Solidity: function setBytes32(bytes32 key, bytes32 value) returns(bytes32)
func (_DataSore *DataSoreSession) SetBytes32(key [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.SetBytes32(&_DataSore.TransactOpts, key, value)
}

// SetBytes32 is a paid mutator transaction binding the contract method 0x4e91db08.
//
// Solidity: function setBytes32(bytes32 key, bytes32 value) returns(bytes32)
func (_DataSore *DataSoreTransactorSession) SetBytes32(key [32]byte, value [32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.SetBytes32(&_DataSore.TransactOpts, key, value)
}

// SetBytes32Array is a paid mutator transaction binding the contract method 0x26004846.
//
// Solidity: function setBytes32Array(bytes32 key, bytes32[] value) returns()
func (_DataSore *DataSoreTransactor) SetBytes32Array(opts *bind.TransactOpts, key [32]byte, value [][32]byte) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setBytes32Array", key, value)
}

// SetBytes32Array is a paid mutator transaction binding the contract method 0x26004846.
//
// Solidity: function setBytes32Array(bytes32 key, bytes32[] value) returns()
func (_DataSore *DataSoreSession) SetBytes32Array(key [32]byte, value [][32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.SetBytes32Array(&_DataSore.TransactOpts, key, value)
}

// SetBytes32Array is a paid mutator transaction binding the contract method 0x26004846.
//
// Solidity: function setBytes32Array(bytes32 key, bytes32[] value) returns()
func (_DataSore *DataSoreTransactorSession) SetBytes32Array(key [32]byte, value [][32]byte) (*types.Transaction, error) {
	return _DataSore.Contract.SetBytes32Array(&_DataSore.TransactOpts, key, value)
}

// SetInt is a paid mutator transaction binding the contract method 0x3e49bed0.
//
// Solidity: function setInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactor) SetInt(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setInt", key, value)
}

// SetInt is a paid mutator transaction binding the contract method 0x3e49bed0.
//
// Solidity: function setInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreSession) SetInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetInt(&_DataSore.TransactOpts, key, value)
}

// SetInt is a paid mutator transaction binding the contract method 0x3e49bed0.
//
// Solidity: function setInt(bytes32 key, int256 value) returns(int256)
func (_DataSore *DataSoreTransactorSession) SetInt(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetInt(&_DataSore.TransactOpts, key, value)
}

// SetIntArray is a paid mutator transaction binding the contract method 0xa9fcf76b.
//
// Solidity: function setIntArray(bytes32 key, int256[] value) returns()
func (_DataSore *DataSoreTransactor) SetIntArray(opts *bind.TransactOpts, key [32]byte, value []*big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setIntArray", key, value)
}

// SetIntArray is a paid mutator transaction binding the contract method 0xa9fcf76b.
//
// Solidity: function setIntArray(bytes32 key, int256[] value) returns()
func (_DataSore *DataSoreSession) SetIntArray(key [32]byte, value []*big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetIntArray(&_DataSore.TransactOpts, key, value)
}

// SetIntArray is a paid mutator transaction binding the contract method 0xa9fcf76b.
//
// Solidity: function setIntArray(bytes32 key, int256[] value) returns()
func (_DataSore *DataSoreTransactorSession) SetIntArray(key [32]byte, value []*big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetIntArray(&_DataSore.TransactOpts, key, value)
}

// SetString is a paid mutator transaction binding the contract method 0x6e899550.
//
// Solidity: function setString(bytes32 key, string value) returns(string)
func (_DataSore *DataSoreTransactor) SetString(opts *bind.TransactOpts, key [32]byte, value string) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setString", key, value)
}

// SetString is a paid mutator transaction binding the contract method 0x6e899550.
//
// Solidity: function setString(bytes32 key, string value) returns(string)
func (_DataSore *DataSoreSession) SetString(key [32]byte, value string) (*types.Transaction, error) {
	return _DataSore.Contract.SetString(&_DataSore.TransactOpts, key, value)
}

// SetString is a paid mutator transaction binding the contract method 0x6e899550.
//
// Solidity: function setString(bytes32 key, string value) returns(string)
func (_DataSore *DataSoreTransactorSession) SetString(key [32]byte, value string) (*types.Transaction, error) {
	return _DataSore.Contract.SetString(&_DataSore.TransactOpts, key, value)
}

// SetStringArray is a paid mutator transaction binding the contract method 0x88021a72.
//
// Solidity: function setStringArray(bytes32 key, string[] value) returns()
func (_DataSore *DataSoreTransactor) SetStringArray(opts *bind.TransactOpts, key [32]byte, value []string) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setStringArray", key, value)
}

// SetStringArray is a paid mutator transaction binding the contract method 0x88021a72.
//
// Solidity: function setStringArray(bytes32 key, string[] value) returns()
func (_DataSore *DataSoreSession) SetStringArray(key [32]byte, value []string) (*types.Transaction, error) {
	return _DataSore.Contract.SetStringArray(&_DataSore.TransactOpts, key, value)
}

// SetStringArray is a paid mutator transaction binding the contract method 0x88021a72.
//
// Solidity: function setStringArray(bytes32 key, string[] value) returns()
func (_DataSore *DataSoreTransactorSession) SetStringArray(key [32]byte, value []string) (*types.Transaction, error) {
	return _DataSore.Contract.SetStringArray(&_DataSore.TransactOpts, key, value)
}

// SetUint is a paid mutator transaction binding the contract method 0xe2a4853a.
//
// Solidity: function setUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactor) SetUint(opts *bind.TransactOpts, key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setUint", key, value)
}

// SetUint is a paid mutator transaction binding the contract method 0xe2a4853a.
//
// Solidity: function setUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreSession) SetUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetUint(&_DataSore.TransactOpts, key, value)
}

// SetUint is a paid mutator transaction binding the contract method 0xe2a4853a.
//
// Solidity: function setUint(bytes32 key, uint256 value) returns(uint256)
func (_DataSore *DataSoreTransactorSession) SetUint(key [32]byte, value *big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetUint(&_DataSore.TransactOpts, key, value)
}

// SetUintArray is a paid mutator transaction binding the contract method 0x5eb07dbd.
//
// Solidity: function setUintArray(bytes32 key, uint256[] value) returns()
func (_DataSore *DataSoreTransactor) SetUintArray(opts *bind.TransactOpts, key [32]byte, value []*big.Int) (*types.Transaction, error) {
	return _DataSore.contract.Transact(opts, "setUintArray", key, value)
}

// SetUintArray is a paid mutator transaction binding the contract method 0x5eb07dbd.
//
// Solidity: function setUintArray(bytes32 key, uint256[] value) returns()
func (_DataSore *DataSoreSession) SetUintArray(key [32]byte, value []*big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetUintArray(&_DataSore.TransactOpts, key, value)
}

// SetUintArray is a paid mutator transaction binding the contract method 0x5eb07dbd.
//
// Solidity: function setUintArray(bytes32 key, uint256[] value) returns()
func (_DataSore *DataSoreTransactorSession) SetUintArray(key [32]byte, value []*big.Int) (*types.Transaction, error) {
	return _DataSore.Contract.SetUintArray(&_DataSore.TransactOpts, key, value)
}
