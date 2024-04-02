// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package mantis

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

// PoolOneTapHelper is an auto generated low-level Go binding around an user-defined struct.
type PoolOneTapHelper struct {
	WithdrawAmount   *big.Int
	WithdrawFees     *big.Int
	DepositLpAmount  *big.Int
	DepositFees      *big.Int
	FromTreasuryFees *big.Int
	ToTreasuryFees   *big.Int
	FromAsset        *big.Int
	FromLiability    *big.Int
	ToAsset          *big.Int
	ToLiability      *big.Int
}

// MantisPoolMetaData contains all meta data concerning the MantisPool contract.
var MantisPoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"lpToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_feed\",\"type\":\"address\"}],\"name\":\"AddLP\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"baseFee\",\"type\":\"uint256\"}],\"name\":\"BaseFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"autoStake\",\"type\":\"bool\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"lpRatio\",\"type\":\"uint256\"}],\"name\":\"LPRatioUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromLpAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toLpAmount\",\"type\":\"uint256\"}],\"name\":\"OneTapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"RemoveLP\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"risk\",\"type\":\"uint256\"}],\"name\":\"RiskUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"otherToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"otherAmount\",\"type\":\"uint256\"}],\"name\":\"WithdrawOther\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_lpToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_feed\",\"type\":\"address\"}],\"name\":\"addLP\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromLp\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toLp\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"name\":\"checkRiskProfile\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"autoStake\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILP\",\"name\":\"lpToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isOneTap\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"asset\",\"type\":\"uint256\"}],\"name\":\"getDepositAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryFees\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"getLP\",\"outputs\":[{\"internalType\":\"contractILP\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNetLiquidityRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILP\",\"name\":\"fromLp\",\"type\":\"address\"},{\"internalType\":\"contractILP\",\"name\":\"toLp\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"}],\"name\":\"getOneTapAmount\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"withdrawAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"withdrawFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositLpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromTreasuryFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toTreasuryFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromAsset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromLiability\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toAsset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toLiability\",\"type\":\"uint256\"}],\"internalType\":\"structPool.OneTapHelper\",\"name\":\"helper\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILP\",\"name\":\"fromLp\",\"type\":\"address\"},{\"internalType\":\"contractILP\",\"name\":\"toLp\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isOneTap\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"fromAsset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromLiability\",\"type\":\"uint256\"}],\"name\":\"getSwapAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILP\",\"name\":\"lpToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isOneTap\",\"type\":\"bool\"}],\"name\":\"getWithdrawAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryFees\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILP\",\"name\":\"lpToken\",\"type\":\"address\"},{\"internalType\":\"contractILP\",\"name\":\"otherLpToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"}],\"name\":\"getWithdrawAmountOtherToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"otherAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lpFees\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_masterMantis\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_treasury\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_poolHelper\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"lpList\",\"outputs\":[{\"internalType\":\"contractILP\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"masterMantis\",\"outputs\":[{\"internalType\":\"contractIMasterMantis\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"autoWithdraw\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"autoStake\",\"type\":\"bool\"}],\"name\":\"oneTap\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"withdrawAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"withdrawFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositLpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromTreasuryFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toTreasuryFees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromAsset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromLiability\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toAsset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toLiability\",\"type\":\"uint256\"}],\"internalType\":\"structPool.OneTapHelper\",\"name\":\"helper\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"priceFeeds\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"removeLP\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"riskProfile\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_baseFee\",\"type\":\"uint256\"}],\"name\":\"setBaseFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_feed\",\"type\":\"address\"}],\"name\":\"setLPFeed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_lpRatio\",\"type\":\"uint256\"}],\"name\":\"setLpRatio\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_masterMantis\",\"type\":\"address\"}],\"name\":\"setMasterMantis\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_poolHelper\",\"type\":\"address\"}],\"name\":\"setPoolHelper\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_risk\",\"type\":\"uint256\"}],\"name\":\"setRiskProfile\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_slippageA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_slippageN\",\"type\":\"uint256\"}],\"name\":\"setSlippageParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_swapAllowed\",\"type\":\"bool\"}],\"name\":\"setSwapAllowed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_treasury\",\"type\":\"address\"}],\"name\":\"setTreasury\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slippageA\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slippageK\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slippageN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapAllowed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"tokenLPs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"tokenOraclePrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"treasury\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"otherToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"withdrawOther\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MantisPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use MantisPoolMetaData.ABI instead.
var MantisPoolABI = MantisPoolMetaData.ABI

// MantisPool is an auto generated Go binding around an Ethereum contract.
type MantisPool struct {
	MantisPoolCaller     // Read-only binding to the contract
	MantisPoolTransactor // Write-only binding to the contract
	MantisPoolFilterer   // Log filterer for contract events
}

// MantisPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type MantisPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MantisPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MantisPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MantisPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MantisPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MantisPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MantisPoolSession struct {
	Contract     *MantisPool       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MantisPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MantisPoolCallerSession struct {
	Contract *MantisPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// MantisPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MantisPoolTransactorSession struct {
	Contract     *MantisPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// MantisPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type MantisPoolRaw struct {
	Contract *MantisPool // Generic contract binding to access the raw methods on
}

// MantisPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MantisPoolCallerRaw struct {
	Contract *MantisPoolCaller // Generic read-only contract binding to access the raw methods on
}

// MantisPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MantisPoolTransactorRaw struct {
	Contract *MantisPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMantisPool creates a new instance of MantisPool, bound to a specific deployed contract.
func NewMantisPool(address common.Address, backend bind.ContractBackend) (*MantisPool, error) {
	contract, err := bindMantisPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MantisPool{MantisPoolCaller: MantisPoolCaller{contract: contract}, MantisPoolTransactor: MantisPoolTransactor{contract: contract}, MantisPoolFilterer: MantisPoolFilterer{contract: contract}}, nil
}

// NewMantisPoolCaller creates a new read-only instance of MantisPool, bound to a specific deployed contract.
func NewMantisPoolCaller(address common.Address, caller bind.ContractCaller) (*MantisPoolCaller, error) {
	contract, err := bindMantisPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MantisPoolCaller{contract: contract}, nil
}

// NewMantisPoolTransactor creates a new write-only instance of MantisPool, bound to a specific deployed contract.
func NewMantisPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*MantisPoolTransactor, error) {
	contract, err := bindMantisPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MantisPoolTransactor{contract: contract}, nil
}

// NewMantisPoolFilterer creates a new log filterer instance of MantisPool, bound to a specific deployed contract.
func NewMantisPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*MantisPoolFilterer, error) {
	contract, err := bindMantisPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MantisPoolFilterer{contract: contract}, nil
}

// bindMantisPool binds a generic wrapper to an already deployed contract.
func bindMantisPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MantisPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MantisPool *MantisPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MantisPool.Contract.MantisPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MantisPool *MantisPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisPool.Contract.MantisPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MantisPool *MantisPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MantisPool.Contract.MantisPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MantisPool *MantisPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MantisPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MantisPool *MantisPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MantisPool *MantisPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MantisPool.Contract.contract.Transact(opts, method, params...)
}

// BaseFee is a free data retrieval call binding the contract method 0x6ef25c3a.
//
// Solidity: function baseFee() view returns(uint256)
func (_MantisPool *MantisPoolCaller) BaseFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "baseFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BaseFee is a free data retrieval call binding the contract method 0x6ef25c3a.
//
// Solidity: function baseFee() view returns(uint256)
func (_MantisPool *MantisPoolSession) BaseFee() (*big.Int, error) {
	return _MantisPool.Contract.BaseFee(&_MantisPool.CallOpts)
}

// BaseFee is a free data retrieval call binding the contract method 0x6ef25c3a.
//
// Solidity: function baseFee() view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) BaseFee() (*big.Int, error) {
	return _MantisPool.Contract.BaseFee(&_MantisPool.CallOpts)
}

// CheckRiskProfile is a free data retrieval call binding the contract method 0xc831d699.
//
// Solidity: function checkRiskProfile(address fromLp, address toLp, uint256 toAmount) view returns(bool)
func (_MantisPool *MantisPoolCaller) CheckRiskProfile(opts *bind.CallOpts, fromLp common.Address, toLp common.Address, toAmount *big.Int) (bool, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "checkRiskProfile", fromLp, toLp, toAmount)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CheckRiskProfile is a free data retrieval call binding the contract method 0xc831d699.
//
// Solidity: function checkRiskProfile(address fromLp, address toLp, uint256 toAmount) view returns(bool)
func (_MantisPool *MantisPoolSession) CheckRiskProfile(fromLp common.Address, toLp common.Address, toAmount *big.Int) (bool, error) {
	return _MantisPool.Contract.CheckRiskProfile(&_MantisPool.CallOpts, fromLp, toLp, toAmount)
}

// CheckRiskProfile is a free data retrieval call binding the contract method 0xc831d699.
//
// Solidity: function checkRiskProfile(address fromLp, address toLp, uint256 toAmount) view returns(bool)
func (_MantisPool *MantisPoolCallerSession) CheckRiskProfile(fromLp common.Address, toLp common.Address, toAmount *big.Int) (bool, error) {
	return _MantisPool.Contract.CheckRiskProfile(&_MantisPool.CallOpts, fromLp, toLp, toAmount)
}

// GetDepositAmount is a free data retrieval call binding the contract method 0x64eaedf0.
//
// Solidity: function getDepositAmount(address lpToken, uint256 amount, bool isOneTap, uint256 asset) view returns(uint256 lpAmount, uint256 fees, uint256 treasuryFees)
func (_MantisPool *MantisPoolCaller) GetDepositAmount(opts *bind.CallOpts, lpToken common.Address, amount *big.Int, isOneTap bool, asset *big.Int) (struct {
	LpAmount     *big.Int
	Fees         *big.Int
	TreasuryFees *big.Int
}, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getDepositAmount", lpToken, amount, isOneTap, asset)

	outstruct := new(struct {
		LpAmount     *big.Int
		Fees         *big.Int
		TreasuryFees *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LpAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fees = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TreasuryFees = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetDepositAmount is a free data retrieval call binding the contract method 0x64eaedf0.
//
// Solidity: function getDepositAmount(address lpToken, uint256 amount, bool isOneTap, uint256 asset) view returns(uint256 lpAmount, uint256 fees, uint256 treasuryFees)
func (_MantisPool *MantisPoolSession) GetDepositAmount(lpToken common.Address, amount *big.Int, isOneTap bool, asset *big.Int) (struct {
	LpAmount     *big.Int
	Fees         *big.Int
	TreasuryFees *big.Int
}, error) {
	return _MantisPool.Contract.GetDepositAmount(&_MantisPool.CallOpts, lpToken, amount, isOneTap, asset)
}

// GetDepositAmount is a free data retrieval call binding the contract method 0x64eaedf0.
//
// Solidity: function getDepositAmount(address lpToken, uint256 amount, bool isOneTap, uint256 asset) view returns(uint256 lpAmount, uint256 fees, uint256 treasuryFees)
func (_MantisPool *MantisPoolCallerSession) GetDepositAmount(lpToken common.Address, amount *big.Int, isOneTap bool, asset *big.Int) (struct {
	LpAmount     *big.Int
	Fees         *big.Int
	TreasuryFees *big.Int
}, error) {
	return _MantisPool.Contract.GetDepositAmount(&_MantisPool.CallOpts, lpToken, amount, isOneTap, asset)
}

// GetLP is a free data retrieval call binding the contract method 0xe02ae09f.
//
// Solidity: function getLP(address _token) view returns(address)
func (_MantisPool *MantisPoolCaller) GetLP(opts *bind.CallOpts, _token common.Address) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getLP", _token)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetLP is a free data retrieval call binding the contract method 0xe02ae09f.
//
// Solidity: function getLP(address _token) view returns(address)
func (_MantisPool *MantisPoolSession) GetLP(_token common.Address) (common.Address, error) {
	return _MantisPool.Contract.GetLP(&_MantisPool.CallOpts, _token)
}

// GetLP is a free data retrieval call binding the contract method 0xe02ae09f.
//
// Solidity: function getLP(address _token) view returns(address)
func (_MantisPool *MantisPoolCallerSession) GetLP(_token common.Address) (common.Address, error) {
	return _MantisPool.Contract.GetLP(&_MantisPool.CallOpts, _token)
}

// GetNetLiquidityRatio is a free data retrieval call binding the contract method 0x78c60bc8.
//
// Solidity: function getNetLiquidityRatio() view returns(uint256)
func (_MantisPool *MantisPoolCaller) GetNetLiquidityRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getNetLiquidityRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNetLiquidityRatio is a free data retrieval call binding the contract method 0x78c60bc8.
//
// Solidity: function getNetLiquidityRatio() view returns(uint256)
func (_MantisPool *MantisPoolSession) GetNetLiquidityRatio() (*big.Int, error) {
	return _MantisPool.Contract.GetNetLiquidityRatio(&_MantisPool.CallOpts)
}

// GetNetLiquidityRatio is a free data retrieval call binding the contract method 0x78c60bc8.
//
// Solidity: function getNetLiquidityRatio() view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) GetNetLiquidityRatio() (*big.Int, error) {
	return _MantisPool.Contract.GetNetLiquidityRatio(&_MantisPool.CallOpts)
}

// GetOneTapAmount is a free data retrieval call binding the contract method 0x634f47b2.
//
// Solidity: function getOneTapAmount(address fromLp, address toLp, uint256 lpAmount) view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) helper)
func (_MantisPool *MantisPoolCaller) GetOneTapAmount(opts *bind.CallOpts, fromLp common.Address, toLp common.Address, lpAmount *big.Int) (PoolOneTapHelper, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getOneTapAmount", fromLp, toLp, lpAmount)

	if err != nil {
		return *new(PoolOneTapHelper), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolOneTapHelper)).(*PoolOneTapHelper)

	return out0, err

}

// GetOneTapAmount is a free data retrieval call binding the contract method 0x634f47b2.
//
// Solidity: function getOneTapAmount(address fromLp, address toLp, uint256 lpAmount) view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) helper)
func (_MantisPool *MantisPoolSession) GetOneTapAmount(fromLp common.Address, toLp common.Address, lpAmount *big.Int) (PoolOneTapHelper, error) {
	return _MantisPool.Contract.GetOneTapAmount(&_MantisPool.CallOpts, fromLp, toLp, lpAmount)
}

// GetOneTapAmount is a free data retrieval call binding the contract method 0x634f47b2.
//
// Solidity: function getOneTapAmount(address fromLp, address toLp, uint256 lpAmount) view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) helper)
func (_MantisPool *MantisPoolCallerSession) GetOneTapAmount(fromLp common.Address, toLp common.Address, lpAmount *big.Int) (PoolOneTapHelper, error) {
	return _MantisPool.Contract.GetOneTapAmount(&_MantisPool.CallOpts, fromLp, toLp, lpAmount)
}

// GetSwapAmount is a free data retrieval call binding the contract method 0x54a2c780.
//
// Solidity: function getSwapAmount(address fromLp, address toLp, uint256 amount, bool isOneTap, uint256 fromAsset, uint256 fromLiability) view returns(uint256 toAmount, uint256 feeAmount, uint256 treasuryFees, uint256 lpAmount)
func (_MantisPool *MantisPoolCaller) GetSwapAmount(opts *bind.CallOpts, fromLp common.Address, toLp common.Address, amount *big.Int, isOneTap bool, fromAsset *big.Int, fromLiability *big.Int) (struct {
	ToAmount     *big.Int
	FeeAmount    *big.Int
	TreasuryFees *big.Int
	LpAmount     *big.Int
}, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getSwapAmount", fromLp, toLp, amount, isOneTap, fromAsset, fromLiability)

	outstruct := new(struct {
		ToAmount     *big.Int
		FeeAmount    *big.Int
		TreasuryFees *big.Int
		LpAmount     *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ToAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TreasuryFees = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.LpAmount = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSwapAmount is a free data retrieval call binding the contract method 0x54a2c780.
//
// Solidity: function getSwapAmount(address fromLp, address toLp, uint256 amount, bool isOneTap, uint256 fromAsset, uint256 fromLiability) view returns(uint256 toAmount, uint256 feeAmount, uint256 treasuryFees, uint256 lpAmount)
func (_MantisPool *MantisPoolSession) GetSwapAmount(fromLp common.Address, toLp common.Address, amount *big.Int, isOneTap bool, fromAsset *big.Int, fromLiability *big.Int) (struct {
	ToAmount     *big.Int
	FeeAmount    *big.Int
	TreasuryFees *big.Int
	LpAmount     *big.Int
}, error) {
	return _MantisPool.Contract.GetSwapAmount(&_MantisPool.CallOpts, fromLp, toLp, amount, isOneTap, fromAsset, fromLiability)
}

// GetSwapAmount is a free data retrieval call binding the contract method 0x54a2c780.
//
// Solidity: function getSwapAmount(address fromLp, address toLp, uint256 amount, bool isOneTap, uint256 fromAsset, uint256 fromLiability) view returns(uint256 toAmount, uint256 feeAmount, uint256 treasuryFees, uint256 lpAmount)
func (_MantisPool *MantisPoolCallerSession) GetSwapAmount(fromLp common.Address, toLp common.Address, amount *big.Int, isOneTap bool, fromAsset *big.Int, fromLiability *big.Int) (struct {
	ToAmount     *big.Int
	FeeAmount    *big.Int
	TreasuryFees *big.Int
	LpAmount     *big.Int
}, error) {
	return _MantisPool.Contract.GetSwapAmount(&_MantisPool.CallOpts, fromLp, toLp, amount, isOneTap, fromAsset, fromLiability)
}

// GetWithdrawAmount is a free data retrieval call binding the contract method 0xb45d007c.
//
// Solidity: function getWithdrawAmount(address lpToken, uint256 lpAmount, bool isOneTap) view returns(uint256 amount, uint256 fees, uint256 treasuryFees)
func (_MantisPool *MantisPoolCaller) GetWithdrawAmount(opts *bind.CallOpts, lpToken common.Address, lpAmount *big.Int, isOneTap bool) (struct {
	Amount       *big.Int
	Fees         *big.Int
	TreasuryFees *big.Int
}, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getWithdrawAmount", lpToken, lpAmount, isOneTap)

	outstruct := new(struct {
		Amount       *big.Int
		Fees         *big.Int
		TreasuryFees *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fees = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TreasuryFees = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetWithdrawAmount is a free data retrieval call binding the contract method 0xb45d007c.
//
// Solidity: function getWithdrawAmount(address lpToken, uint256 lpAmount, bool isOneTap) view returns(uint256 amount, uint256 fees, uint256 treasuryFees)
func (_MantisPool *MantisPoolSession) GetWithdrawAmount(lpToken common.Address, lpAmount *big.Int, isOneTap bool) (struct {
	Amount       *big.Int
	Fees         *big.Int
	TreasuryFees *big.Int
}, error) {
	return _MantisPool.Contract.GetWithdrawAmount(&_MantisPool.CallOpts, lpToken, lpAmount, isOneTap)
}

// GetWithdrawAmount is a free data retrieval call binding the contract method 0xb45d007c.
//
// Solidity: function getWithdrawAmount(address lpToken, uint256 lpAmount, bool isOneTap) view returns(uint256 amount, uint256 fees, uint256 treasuryFees)
func (_MantisPool *MantisPoolCallerSession) GetWithdrawAmount(lpToken common.Address, lpAmount *big.Int, isOneTap bool) (struct {
	Amount       *big.Int
	Fees         *big.Int
	TreasuryFees *big.Int
}, error) {
	return _MantisPool.Contract.GetWithdrawAmount(&_MantisPool.CallOpts, lpToken, lpAmount, isOneTap)
}

// GetWithdrawAmountOtherToken is a free data retrieval call binding the contract method 0x672babd2.
//
// Solidity: function getWithdrawAmountOtherToken(address lpToken, address otherLpToken, uint256 lpAmount) view returns(uint256 amount, uint256 otherAmount, uint256 treasuryFees, uint256 lpFees)
func (_MantisPool *MantisPoolCaller) GetWithdrawAmountOtherToken(opts *bind.CallOpts, lpToken common.Address, otherLpToken common.Address, lpAmount *big.Int) (struct {
	Amount       *big.Int
	OtherAmount  *big.Int
	TreasuryFees *big.Int
	LpFees       *big.Int
}, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "getWithdrawAmountOtherToken", lpToken, otherLpToken, lpAmount)

	outstruct := new(struct {
		Amount       *big.Int
		OtherAmount  *big.Int
		TreasuryFees *big.Int
		LpFees       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.OtherAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TreasuryFees = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.LpFees = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetWithdrawAmountOtherToken is a free data retrieval call binding the contract method 0x672babd2.
//
// Solidity: function getWithdrawAmountOtherToken(address lpToken, address otherLpToken, uint256 lpAmount) view returns(uint256 amount, uint256 otherAmount, uint256 treasuryFees, uint256 lpFees)
func (_MantisPool *MantisPoolSession) GetWithdrawAmountOtherToken(lpToken common.Address, otherLpToken common.Address, lpAmount *big.Int) (struct {
	Amount       *big.Int
	OtherAmount  *big.Int
	TreasuryFees *big.Int
	LpFees       *big.Int
}, error) {
	return _MantisPool.Contract.GetWithdrawAmountOtherToken(&_MantisPool.CallOpts, lpToken, otherLpToken, lpAmount)
}

// GetWithdrawAmountOtherToken is a free data retrieval call binding the contract method 0x672babd2.
//
// Solidity: function getWithdrawAmountOtherToken(address lpToken, address otherLpToken, uint256 lpAmount) view returns(uint256 amount, uint256 otherAmount, uint256 treasuryFees, uint256 lpFees)
func (_MantisPool *MantisPoolCallerSession) GetWithdrawAmountOtherToken(lpToken common.Address, otherLpToken common.Address, lpAmount *big.Int) (struct {
	Amount       *big.Int
	OtherAmount  *big.Int
	TreasuryFees *big.Int
	LpFees       *big.Int
}, error) {
	return _MantisPool.Contract.GetWithdrawAmountOtherToken(&_MantisPool.CallOpts, lpToken, otherLpToken, lpAmount)
}

// LpList is a free data retrieval call binding the contract method 0x021249ee.
//
// Solidity: function lpList(uint256 ) view returns(address)
func (_MantisPool *MantisPoolCaller) LpList(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "lpList", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LpList is a free data retrieval call binding the contract method 0x021249ee.
//
// Solidity: function lpList(uint256 ) view returns(address)
func (_MantisPool *MantisPoolSession) LpList(arg0 *big.Int) (common.Address, error) {
	return _MantisPool.Contract.LpList(&_MantisPool.CallOpts, arg0)
}

// LpList is a free data retrieval call binding the contract method 0x021249ee.
//
// Solidity: function lpList(uint256 ) view returns(address)
func (_MantisPool *MantisPoolCallerSession) LpList(arg0 *big.Int) (common.Address, error) {
	return _MantisPool.Contract.LpList(&_MantisPool.CallOpts, arg0)
}

// LpRatio is a free data retrieval call binding the contract method 0xf70b6f8c.
//
// Solidity: function lpRatio() view returns(uint256)
func (_MantisPool *MantisPoolCaller) LpRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "lpRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LpRatio is a free data retrieval call binding the contract method 0xf70b6f8c.
//
// Solidity: function lpRatio() view returns(uint256)
func (_MantisPool *MantisPoolSession) LpRatio() (*big.Int, error) {
	return _MantisPool.Contract.LpRatio(&_MantisPool.CallOpts)
}

// LpRatio is a free data retrieval call binding the contract method 0xf70b6f8c.
//
// Solidity: function lpRatio() view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) LpRatio() (*big.Int, error) {
	return _MantisPool.Contract.LpRatio(&_MantisPool.CallOpts)
}

// MasterMantis is a free data retrieval call binding the contract method 0x29c6634f.
//
// Solidity: function masterMantis() view returns(address)
func (_MantisPool *MantisPoolCaller) MasterMantis(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "masterMantis")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MasterMantis is a free data retrieval call binding the contract method 0x29c6634f.
//
// Solidity: function masterMantis() view returns(address)
func (_MantisPool *MantisPoolSession) MasterMantis() (common.Address, error) {
	return _MantisPool.Contract.MasterMantis(&_MantisPool.CallOpts)
}

// MasterMantis is a free data retrieval call binding the contract method 0x29c6634f.
//
// Solidity: function masterMantis() view returns(address)
func (_MantisPool *MantisPoolCallerSession) MasterMantis() (common.Address, error) {
	return _MantisPool.Contract.MasterMantis(&_MantisPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MantisPool *MantisPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MantisPool *MantisPoolSession) Owner() (common.Address, error) {
	return _MantisPool.Contract.Owner(&_MantisPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MantisPool *MantisPoolCallerSession) Owner() (common.Address, error) {
	return _MantisPool.Contract.Owner(&_MantisPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_MantisPool *MantisPoolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_MantisPool *MantisPoolSession) Paused() (bool, error) {
	return _MantisPool.Contract.Paused(&_MantisPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_MantisPool *MantisPoolCallerSession) Paused() (bool, error) {
	return _MantisPool.Contract.Paused(&_MantisPool.CallOpts)
}

// PriceFeeds is a free data retrieval call binding the contract method 0x9dcb511a.
//
// Solidity: function priceFeeds(address ) view returns(address)
func (_MantisPool *MantisPoolCaller) PriceFeeds(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "priceFeeds", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PriceFeeds is a free data retrieval call binding the contract method 0x9dcb511a.
//
// Solidity: function priceFeeds(address ) view returns(address)
func (_MantisPool *MantisPoolSession) PriceFeeds(arg0 common.Address) (common.Address, error) {
	return _MantisPool.Contract.PriceFeeds(&_MantisPool.CallOpts, arg0)
}

// PriceFeeds is a free data retrieval call binding the contract method 0x9dcb511a.
//
// Solidity: function priceFeeds(address ) view returns(address)
func (_MantisPool *MantisPoolCallerSession) PriceFeeds(arg0 common.Address) (common.Address, error) {
	return _MantisPool.Contract.PriceFeeds(&_MantisPool.CallOpts, arg0)
}

// RiskProfile is a free data retrieval call binding the contract method 0x4c3e1172.
//
// Solidity: function riskProfile(address ) view returns(uint256)
func (_MantisPool *MantisPoolCaller) RiskProfile(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "riskProfile", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RiskProfile is a free data retrieval call binding the contract method 0x4c3e1172.
//
// Solidity: function riskProfile(address ) view returns(uint256)
func (_MantisPool *MantisPoolSession) RiskProfile(arg0 common.Address) (*big.Int, error) {
	return _MantisPool.Contract.RiskProfile(&_MantisPool.CallOpts, arg0)
}

// RiskProfile is a free data retrieval call binding the contract method 0x4c3e1172.
//
// Solidity: function riskProfile(address ) view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) RiskProfile(arg0 common.Address) (*big.Int, error) {
	return _MantisPool.Contract.RiskProfile(&_MantisPool.CallOpts, arg0)
}

// SlippageA is a free data retrieval call binding the contract method 0x28a4ff55.
//
// Solidity: function slippageA() view returns(uint256)
func (_MantisPool *MantisPoolCaller) SlippageA(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "slippageA")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SlippageA is a free data retrieval call binding the contract method 0x28a4ff55.
//
// Solidity: function slippageA() view returns(uint256)
func (_MantisPool *MantisPoolSession) SlippageA() (*big.Int, error) {
	return _MantisPool.Contract.SlippageA(&_MantisPool.CallOpts)
}

// SlippageA is a free data retrieval call binding the contract method 0x28a4ff55.
//
// Solidity: function slippageA() view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) SlippageA() (*big.Int, error) {
	return _MantisPool.Contract.SlippageA(&_MantisPool.CallOpts)
}

// SlippageK is a free data retrieval call binding the contract method 0xc9825791.
//
// Solidity: function slippageK() view returns(uint256)
func (_MantisPool *MantisPoolCaller) SlippageK(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "slippageK")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SlippageK is a free data retrieval call binding the contract method 0xc9825791.
//
// Solidity: function slippageK() view returns(uint256)
func (_MantisPool *MantisPoolSession) SlippageK() (*big.Int, error) {
	return _MantisPool.Contract.SlippageK(&_MantisPool.CallOpts)
}

// SlippageK is a free data retrieval call binding the contract method 0xc9825791.
//
// Solidity: function slippageK() view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) SlippageK() (*big.Int, error) {
	return _MantisPool.Contract.SlippageK(&_MantisPool.CallOpts)
}

// SlippageN is a free data retrieval call binding the contract method 0xaf7ba895.
//
// Solidity: function slippageN() view returns(uint256)
func (_MantisPool *MantisPoolCaller) SlippageN(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "slippageN")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SlippageN is a free data retrieval call binding the contract method 0xaf7ba895.
//
// Solidity: function slippageN() view returns(uint256)
func (_MantisPool *MantisPoolSession) SlippageN() (*big.Int, error) {
	return _MantisPool.Contract.SlippageN(&_MantisPool.CallOpts)
}

// SlippageN is a free data retrieval call binding the contract method 0xaf7ba895.
//
// Solidity: function slippageN() view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) SlippageN() (*big.Int, error) {
	return _MantisPool.Contract.SlippageN(&_MantisPool.CallOpts)
}

// SwapAllowed is a free data retrieval call binding the contract method 0x172869c4.
//
// Solidity: function swapAllowed() view returns(bool)
func (_MantisPool *MantisPoolCaller) SwapAllowed(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "swapAllowed")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SwapAllowed is a free data retrieval call binding the contract method 0x172869c4.
//
// Solidity: function swapAllowed() view returns(bool)
func (_MantisPool *MantisPoolSession) SwapAllowed() (bool, error) {
	return _MantisPool.Contract.SwapAllowed(&_MantisPool.CallOpts)
}

// SwapAllowed is a free data retrieval call binding the contract method 0x172869c4.
//
// Solidity: function swapAllowed() view returns(bool)
func (_MantisPool *MantisPoolCallerSession) SwapAllowed() (bool, error) {
	return _MantisPool.Contract.SwapAllowed(&_MantisPool.CallOpts)
}

// TokenLPs is a free data retrieval call binding the contract method 0xfdd24bf4.
//
// Solidity: function tokenLPs(address ) view returns(address)
func (_MantisPool *MantisPoolCaller) TokenLPs(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "tokenLPs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenLPs is a free data retrieval call binding the contract method 0xfdd24bf4.
//
// Solidity: function tokenLPs(address ) view returns(address)
func (_MantisPool *MantisPoolSession) TokenLPs(arg0 common.Address) (common.Address, error) {
	return _MantisPool.Contract.TokenLPs(&_MantisPool.CallOpts, arg0)
}

// TokenLPs is a free data retrieval call binding the contract method 0xfdd24bf4.
//
// Solidity: function tokenLPs(address ) view returns(address)
func (_MantisPool *MantisPoolCallerSession) TokenLPs(arg0 common.Address) (common.Address, error) {
	return _MantisPool.Contract.TokenLPs(&_MantisPool.CallOpts, arg0)
}

// TokenOraclePrice is a free data retrieval call binding the contract method 0x1f984919.
//
// Solidity: function tokenOraclePrice(address _address) view returns(uint256)
func (_MantisPool *MantisPoolCaller) TokenOraclePrice(opts *bind.CallOpts, _address common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "tokenOraclePrice", _address)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenOraclePrice is a free data retrieval call binding the contract method 0x1f984919.
//
// Solidity: function tokenOraclePrice(address _address) view returns(uint256)
func (_MantisPool *MantisPoolSession) TokenOraclePrice(_address common.Address) (*big.Int, error) {
	return _MantisPool.Contract.TokenOraclePrice(&_MantisPool.CallOpts, _address)
}

// TokenOraclePrice is a free data retrieval call binding the contract method 0x1f984919.
//
// Solidity: function tokenOraclePrice(address _address) view returns(uint256)
func (_MantisPool *MantisPoolCallerSession) TokenOraclePrice(_address common.Address) (*big.Int, error) {
	return _MantisPool.Contract.TokenOraclePrice(&_MantisPool.CallOpts, _address)
}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_MantisPool *MantisPoolCaller) Treasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisPool.contract.Call(opts, &out, "treasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_MantisPool *MantisPoolSession) Treasury() (common.Address, error) {
	return _MantisPool.Contract.Treasury(&_MantisPool.CallOpts)
}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_MantisPool *MantisPoolCallerSession) Treasury() (common.Address, error) {
	return _MantisPool.Contract.Treasury(&_MantisPool.CallOpts)
}

// AddLP is a paid mutator transaction binding the contract method 0x3f2f4880.
//
// Solidity: function addLP(address _token, address _lpToken, address _feed) returns()
func (_MantisPool *MantisPoolTransactor) AddLP(opts *bind.TransactOpts, _token common.Address, _lpToken common.Address, _feed common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "addLP", _token, _lpToken, _feed)
}

// AddLP is a paid mutator transaction binding the contract method 0x3f2f4880.
//
// Solidity: function addLP(address _token, address _lpToken, address _feed) returns()
func (_MantisPool *MantisPoolSession) AddLP(_token common.Address, _lpToken common.Address, _feed common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.AddLP(&_MantisPool.TransactOpts, _token, _lpToken, _feed)
}

// AddLP is a paid mutator transaction binding the contract method 0x3f2f4880.
//
// Solidity: function addLP(address _token, address _lpToken, address _feed) returns()
func (_MantisPool *MantisPoolTransactorSession) AddLP(_token common.Address, _lpToken common.Address, _feed common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.AddLP(&_MantisPool.TransactOpts, _token, _lpToken, _feed)
}

// Deposit is a paid mutator transaction binding the contract method 0xb33e5dd0.
//
// Solidity: function deposit(address token, address recipient, uint256 amount, bool autoStake, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactor) Deposit(opts *bind.TransactOpts, token common.Address, recipient common.Address, amount *big.Int, autoStake bool, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "deposit", token, recipient, amount, autoStake, deadline)
}

// Deposit is a paid mutator transaction binding the contract method 0xb33e5dd0.
//
// Solidity: function deposit(address token, address recipient, uint256 amount, bool autoStake, uint256 deadline) returns()
func (_MantisPool *MantisPoolSession) Deposit(token common.Address, recipient common.Address, amount *big.Int, autoStake bool, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.Deposit(&_MantisPool.TransactOpts, token, recipient, amount, autoStake, deadline)
}

// Deposit is a paid mutator transaction binding the contract method 0xb33e5dd0.
//
// Solidity: function deposit(address token, address recipient, uint256 amount, bool autoStake, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactorSession) Deposit(token common.Address, recipient common.Address, amount *big.Int, autoStake bool, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.Deposit(&_MantisPool.TransactOpts, token, recipient, amount, autoStake, deadline)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _masterMantis, address _treasury, address _poolHelper) returns()
func (_MantisPool *MantisPoolTransactor) Initialize(opts *bind.TransactOpts, _masterMantis common.Address, _treasury common.Address, _poolHelper common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "initialize", _masterMantis, _treasury, _poolHelper)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _masterMantis, address _treasury, address _poolHelper) returns()
func (_MantisPool *MantisPoolSession) Initialize(_masterMantis common.Address, _treasury common.Address, _poolHelper common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.Initialize(&_MantisPool.TransactOpts, _masterMantis, _treasury, _poolHelper)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _masterMantis, address _treasury, address _poolHelper) returns()
func (_MantisPool *MantisPoolTransactorSession) Initialize(_masterMantis common.Address, _treasury common.Address, _poolHelper common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.Initialize(&_MantisPool.TransactOpts, _masterMantis, _treasury, _poolHelper)
}

// OneTap is a paid mutator transaction binding the contract method 0xf438e0ba.
//
// Solidity: function oneTap(address from, address to, address recipient, uint256 lpAmount, uint256 minAmount, bool autoWithdraw, bool autoStake) returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) helper)
func (_MantisPool *MantisPoolTransactor) OneTap(opts *bind.TransactOpts, from common.Address, to common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, autoWithdraw bool, autoStake bool) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "oneTap", from, to, recipient, lpAmount, minAmount, autoWithdraw, autoStake)
}

// OneTap is a paid mutator transaction binding the contract method 0xf438e0ba.
//
// Solidity: function oneTap(address from, address to, address recipient, uint256 lpAmount, uint256 minAmount, bool autoWithdraw, bool autoStake) returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) helper)
func (_MantisPool *MantisPoolSession) OneTap(from common.Address, to common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, autoWithdraw bool, autoStake bool) (*types.Transaction, error) {
	return _MantisPool.Contract.OneTap(&_MantisPool.TransactOpts, from, to, recipient, lpAmount, minAmount, autoWithdraw, autoStake)
}

// OneTap is a paid mutator transaction binding the contract method 0xf438e0ba.
//
// Solidity: function oneTap(address from, address to, address recipient, uint256 lpAmount, uint256 minAmount, bool autoWithdraw, bool autoStake) returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) helper)
func (_MantisPool *MantisPoolTransactorSession) OneTap(from common.Address, to common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, autoWithdraw bool, autoStake bool) (*types.Transaction, error) {
	return _MantisPool.Contract.OneTap(&_MantisPool.TransactOpts, from, to, recipient, lpAmount, minAmount, autoWithdraw, autoStake)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_MantisPool *MantisPoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_MantisPool *MantisPoolSession) Pause() (*types.Transaction, error) {
	return _MantisPool.Contract.Pause(&_MantisPool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_MantisPool *MantisPoolTransactorSession) Pause() (*types.Transaction, error) {
	return _MantisPool.Contract.Pause(&_MantisPool.TransactOpts)
}

// RemoveLP is a paid mutator transaction binding the contract method 0x7946261b.
//
// Solidity: function removeLP(address _token, uint256 index) returns()
func (_MantisPool *MantisPoolTransactor) RemoveLP(opts *bind.TransactOpts, _token common.Address, index *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "removeLP", _token, index)
}

// RemoveLP is a paid mutator transaction binding the contract method 0x7946261b.
//
// Solidity: function removeLP(address _token, uint256 index) returns()
func (_MantisPool *MantisPoolSession) RemoveLP(_token common.Address, index *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.RemoveLP(&_MantisPool.TransactOpts, _token, index)
}

// RemoveLP is a paid mutator transaction binding the contract method 0x7946261b.
//
// Solidity: function removeLP(address _token, uint256 index) returns()
func (_MantisPool *MantisPoolTransactorSession) RemoveLP(_token common.Address, index *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.RemoveLP(&_MantisPool.TransactOpts, _token, index)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MantisPool *MantisPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MantisPool *MantisPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _MantisPool.Contract.RenounceOwnership(&_MantisPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MantisPool *MantisPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _MantisPool.Contract.RenounceOwnership(&_MantisPool.TransactOpts)
}

// SetBaseFee is a paid mutator transaction binding the contract method 0x46860698.
//
// Solidity: function setBaseFee(uint256 _baseFee) returns()
func (_MantisPool *MantisPoolTransactor) SetBaseFee(opts *bind.TransactOpts, _baseFee *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setBaseFee", _baseFee)
}

// SetBaseFee is a paid mutator transaction binding the contract method 0x46860698.
//
// Solidity: function setBaseFee(uint256 _baseFee) returns()
func (_MantisPool *MantisPoolSession) SetBaseFee(_baseFee *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetBaseFee(&_MantisPool.TransactOpts, _baseFee)
}

// SetBaseFee is a paid mutator transaction binding the contract method 0x46860698.
//
// Solidity: function setBaseFee(uint256 _baseFee) returns()
func (_MantisPool *MantisPoolTransactorSession) SetBaseFee(_baseFee *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetBaseFee(&_MantisPool.TransactOpts, _baseFee)
}

// SetLPFeed is a paid mutator transaction binding the contract method 0xe5962ee3.
//
// Solidity: function setLPFeed(address _token, address _feed) returns()
func (_MantisPool *MantisPoolTransactor) SetLPFeed(opts *bind.TransactOpts, _token common.Address, _feed common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setLPFeed", _token, _feed)
}

// SetLPFeed is a paid mutator transaction binding the contract method 0xe5962ee3.
//
// Solidity: function setLPFeed(address _token, address _feed) returns()
func (_MantisPool *MantisPoolSession) SetLPFeed(_token common.Address, _feed common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetLPFeed(&_MantisPool.TransactOpts, _token, _feed)
}

// SetLPFeed is a paid mutator transaction binding the contract method 0xe5962ee3.
//
// Solidity: function setLPFeed(address _token, address _feed) returns()
func (_MantisPool *MantisPoolTransactorSession) SetLPFeed(_token common.Address, _feed common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetLPFeed(&_MantisPool.TransactOpts, _token, _feed)
}

// SetLpRatio is a paid mutator transaction binding the contract method 0xa611ae20.
//
// Solidity: function setLpRatio(uint256 _lpRatio) returns()
func (_MantisPool *MantisPoolTransactor) SetLpRatio(opts *bind.TransactOpts, _lpRatio *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setLpRatio", _lpRatio)
}

// SetLpRatio is a paid mutator transaction binding the contract method 0xa611ae20.
//
// Solidity: function setLpRatio(uint256 _lpRatio) returns()
func (_MantisPool *MantisPoolSession) SetLpRatio(_lpRatio *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetLpRatio(&_MantisPool.TransactOpts, _lpRatio)
}

// SetLpRatio is a paid mutator transaction binding the contract method 0xa611ae20.
//
// Solidity: function setLpRatio(uint256 _lpRatio) returns()
func (_MantisPool *MantisPoolTransactorSession) SetLpRatio(_lpRatio *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetLpRatio(&_MantisPool.TransactOpts, _lpRatio)
}

// SetMasterMantis is a paid mutator transaction binding the contract method 0x919249c1.
//
// Solidity: function setMasterMantis(address _masterMantis) returns()
func (_MantisPool *MantisPoolTransactor) SetMasterMantis(opts *bind.TransactOpts, _masterMantis common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setMasterMantis", _masterMantis)
}

// SetMasterMantis is a paid mutator transaction binding the contract method 0x919249c1.
//
// Solidity: function setMasterMantis(address _masterMantis) returns()
func (_MantisPool *MantisPoolSession) SetMasterMantis(_masterMantis common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetMasterMantis(&_MantisPool.TransactOpts, _masterMantis)
}

// SetMasterMantis is a paid mutator transaction binding the contract method 0x919249c1.
//
// Solidity: function setMasterMantis(address _masterMantis) returns()
func (_MantisPool *MantisPoolTransactorSession) SetMasterMantis(_masterMantis common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetMasterMantis(&_MantisPool.TransactOpts, _masterMantis)
}

// SetPoolHelper is a paid mutator transaction binding the contract method 0x2cd35475.
//
// Solidity: function setPoolHelper(address _poolHelper) returns()
func (_MantisPool *MantisPoolTransactor) SetPoolHelper(opts *bind.TransactOpts, _poolHelper common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setPoolHelper", _poolHelper)
}

// SetPoolHelper is a paid mutator transaction binding the contract method 0x2cd35475.
//
// Solidity: function setPoolHelper(address _poolHelper) returns()
func (_MantisPool *MantisPoolSession) SetPoolHelper(_poolHelper common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetPoolHelper(&_MantisPool.TransactOpts, _poolHelper)
}

// SetPoolHelper is a paid mutator transaction binding the contract method 0x2cd35475.
//
// Solidity: function setPoolHelper(address _poolHelper) returns()
func (_MantisPool *MantisPoolTransactorSession) SetPoolHelper(_poolHelper common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetPoolHelper(&_MantisPool.TransactOpts, _poolHelper)
}

// SetRiskProfile is a paid mutator transaction binding the contract method 0xbd314470.
//
// Solidity: function setRiskProfile(address _token, uint256 _risk) returns()
func (_MantisPool *MantisPoolTransactor) SetRiskProfile(opts *bind.TransactOpts, _token common.Address, _risk *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setRiskProfile", _token, _risk)
}

// SetRiskProfile is a paid mutator transaction binding the contract method 0xbd314470.
//
// Solidity: function setRiskProfile(address _token, uint256 _risk) returns()
func (_MantisPool *MantisPoolSession) SetRiskProfile(_token common.Address, _risk *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetRiskProfile(&_MantisPool.TransactOpts, _token, _risk)
}

// SetRiskProfile is a paid mutator transaction binding the contract method 0xbd314470.
//
// Solidity: function setRiskProfile(address _token, uint256 _risk) returns()
func (_MantisPool *MantisPoolTransactorSession) SetRiskProfile(_token common.Address, _risk *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetRiskProfile(&_MantisPool.TransactOpts, _token, _risk)
}

// SetSlippageParams is a paid mutator transaction binding the contract method 0x69c37af2.
//
// Solidity: function setSlippageParams(uint256 _slippageA, uint256 _slippageN) returns()
func (_MantisPool *MantisPoolTransactor) SetSlippageParams(opts *bind.TransactOpts, _slippageA *big.Int, _slippageN *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setSlippageParams", _slippageA, _slippageN)
}

// SetSlippageParams is a paid mutator transaction binding the contract method 0x69c37af2.
//
// Solidity: function setSlippageParams(uint256 _slippageA, uint256 _slippageN) returns()
func (_MantisPool *MantisPoolSession) SetSlippageParams(_slippageA *big.Int, _slippageN *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetSlippageParams(&_MantisPool.TransactOpts, _slippageA, _slippageN)
}

// SetSlippageParams is a paid mutator transaction binding the contract method 0x69c37af2.
//
// Solidity: function setSlippageParams(uint256 _slippageA, uint256 _slippageN) returns()
func (_MantisPool *MantisPoolTransactorSession) SetSlippageParams(_slippageA *big.Int, _slippageN *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.SetSlippageParams(&_MantisPool.TransactOpts, _slippageA, _slippageN)
}

// SetSwapAllowed is a paid mutator transaction binding the contract method 0xd3f829ed.
//
// Solidity: function setSwapAllowed(bool _swapAllowed) returns()
func (_MantisPool *MantisPoolTransactor) SetSwapAllowed(opts *bind.TransactOpts, _swapAllowed bool) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setSwapAllowed", _swapAllowed)
}

// SetSwapAllowed is a paid mutator transaction binding the contract method 0xd3f829ed.
//
// Solidity: function setSwapAllowed(bool _swapAllowed) returns()
func (_MantisPool *MantisPoolSession) SetSwapAllowed(_swapAllowed bool) (*types.Transaction, error) {
	return _MantisPool.Contract.SetSwapAllowed(&_MantisPool.TransactOpts, _swapAllowed)
}

// SetSwapAllowed is a paid mutator transaction binding the contract method 0xd3f829ed.
//
// Solidity: function setSwapAllowed(bool _swapAllowed) returns()
func (_MantisPool *MantisPoolTransactorSession) SetSwapAllowed(_swapAllowed bool) (*types.Transaction, error) {
	return _MantisPool.Contract.SetSwapAllowed(&_MantisPool.TransactOpts, _swapAllowed)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address _treasury) returns()
func (_MantisPool *MantisPoolTransactor) SetTreasury(opts *bind.TransactOpts, _treasury common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "setTreasury", _treasury)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address _treasury) returns()
func (_MantisPool *MantisPoolSession) SetTreasury(_treasury common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetTreasury(&_MantisPool.TransactOpts, _treasury)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address _treasury) returns()
func (_MantisPool *MantisPoolTransactorSession) SetTreasury(_treasury common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.SetTreasury(&_MantisPool.TransactOpts, _treasury)
}

// Swap is a paid mutator transaction binding the contract method 0x75ce8b83.
//
// Solidity: function swap(address from, address to, address recipient, uint256 amount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactor) Swap(opts *bind.TransactOpts, from common.Address, to common.Address, recipient common.Address, amount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "swap", from, to, recipient, amount, minAmount, deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x75ce8b83.
//
// Solidity: function swap(address from, address to, address recipient, uint256 amount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolSession) Swap(from common.Address, to common.Address, recipient common.Address, amount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.Swap(&_MantisPool.TransactOpts, from, to, recipient, amount, minAmount, deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x75ce8b83.
//
// Solidity: function swap(address from, address to, address recipient, uint256 amount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactorSession) Swap(from common.Address, to common.Address, recipient common.Address, amount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.Swap(&_MantisPool.TransactOpts, from, to, recipient, amount, minAmount, deadline)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MantisPool *MantisPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MantisPool *MantisPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.TransferOwnership(&_MantisPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MantisPool *MantisPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MantisPool.Contract.TransferOwnership(&_MantisPool.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_MantisPool *MantisPoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_MantisPool *MantisPoolSession) Unpause() (*types.Transaction, error) {
	return _MantisPool.Contract.Unpause(&_MantisPool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_MantisPool *MantisPoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _MantisPool.Contract.Unpause(&_MantisPool.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x76234759.
//
// Solidity: function withdraw(address token, address recipient, uint256 lpAmount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactor) Withdraw(opts *bind.TransactOpts, token common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "withdraw", token, recipient, lpAmount, minAmount, deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x76234759.
//
// Solidity: function withdraw(address token, address recipient, uint256 lpAmount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolSession) Withdraw(token common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.Withdraw(&_MantisPool.TransactOpts, token, recipient, lpAmount, minAmount, deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x76234759.
//
// Solidity: function withdraw(address token, address recipient, uint256 lpAmount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactorSession) Withdraw(token common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.Withdraw(&_MantisPool.TransactOpts, token, recipient, lpAmount, minAmount, deadline)
}

// WithdrawOther is a paid mutator transaction binding the contract method 0xd462d252.
//
// Solidity: function withdrawOther(address token, address otherToken, address recipient, uint256 lpAmount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactor) WithdrawOther(opts *bind.TransactOpts, token common.Address, otherToken common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.contract.Transact(opts, "withdrawOther", token, otherToken, recipient, lpAmount, minAmount, deadline)
}

// WithdrawOther is a paid mutator transaction binding the contract method 0xd462d252.
//
// Solidity: function withdrawOther(address token, address otherToken, address recipient, uint256 lpAmount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolSession) WithdrawOther(token common.Address, otherToken common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.WithdrawOther(&_MantisPool.TransactOpts, token, otherToken, recipient, lpAmount, minAmount, deadline)
}

// WithdrawOther is a paid mutator transaction binding the contract method 0xd462d252.
//
// Solidity: function withdrawOther(address token, address otherToken, address recipient, uint256 lpAmount, uint256 minAmount, uint256 deadline) returns()
func (_MantisPool *MantisPoolTransactorSession) WithdrawOther(token common.Address, otherToken common.Address, recipient common.Address, lpAmount *big.Int, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _MantisPool.Contract.WithdrawOther(&_MantisPool.TransactOpts, token, otherToken, recipient, lpAmount, minAmount, deadline)
}

// MantisPoolAddLPIterator is returned from FilterAddLP and is used to iterate over the raw logs and unpacked data for AddLP events raised by the MantisPool contract.
type MantisPoolAddLPIterator struct {
	Event *MantisPoolAddLP // Event containing the contract specifics and raw log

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
func (it *MantisPoolAddLPIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolAddLP)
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
		it.Event = new(MantisPoolAddLP)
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
func (it *MantisPoolAddLPIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolAddLPIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolAddLP represents a AddLP event raised by the MantisPool contract.
type MantisPoolAddLP struct {
	Token   common.Address
	LpToken common.Address
	Feed    common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAddLP is a free log retrieval operation binding the contract event 0xb9192ad040d92643b65b12d58879951a6c500f602087a428a4b1b622a08498f4.
//
// Solidity: event AddLP(address indexed token, address indexed lpToken, address indexed _feed)
func (_MantisPool *MantisPoolFilterer) FilterAddLP(opts *bind.FilterOpts, token []common.Address, lpToken []common.Address, _feed []common.Address) (*MantisPoolAddLPIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var lpTokenRule []interface{}
	for _, lpTokenItem := range lpToken {
		lpTokenRule = append(lpTokenRule, lpTokenItem)
	}
	var _feedRule []interface{}
	for _, _feedItem := range _feed {
		_feedRule = append(_feedRule, _feedItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "AddLP", tokenRule, lpTokenRule, _feedRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolAddLPIterator{contract: _MantisPool.contract, event: "AddLP", logs: logs, sub: sub}, nil
}

// WatchAddLP is a free log subscription operation binding the contract event 0xb9192ad040d92643b65b12d58879951a6c500f602087a428a4b1b622a08498f4.
//
// Solidity: event AddLP(address indexed token, address indexed lpToken, address indexed _feed)
func (_MantisPool *MantisPoolFilterer) WatchAddLP(opts *bind.WatchOpts, sink chan<- *MantisPoolAddLP, token []common.Address, lpToken []common.Address, _feed []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var lpTokenRule []interface{}
	for _, lpTokenItem := range lpToken {
		lpTokenRule = append(lpTokenRule, lpTokenItem)
	}
	var _feedRule []interface{}
	for _, _feedItem := range _feed {
		_feedRule = append(_feedRule, _feedItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "AddLP", tokenRule, lpTokenRule, _feedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolAddLP)
				if err := _MantisPool.contract.UnpackLog(event, "AddLP", log); err != nil {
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

// ParseAddLP is a log parse operation binding the contract event 0xb9192ad040d92643b65b12d58879951a6c500f602087a428a4b1b622a08498f4.
//
// Solidity: event AddLP(address indexed token, address indexed lpToken, address indexed _feed)
func (_MantisPool *MantisPoolFilterer) ParseAddLP(log types.Log) (*MantisPoolAddLP, error) {
	event := new(MantisPoolAddLP)
	if err := _MantisPool.contract.UnpackLog(event, "AddLP", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolBaseFeeUpdatedIterator is returned from FilterBaseFeeUpdated and is used to iterate over the raw logs and unpacked data for BaseFeeUpdated events raised by the MantisPool contract.
type MantisPoolBaseFeeUpdatedIterator struct {
	Event *MantisPoolBaseFeeUpdated // Event containing the contract specifics and raw log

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
func (it *MantisPoolBaseFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolBaseFeeUpdated)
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
		it.Event = new(MantisPoolBaseFeeUpdated)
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
func (it *MantisPoolBaseFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolBaseFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolBaseFeeUpdated represents a BaseFeeUpdated event raised by the MantisPool contract.
type MantisPoolBaseFeeUpdated struct {
	BaseFee *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterBaseFeeUpdated is a free log retrieval operation binding the contract event 0x803bee7e92bbc6ae7a1551f9f4ed3e31a8ea8df32e93332f41b0028f1091f9c3.
//
// Solidity: event BaseFeeUpdated(uint256 indexed baseFee)
func (_MantisPool *MantisPoolFilterer) FilterBaseFeeUpdated(opts *bind.FilterOpts, baseFee []*big.Int) (*MantisPoolBaseFeeUpdatedIterator, error) {

	var baseFeeRule []interface{}
	for _, baseFeeItem := range baseFee {
		baseFeeRule = append(baseFeeRule, baseFeeItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "BaseFeeUpdated", baseFeeRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolBaseFeeUpdatedIterator{contract: _MantisPool.contract, event: "BaseFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchBaseFeeUpdated is a free log subscription operation binding the contract event 0x803bee7e92bbc6ae7a1551f9f4ed3e31a8ea8df32e93332f41b0028f1091f9c3.
//
// Solidity: event BaseFeeUpdated(uint256 indexed baseFee)
func (_MantisPool *MantisPoolFilterer) WatchBaseFeeUpdated(opts *bind.WatchOpts, sink chan<- *MantisPoolBaseFeeUpdated, baseFee []*big.Int) (event.Subscription, error) {

	var baseFeeRule []interface{}
	for _, baseFeeItem := range baseFee {
		baseFeeRule = append(baseFeeRule, baseFeeItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "BaseFeeUpdated", baseFeeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolBaseFeeUpdated)
				if err := _MantisPool.contract.UnpackLog(event, "BaseFeeUpdated", log); err != nil {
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

// ParseBaseFeeUpdated is a log parse operation binding the contract event 0x803bee7e92bbc6ae7a1551f9f4ed3e31a8ea8df32e93332f41b0028f1091f9c3.
//
// Solidity: event BaseFeeUpdated(uint256 indexed baseFee)
func (_MantisPool *MantisPoolFilterer) ParseBaseFeeUpdated(log types.Log) (*MantisPoolBaseFeeUpdated, error) {
	event := new(MantisPoolBaseFeeUpdated)
	if err := _MantisPool.contract.UnpackLog(event, "BaseFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the MantisPool contract.
type MantisPoolDepositIterator struct {
	Event *MantisPoolDeposit // Event containing the contract specifics and raw log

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
func (it *MantisPoolDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolDeposit)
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
		it.Event = new(MantisPoolDeposit)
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
func (it *MantisPoolDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolDeposit represents a Deposit event raised by the MantisPool contract.
type MantisPoolDeposit struct {
	Caller    common.Address
	Receiver  common.Address
	Token     common.Address
	Amount    *big.Int
	LpAmount  *big.Int
	AutoStake bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0x971ee547d75474a5cde4443be743892dd2f75b78790a8ce73af7dccda9fe4c3a.
//
// Solidity: event Deposit(address indexed caller, address indexed receiver, address indexed token, uint256 amount, uint256 lpAmount, bool autoStake)
func (_MantisPool *MantisPoolFilterer) FilterDeposit(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, token []common.Address) (*MantisPoolDepositIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "Deposit", callerRule, receiverRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolDepositIterator{contract: _MantisPool.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0x971ee547d75474a5cde4443be743892dd2f75b78790a8ce73af7dccda9fe4c3a.
//
// Solidity: event Deposit(address indexed caller, address indexed receiver, address indexed token, uint256 amount, uint256 lpAmount, bool autoStake)
func (_MantisPool *MantisPoolFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *MantisPoolDeposit, caller []common.Address, receiver []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "Deposit", callerRule, receiverRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolDeposit)
				if err := _MantisPool.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0x971ee547d75474a5cde4443be743892dd2f75b78790a8ce73af7dccda9fe4c3a.
//
// Solidity: event Deposit(address indexed caller, address indexed receiver, address indexed token, uint256 amount, uint256 lpAmount, bool autoStake)
func (_MantisPool *MantisPoolFilterer) ParseDeposit(log types.Log) (*MantisPoolDeposit, error) {
	event := new(MantisPoolDeposit)
	if err := _MantisPool.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolLPRatioUpdatedIterator is returned from FilterLPRatioUpdated and is used to iterate over the raw logs and unpacked data for LPRatioUpdated events raised by the MantisPool contract.
type MantisPoolLPRatioUpdatedIterator struct {
	Event *MantisPoolLPRatioUpdated // Event containing the contract specifics and raw log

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
func (it *MantisPoolLPRatioUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolLPRatioUpdated)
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
		it.Event = new(MantisPoolLPRatioUpdated)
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
func (it *MantisPoolLPRatioUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolLPRatioUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolLPRatioUpdated represents a LPRatioUpdated event raised by the MantisPool contract.
type MantisPoolLPRatioUpdated struct {
	LpRatio *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLPRatioUpdated is a free log retrieval operation binding the contract event 0x975439c9d1bf287c28bcde10afbb6219d66a4a9f7542809cdd623cde536b0ab7.
//
// Solidity: event LPRatioUpdated(uint256 indexed lpRatio)
func (_MantisPool *MantisPoolFilterer) FilterLPRatioUpdated(opts *bind.FilterOpts, lpRatio []*big.Int) (*MantisPoolLPRatioUpdatedIterator, error) {

	var lpRatioRule []interface{}
	for _, lpRatioItem := range lpRatio {
		lpRatioRule = append(lpRatioRule, lpRatioItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "LPRatioUpdated", lpRatioRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolLPRatioUpdatedIterator{contract: _MantisPool.contract, event: "LPRatioUpdated", logs: logs, sub: sub}, nil
}

// WatchLPRatioUpdated is a free log subscription operation binding the contract event 0x975439c9d1bf287c28bcde10afbb6219d66a4a9f7542809cdd623cde536b0ab7.
//
// Solidity: event LPRatioUpdated(uint256 indexed lpRatio)
func (_MantisPool *MantisPoolFilterer) WatchLPRatioUpdated(opts *bind.WatchOpts, sink chan<- *MantisPoolLPRatioUpdated, lpRatio []*big.Int) (event.Subscription, error) {

	var lpRatioRule []interface{}
	for _, lpRatioItem := range lpRatio {
		lpRatioRule = append(lpRatioRule, lpRatioItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "LPRatioUpdated", lpRatioRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolLPRatioUpdated)
				if err := _MantisPool.contract.UnpackLog(event, "LPRatioUpdated", log); err != nil {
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

// ParseLPRatioUpdated is a log parse operation binding the contract event 0x975439c9d1bf287c28bcde10afbb6219d66a4a9f7542809cdd623cde536b0ab7.
//
// Solidity: event LPRatioUpdated(uint256 indexed lpRatio)
func (_MantisPool *MantisPoolFilterer) ParseLPRatioUpdated(log types.Log) (*MantisPoolLPRatioUpdated, error) {
	event := new(MantisPoolLPRatioUpdated)
	if err := _MantisPool.contract.UnpackLog(event, "LPRatioUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolOneTappedIterator is returned from FilterOneTapped and is used to iterate over the raw logs and unpacked data for OneTapped events raised by the MantisPool contract.
type MantisPoolOneTappedIterator struct {
	Event *MantisPoolOneTapped // Event containing the contract specifics and raw log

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
func (it *MantisPoolOneTappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolOneTapped)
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
		it.Event = new(MantisPoolOneTapped)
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
func (it *MantisPoolOneTappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolOneTappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolOneTapped represents a OneTapped event raised by the MantisPool contract.
type MantisPoolOneTapped struct {
	Caller       common.Address
	Receiver     common.Address
	From         common.Address
	To           common.Address
	FromLpAmount *big.Int
	ToLpAmount   *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOneTapped is a free log retrieval operation binding the contract event 0x234a6de548549c29c8a3572dbaad5e766648fbbc0ddb4b90571e3458e42fa44f.
//
// Solidity: event OneTapped(address indexed caller, address indexed receiver, address indexed from, address to, uint256 fromLpAmount, uint256 toLpAmount)
func (_MantisPool *MantisPoolFilterer) FilterOneTapped(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, from []common.Address) (*MantisPoolOneTappedIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "OneTapped", callerRule, receiverRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolOneTappedIterator{contract: _MantisPool.contract, event: "OneTapped", logs: logs, sub: sub}, nil
}

// WatchOneTapped is a free log subscription operation binding the contract event 0x234a6de548549c29c8a3572dbaad5e766648fbbc0ddb4b90571e3458e42fa44f.
//
// Solidity: event OneTapped(address indexed caller, address indexed receiver, address indexed from, address to, uint256 fromLpAmount, uint256 toLpAmount)
func (_MantisPool *MantisPoolFilterer) WatchOneTapped(opts *bind.WatchOpts, sink chan<- *MantisPoolOneTapped, caller []common.Address, receiver []common.Address, from []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "OneTapped", callerRule, receiverRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolOneTapped)
				if err := _MantisPool.contract.UnpackLog(event, "OneTapped", log); err != nil {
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

// ParseOneTapped is a log parse operation binding the contract event 0x234a6de548549c29c8a3572dbaad5e766648fbbc0ddb4b90571e3458e42fa44f.
//
// Solidity: event OneTapped(address indexed caller, address indexed receiver, address indexed from, address to, uint256 fromLpAmount, uint256 toLpAmount)
func (_MantisPool *MantisPoolFilterer) ParseOneTapped(log types.Log) (*MantisPoolOneTapped, error) {
	event := new(MantisPoolOneTapped)
	if err := _MantisPool.contract.UnpackLog(event, "OneTapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the MantisPool contract.
type MantisPoolOwnershipTransferredIterator struct {
	Event *MantisPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *MantisPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolOwnershipTransferred)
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
		it.Event = new(MantisPoolOwnershipTransferred)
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
func (it *MantisPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolOwnershipTransferred represents a OwnershipTransferred event raised by the MantisPool contract.
type MantisPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MantisPool *MantisPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MantisPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolOwnershipTransferredIterator{contract: _MantisPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MantisPool *MantisPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MantisPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolOwnershipTransferred)
				if err := _MantisPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MantisPool *MantisPoolFilterer) ParseOwnershipTransferred(log types.Log) (*MantisPoolOwnershipTransferred, error) {
	event := new(MantisPoolOwnershipTransferred)
	if err := _MantisPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the MantisPool contract.
type MantisPoolPausedIterator struct {
	Event *MantisPoolPaused // Event containing the contract specifics and raw log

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
func (it *MantisPoolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolPaused)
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
		it.Event = new(MantisPoolPaused)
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
func (it *MantisPoolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolPaused represents a Paused event raised by the MantisPool contract.
type MantisPoolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_MantisPool *MantisPoolFilterer) FilterPaused(opts *bind.FilterOpts) (*MantisPoolPausedIterator, error) {

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &MantisPoolPausedIterator{contract: _MantisPool.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_MantisPool *MantisPoolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *MantisPoolPaused) (event.Subscription, error) {

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolPaused)
				if err := _MantisPool.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_MantisPool *MantisPoolFilterer) ParsePaused(log types.Log) (*MantisPoolPaused, error) {
	event := new(MantisPoolPaused)
	if err := _MantisPool.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolRemoveLPIterator is returned from FilterRemoveLP and is used to iterate over the raw logs and unpacked data for RemoveLP events raised by the MantisPool contract.
type MantisPoolRemoveLPIterator struct {
	Event *MantisPoolRemoveLP // Event containing the contract specifics and raw log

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
func (it *MantisPoolRemoveLPIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolRemoveLP)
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
		it.Event = new(MantisPoolRemoveLP)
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
func (it *MantisPoolRemoveLPIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolRemoveLPIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolRemoveLP represents a RemoveLP event raised by the MantisPool contract.
type MantisPoolRemoveLP struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterRemoveLP is a free log retrieval operation binding the contract event 0x6f0997ee5359e936f5c9d5bebe9d14d40be46bb6c738d8198382f80d6b6598e6.
//
// Solidity: event RemoveLP(address indexed token)
func (_MantisPool *MantisPoolFilterer) FilterRemoveLP(opts *bind.FilterOpts, token []common.Address) (*MantisPoolRemoveLPIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "RemoveLP", tokenRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolRemoveLPIterator{contract: _MantisPool.contract, event: "RemoveLP", logs: logs, sub: sub}, nil
}

// WatchRemoveLP is a free log subscription operation binding the contract event 0x6f0997ee5359e936f5c9d5bebe9d14d40be46bb6c738d8198382f80d6b6598e6.
//
// Solidity: event RemoveLP(address indexed token)
func (_MantisPool *MantisPoolFilterer) WatchRemoveLP(opts *bind.WatchOpts, sink chan<- *MantisPoolRemoveLP, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "RemoveLP", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolRemoveLP)
				if err := _MantisPool.contract.UnpackLog(event, "RemoveLP", log); err != nil {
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

// ParseRemoveLP is a log parse operation binding the contract event 0x6f0997ee5359e936f5c9d5bebe9d14d40be46bb6c738d8198382f80d6b6598e6.
//
// Solidity: event RemoveLP(address indexed token)
func (_MantisPool *MantisPoolFilterer) ParseRemoveLP(log types.Log) (*MantisPoolRemoveLP, error) {
	event := new(MantisPoolRemoveLP)
	if err := _MantisPool.contract.UnpackLog(event, "RemoveLP", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolRiskUpdatedIterator is returned from FilterRiskUpdated and is used to iterate over the raw logs and unpacked data for RiskUpdated events raised by the MantisPool contract.
type MantisPoolRiskUpdatedIterator struct {
	Event *MantisPoolRiskUpdated // Event containing the contract specifics and raw log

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
func (it *MantisPoolRiskUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolRiskUpdated)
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
		it.Event = new(MantisPoolRiskUpdated)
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
func (it *MantisPoolRiskUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolRiskUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolRiskUpdated represents a RiskUpdated event raised by the MantisPool contract.
type MantisPoolRiskUpdated struct {
	Token common.Address
	Risk  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterRiskUpdated is a free log retrieval operation binding the contract event 0x9f5d6a67bac61956fc1cf4fc594b6257bfc7deb6e139dfde00da396c8b6366db.
//
// Solidity: event RiskUpdated(address indexed token, uint256 risk)
func (_MantisPool *MantisPoolFilterer) FilterRiskUpdated(opts *bind.FilterOpts, token []common.Address) (*MantisPoolRiskUpdatedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "RiskUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolRiskUpdatedIterator{contract: _MantisPool.contract, event: "RiskUpdated", logs: logs, sub: sub}, nil
}

// WatchRiskUpdated is a free log subscription operation binding the contract event 0x9f5d6a67bac61956fc1cf4fc594b6257bfc7deb6e139dfde00da396c8b6366db.
//
// Solidity: event RiskUpdated(address indexed token, uint256 risk)
func (_MantisPool *MantisPoolFilterer) WatchRiskUpdated(opts *bind.WatchOpts, sink chan<- *MantisPoolRiskUpdated, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "RiskUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolRiskUpdated)
				if err := _MantisPool.contract.UnpackLog(event, "RiskUpdated", log); err != nil {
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

// ParseRiskUpdated is a log parse operation binding the contract event 0x9f5d6a67bac61956fc1cf4fc594b6257bfc7deb6e139dfde00da396c8b6366db.
//
// Solidity: event RiskUpdated(address indexed token, uint256 risk)
func (_MantisPool *MantisPoolFilterer) ParseRiskUpdated(log types.Log) (*MantisPoolRiskUpdated, error) {
	event := new(MantisPoolRiskUpdated)
	if err := _MantisPool.contract.UnpackLog(event, "RiskUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the MantisPool contract.
type MantisPoolSwapIterator struct {
	Event *MantisPoolSwap // Event containing the contract specifics and raw log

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
func (it *MantisPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolSwap)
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
		it.Event = new(MantisPoolSwap)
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
func (it *MantisPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolSwap represents a Swap event raised by the MantisPool contract.
type MantisPoolSwap struct {
	Caller     common.Address
	Receiver   common.Address
	From       common.Address
	FromAmount *big.Int
	To         common.Address
	ToAmount   *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x6ac6c02c73a1841cb185dff1fe5282ff4499ce709efd387f7fc6de10a5124320.
//
// Solidity: event Swap(address indexed caller, address indexed receiver, address indexed from, uint256 fromAmount, address to, uint256 toAmount)
func (_MantisPool *MantisPoolFilterer) FilterSwap(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, from []common.Address) (*MantisPoolSwapIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "Swap", callerRule, receiverRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolSwapIterator{contract: _MantisPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x6ac6c02c73a1841cb185dff1fe5282ff4499ce709efd387f7fc6de10a5124320.
//
// Solidity: event Swap(address indexed caller, address indexed receiver, address indexed from, uint256 fromAmount, address to, uint256 toAmount)
func (_MantisPool *MantisPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *MantisPoolSwap, caller []common.Address, receiver []common.Address, from []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "Swap", callerRule, receiverRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolSwap)
				if err := _MantisPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x6ac6c02c73a1841cb185dff1fe5282ff4499ce709efd387f7fc6de10a5124320.
//
// Solidity: event Swap(address indexed caller, address indexed receiver, address indexed from, uint256 fromAmount, address to, uint256 toAmount)
func (_MantisPool *MantisPoolFilterer) ParseSwap(log types.Log) (*MantisPoolSwap, error) {
	event := new(MantisPoolSwap)
	if err := _MantisPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the MantisPool contract.
type MantisPoolUnpausedIterator struct {
	Event *MantisPoolUnpaused // Event containing the contract specifics and raw log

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
func (it *MantisPoolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolUnpaused)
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
		it.Event = new(MantisPoolUnpaused)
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
func (it *MantisPoolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolUnpaused represents a Unpaused event raised by the MantisPool contract.
type MantisPoolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_MantisPool *MantisPoolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*MantisPoolUnpausedIterator, error) {

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &MantisPoolUnpausedIterator{contract: _MantisPool.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_MantisPool *MantisPoolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *MantisPoolUnpaused) (event.Subscription, error) {

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolUnpaused)
				if err := _MantisPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_MantisPool *MantisPoolFilterer) ParseUnpaused(log types.Log) (*MantisPoolUnpaused, error) {
	event := new(MantisPoolUnpaused)
	if err := _MantisPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the MantisPool contract.
type MantisPoolWithdrawIterator struct {
	Event *MantisPoolWithdraw // Event containing the contract specifics and raw log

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
func (it *MantisPoolWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolWithdraw)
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
		it.Event = new(MantisPoolWithdraw)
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
func (it *MantisPoolWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolWithdraw represents a Withdraw event raised by the MantisPool contract.
type MantisPoolWithdraw struct {
	Caller   common.Address
	Receiver common.Address
	Token    common.Address
	LpAmount *big.Int
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed caller, address indexed receiver, address indexed token, uint256 lpAmount, uint256 amount)
func (_MantisPool *MantisPoolFilterer) FilterWithdraw(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, token []common.Address) (*MantisPoolWithdrawIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "Withdraw", callerRule, receiverRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolWithdrawIterator{contract: _MantisPool.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed caller, address indexed receiver, address indexed token, uint256 lpAmount, uint256 amount)
func (_MantisPool *MantisPoolFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *MantisPoolWithdraw, caller []common.Address, receiver []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "Withdraw", callerRule, receiverRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolWithdraw)
				if err := _MantisPool.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed caller, address indexed receiver, address indexed token, uint256 lpAmount, uint256 amount)
func (_MantisPool *MantisPoolFilterer) ParseWithdraw(log types.Log) (*MantisPoolWithdraw, error) {
	event := new(MantisPoolWithdraw)
	if err := _MantisPool.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisPoolWithdrawOtherIterator is returned from FilterWithdrawOther and is used to iterate over the raw logs and unpacked data for WithdrawOther events raised by the MantisPool contract.
type MantisPoolWithdrawOtherIterator struct {
	Event *MantisPoolWithdrawOther // Event containing the contract specifics and raw log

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
func (it *MantisPoolWithdrawOtherIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisPoolWithdrawOther)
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
		it.Event = new(MantisPoolWithdrawOther)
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
func (it *MantisPoolWithdrawOtherIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisPoolWithdrawOtherIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisPoolWithdrawOther represents a WithdrawOther event raised by the MantisPool contract.
type MantisPoolWithdrawOther struct {
	Caller      common.Address
	Receiver    common.Address
	Token       common.Address
	OtherToken  common.Address
	LpAmount    *big.Int
	OtherAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWithdrawOther is a free log retrieval operation binding the contract event 0x5c5c45a608f981a38a0d0b945814b870e2432d0c2499e97418febafc426dcfd4.
//
// Solidity: event WithdrawOther(address indexed caller, address indexed receiver, address indexed token, address otherToken, uint256 lpAmount, uint256 otherAmount)
func (_MantisPool *MantisPoolFilterer) FilterWithdrawOther(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, token []common.Address) (*MantisPoolWithdrawOtherIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.FilterLogs(opts, "WithdrawOther", callerRule, receiverRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &MantisPoolWithdrawOtherIterator{contract: _MantisPool.contract, event: "WithdrawOther", logs: logs, sub: sub}, nil
}

// WatchWithdrawOther is a free log subscription operation binding the contract event 0x5c5c45a608f981a38a0d0b945814b870e2432d0c2499e97418febafc426dcfd4.
//
// Solidity: event WithdrawOther(address indexed caller, address indexed receiver, address indexed token, address otherToken, uint256 lpAmount, uint256 otherAmount)
func (_MantisPool *MantisPoolFilterer) WatchWithdrawOther(opts *bind.WatchOpts, sink chan<- *MantisPoolWithdrawOther, caller []common.Address, receiver []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MantisPool.contract.WatchLogs(opts, "WithdrawOther", callerRule, receiverRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisPoolWithdrawOther)
				if err := _MantisPool.contract.UnpackLog(event, "WithdrawOther", log); err != nil {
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

// ParseWithdrawOther is a log parse operation binding the contract event 0x5c5c45a608f981a38a0d0b945814b870e2432d0c2499e97418febafc426dcfd4.
//
// Solidity: event WithdrawOther(address indexed caller, address indexed receiver, address indexed token, address otherToken, uint256 lpAmount, uint256 otherAmount)
func (_MantisPool *MantisPoolFilterer) ParseWithdrawOther(log types.Log) (*MantisPoolWithdrawOther, error) {
	event := new(MantisPoolWithdrawOther)
	if err := _MantisPool.contract.UnpackLog(event, "WithdrawOther", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
