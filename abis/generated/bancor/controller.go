// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bancor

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

// Order is an auto generated low-level Go binding around an user-defined struct.
type Order struct {
	Y *big.Int
	Z *big.Int
	A uint64
	B uint64
}

// Pair is an auto generated low-level Go binding around an user-defined struct.
type Pair struct {
	Id     *big.Int
	Tokens [2]common.Address
}

// Strategy is an auto generated low-level Go binding around an user-defined struct.
type Strategy struct {
	Id     *big.Int
	Owner  common.Address
	Tokens [2]common.Address
	Orders [2]Order
}

// TradeAction is an auto generated low-level Go binding around an user-defined struct.
type TradeAction struct {
	StrategyId *big.Int
	Amount     *big.Int
}

// BancorCarbonControllerMetaData contains all meta data concerning the BancorCarbonController contract.
var BancorCarbonControllerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVoucher\",\"name\":\"initVoucher\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"proxy\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessDenied\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BalanceMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DeadlineExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GreaterThanMaxInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IdenticalAddresses\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientCapacity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientNativeTokenReceived\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidIndices\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTradeActionAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTradeActionStrategyId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LowerThanMinReturn\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NativeAmountMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrderDisabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OutDated\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Overflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PairAlreadyExists\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PairDoesNotExist\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnknownDelegator\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnnecessaryNativeTokenReceived\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroValue\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"FeesWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint128\",\"name\":\"pairId\",\"type\":\"uint128\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"prevFeePPM\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"newFeePPM\",\"type\":\"uint32\"}],\"name\":\"PairTradingFeePPMUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structOrder\",\"name\":\"order0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structOrder\",\"name\":\"order1\",\"type\":\"tuple\"}],\"name\":\"StrategyCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structOrder\",\"name\":\"order0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structOrder\",\"name\":\"order1\",\"type\":\"tuple\"}],\"name\":\"StrategyDeleted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structOrder\",\"name\":\"order0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structOrder\",\"name\":\"order1\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"reason\",\"type\":\"uint8\"}],\"name\":\"StrategyUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"sourceToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Token\",\"name\":\"targetToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"sourceAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"tradingFeeAmount\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"byTargetAmount\",\"type\":\"bool\"}],\"name\":\"TokensTraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"prevFeePPM\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"newFeePPM\",\"type\":\"uint32\"}],\"name\":\"TradingFeePPMUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"accumulatedFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"sourceToken\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"targetToken\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"strategyId\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"internalType\":\"structTradeAction[]\",\"name\":\"tradeActions\",\"type\":\"tuple[]\"}],\"name\":\"calculateTradeSourceAmount\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"sourceToken\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"targetToken\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"strategyId\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"internalType\":\"structTradeAction[]\",\"name\":\"tradeActions\",\"type\":\"tuple[]\"}],\"name\":\"calculateTradeTargetAmount\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"controllerType\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"createPair\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"id\",\"type\":\"uint128\"},{\"internalType\":\"Token[2]\",\"name\":\"tokens\",\"type\":\"address[2]\"}],\"internalType\":\"structPair\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"internalType\":\"structOrder[2]\",\"name\":\"orders\",\"type\":\"tuple[2]\"}],\"name\":\"createStrategy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"strategyId\",\"type\":\"uint256\"}],\"name\":\"deleteStrategy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"pair\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"id\",\"type\":\"uint128\"},{\"internalType\":\"Token[2]\",\"name\":\"tokens\",\"type\":\"address[2]\"}],\"internalType\":\"structPair\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"pairTradingFeePPM\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pairs\",\"outputs\":[{\"internalType\":\"Token[2][]\",\"name\":\"\",\"type\":\"address[2][]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"postUpgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"roleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"roleEmergencyStopper\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"roleFeesManager\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"newPairTradingFeePPM\",\"type\":\"uint32\"}],\"name\":\"setPairTradingFeePPM\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"newTradingFeePPM\",\"type\":\"uint32\"}],\"name\":\"setTradingFeePPM\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endIndex\",\"type\":\"uint256\"}],\"name\":\"strategiesByPair\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"Token[2]\",\"name\":\"tokens\",\"type\":\"address[2]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"internalType\":\"structOrder[2]\",\"name\":\"orders\",\"type\":\"tuple[2]\"}],\"internalType\":\"structStrategy[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"strategiesByPairCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"strategy\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"Token[2]\",\"name\":\"tokens\",\"type\":\"address[2]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"internalType\":\"structOrder[2]\",\"name\":\"orders\",\"type\":\"tuple[2]\"}],\"internalType\":\"structStrategy\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"sourceToken\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"targetToken\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"strategyId\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"internalType\":\"structTradeAction[]\",\"name\":\"tradeActions\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"minReturn\",\"type\":\"uint128\"}],\"name\":\"tradeBySourceAmount\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"sourceToken\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"targetToken\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"strategyId\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"}],\"internalType\":\"structTradeAction[]\",\"name\":\"tradeActions\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"maxInput\",\"type\":\"uint128\"}],\"name\":\"tradeByTargetAmount\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tradingFeePPM\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"strategyId\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"internalType\":\"structOrder[2]\",\"name\":\"currentOrders\",\"type\":\"tuple[2]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"y\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"z\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"A\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"B\",\"type\":\"uint64\"}],\"internalType\":\"structOrder[2]\",\"name\":\"newOrders\",\"type\":\"tuple[2]\"}],\"name\":\"updateStrategy\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"withdrawFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BancorCarbonControllerABI is the input ABI used to generate the binding from.
// Deprecated: Use BancorCarbonControllerMetaData.ABI instead.
var BancorCarbonControllerABI = BancorCarbonControllerMetaData.ABI

// BancorCarbonController is an auto generated Go binding around an Ethereum contract.
type BancorCarbonController struct {
	BancorCarbonControllerCaller     // Read-only binding to the contract
	BancorCarbonControllerTransactor // Write-only binding to the contract
	BancorCarbonControllerFilterer   // Log filterer for contract events
}

// BancorCarbonControllerCaller is an auto generated read-only Go binding around an Ethereum contract.
type BancorCarbonControllerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BancorCarbonControllerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BancorCarbonControllerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BancorCarbonControllerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BancorCarbonControllerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BancorCarbonControllerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BancorCarbonControllerSession struct {
	Contract     *BancorCarbonController // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// BancorCarbonControllerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BancorCarbonControllerCallerSession struct {
	Contract *BancorCarbonControllerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// BancorCarbonControllerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BancorCarbonControllerTransactorSession struct {
	Contract     *BancorCarbonControllerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// BancorCarbonControllerRaw is an auto generated low-level Go binding around an Ethereum contract.
type BancorCarbonControllerRaw struct {
	Contract *BancorCarbonController // Generic contract binding to access the raw methods on
}

// BancorCarbonControllerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BancorCarbonControllerCallerRaw struct {
	Contract *BancorCarbonControllerCaller // Generic read-only contract binding to access the raw methods on
}

// BancorCarbonControllerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BancorCarbonControllerTransactorRaw struct {
	Contract *BancorCarbonControllerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBancorCarbonController creates a new instance of BancorCarbonController, bound to a specific deployed contract.
func NewBancorCarbonController(address common.Address, backend bind.ContractBackend) (*BancorCarbonController, error) {
	contract, err := bindBancorCarbonController(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonController{BancorCarbonControllerCaller: BancorCarbonControllerCaller{contract: contract}, BancorCarbonControllerTransactor: BancorCarbonControllerTransactor{contract: contract}, BancorCarbonControllerFilterer: BancorCarbonControllerFilterer{contract: contract}}, nil
}

// NewBancorCarbonControllerCaller creates a new read-only instance of BancorCarbonController, bound to a specific deployed contract.
func NewBancorCarbonControllerCaller(address common.Address, caller bind.ContractCaller) (*BancorCarbonControllerCaller, error) {
	contract, err := bindBancorCarbonController(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerCaller{contract: contract}, nil
}

// NewBancorCarbonControllerTransactor creates a new write-only instance of BancorCarbonController, bound to a specific deployed contract.
func NewBancorCarbonControllerTransactor(address common.Address, transactor bind.ContractTransactor) (*BancorCarbonControllerTransactor, error) {
	contract, err := bindBancorCarbonController(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerTransactor{contract: contract}, nil
}

// NewBancorCarbonControllerFilterer creates a new log filterer instance of BancorCarbonController, bound to a specific deployed contract.
func NewBancorCarbonControllerFilterer(address common.Address, filterer bind.ContractFilterer) (*BancorCarbonControllerFilterer, error) {
	contract, err := bindBancorCarbonController(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerFilterer{contract: contract}, nil
}

// bindBancorCarbonController binds a generic wrapper to an already deployed contract.
func bindBancorCarbonController(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BancorCarbonControllerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BancorCarbonController *BancorCarbonControllerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BancorCarbonController.Contract.BancorCarbonControllerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BancorCarbonController *BancorCarbonControllerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.BancorCarbonControllerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BancorCarbonController *BancorCarbonControllerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.BancorCarbonControllerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BancorCarbonController *BancorCarbonControllerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BancorCarbonController.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BancorCarbonController *BancorCarbonControllerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BancorCarbonController *BancorCarbonControllerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _BancorCarbonController.Contract.DEFAULTADMINROLE(&_BancorCarbonController.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _BancorCarbonController.Contract.DEFAULTADMINROLE(&_BancorCarbonController.CallOpts)
}

// AccumulatedFees is a free data retrieval call binding the contract method 0xfcf66664.
//
// Solidity: function accumulatedFees(address token) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerCaller) AccumulatedFees(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "accumulatedFees", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccumulatedFees is a free data retrieval call binding the contract method 0xfcf66664.
//
// Solidity: function accumulatedFees(address token) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerSession) AccumulatedFees(token common.Address) (*big.Int, error) {
	return _BancorCarbonController.Contract.AccumulatedFees(&_BancorCarbonController.CallOpts, token)
}

// AccumulatedFees is a free data retrieval call binding the contract method 0xfcf66664.
//
// Solidity: function accumulatedFees(address token) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) AccumulatedFees(token common.Address) (*big.Int, error) {
	return _BancorCarbonController.Contract.AccumulatedFees(&_BancorCarbonController.CallOpts, token)
}

// CalculateTradeSourceAmount is a free data retrieval call binding the contract method 0xf2bda26d.
//
// Solidity: function calculateTradeSourceAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions) view returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerCaller) CalculateTradeSourceAmount(opts *bind.CallOpts, sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction) (*big.Int, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "calculateTradeSourceAmount", sourceToken, targetToken, tradeActions)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateTradeSourceAmount is a free data retrieval call binding the contract method 0xf2bda26d.
//
// Solidity: function calculateTradeSourceAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions) view returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerSession) CalculateTradeSourceAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction) (*big.Int, error) {
	return _BancorCarbonController.Contract.CalculateTradeSourceAmount(&_BancorCarbonController.CallOpts, sourceToken, targetToken, tradeActions)
}

// CalculateTradeSourceAmount is a free data retrieval call binding the contract method 0xf2bda26d.
//
// Solidity: function calculateTradeSourceAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions) view returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) CalculateTradeSourceAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction) (*big.Int, error) {
	return _BancorCarbonController.Contract.CalculateTradeSourceAmount(&_BancorCarbonController.CallOpts, sourceToken, targetToken, tradeActions)
}

// CalculateTradeTargetAmount is a free data retrieval call binding the contract method 0x2ab2fad1.
//
// Solidity: function calculateTradeTargetAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions) view returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerCaller) CalculateTradeTargetAmount(opts *bind.CallOpts, sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction) (*big.Int, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "calculateTradeTargetAmount", sourceToken, targetToken, tradeActions)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateTradeTargetAmount is a free data retrieval call binding the contract method 0x2ab2fad1.
//
// Solidity: function calculateTradeTargetAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions) view returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerSession) CalculateTradeTargetAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction) (*big.Int, error) {
	return _BancorCarbonController.Contract.CalculateTradeTargetAmount(&_BancorCarbonController.CallOpts, sourceToken, targetToken, tradeActions)
}

// CalculateTradeTargetAmount is a free data retrieval call binding the contract method 0x2ab2fad1.
//
// Solidity: function calculateTradeTargetAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions) view returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) CalculateTradeTargetAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction) (*big.Int, error) {
	return _BancorCarbonController.Contract.CalculateTradeTargetAmount(&_BancorCarbonController.CallOpts, sourceToken, targetToken, tradeActions)
}

// ControllerType is a free data retrieval call binding the contract method 0xb76040cd.
//
// Solidity: function controllerType() pure returns(uint16)
func (_BancorCarbonController *BancorCarbonControllerCaller) ControllerType(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "controllerType")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// ControllerType is a free data retrieval call binding the contract method 0xb76040cd.
//
// Solidity: function controllerType() pure returns(uint16)
func (_BancorCarbonController *BancorCarbonControllerSession) ControllerType() (uint16, error) {
	return _BancorCarbonController.Contract.ControllerType(&_BancorCarbonController.CallOpts)
}

// ControllerType is a free data retrieval call binding the contract method 0xb76040cd.
//
// Solidity: function controllerType() pure returns(uint16)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) ControllerType() (uint16, error) {
	return _BancorCarbonController.Contract.ControllerType(&_BancorCarbonController.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _BancorCarbonController.Contract.GetRoleAdmin(&_BancorCarbonController.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _BancorCarbonController.Contract.GetRoleAdmin(&_BancorCarbonController.CallOpts, role)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_BancorCarbonController *BancorCarbonControllerCaller) GetRoleMember(opts *bind.CallOpts, role [32]byte, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "getRoleMember", role, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_BancorCarbonController *BancorCarbonControllerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _BancorCarbonController.Contract.GetRoleMember(&_BancorCarbonController.CallOpts, role, index)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _BancorCarbonController.Contract.GetRoleMember(&_BancorCarbonController.CallOpts, role, index)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerCaller) GetRoleMemberCount(opts *bind.CallOpts, role [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "getRoleMemberCount", role)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _BancorCarbonController.Contract.GetRoleMemberCount(&_BancorCarbonController.CallOpts, role)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _BancorCarbonController.Contract.GetRoleMemberCount(&_BancorCarbonController.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _BancorCarbonController.Contract.HasRole(&_BancorCarbonController.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _BancorCarbonController.Contract.HasRole(&_BancorCarbonController.CallOpts, role, account)
}

// Pair is a free data retrieval call binding the contract method 0x8672d545.
//
// Solidity: function pair(address token0, address token1) view returns((uint128,address[2]))
func (_BancorCarbonController *BancorCarbonControllerCaller) Pair(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (Pair, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "pair", token0, token1)

	if err != nil {
		return *new(Pair), err
	}

	out0 := *abi.ConvertType(out[0], new(Pair)).(*Pair)

	return out0, err

}

// Pair is a free data retrieval call binding the contract method 0x8672d545.
//
// Solidity: function pair(address token0, address token1) view returns((uint128,address[2]))
func (_BancorCarbonController *BancorCarbonControllerSession) Pair(token0 common.Address, token1 common.Address) (Pair, error) {
	return _BancorCarbonController.Contract.Pair(&_BancorCarbonController.CallOpts, token0, token1)
}

// Pair is a free data retrieval call binding the contract method 0x8672d545.
//
// Solidity: function pair(address token0, address token1) view returns((uint128,address[2]))
func (_BancorCarbonController *BancorCarbonControllerCallerSession) Pair(token0 common.Address, token1 common.Address) (Pair, error) {
	return _BancorCarbonController.Contract.Pair(&_BancorCarbonController.CallOpts, token0, token1)
}

// PairTradingFeePPM is a free data retrieval call binding the contract method 0xba0a868b.
//
// Solidity: function pairTradingFeePPM(address token0, address token1) view returns(uint32)
func (_BancorCarbonController *BancorCarbonControllerCaller) PairTradingFeePPM(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (uint32, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "pairTradingFeePPM", token0, token1)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// PairTradingFeePPM is a free data retrieval call binding the contract method 0xba0a868b.
//
// Solidity: function pairTradingFeePPM(address token0, address token1) view returns(uint32)
func (_BancorCarbonController *BancorCarbonControllerSession) PairTradingFeePPM(token0 common.Address, token1 common.Address) (uint32, error) {
	return _BancorCarbonController.Contract.PairTradingFeePPM(&_BancorCarbonController.CallOpts, token0, token1)
}

// PairTradingFeePPM is a free data retrieval call binding the contract method 0xba0a868b.
//
// Solidity: function pairTradingFeePPM(address token0, address token1) view returns(uint32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) PairTradingFeePPM(token0 common.Address, token1 common.Address) (uint32, error) {
	return _BancorCarbonController.Contract.PairTradingFeePPM(&_BancorCarbonController.CallOpts, token0, token1)
}

// Pairs is a free data retrieval call binding the contract method 0xffb0a4a0.
//
// Solidity: function pairs() view returns(address[2][])
func (_BancorCarbonController *BancorCarbonControllerCaller) Pairs(opts *bind.CallOpts) ([][2]common.Address, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "pairs")

	if err != nil {
		return *new([][2]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([][2]common.Address)).(*[][2]common.Address)

	return out0, err

}

// Pairs is a free data retrieval call binding the contract method 0xffb0a4a0.
//
// Solidity: function pairs() view returns(address[2][])
func (_BancorCarbonController *BancorCarbonControllerSession) Pairs() ([][2]common.Address, error) {
	return _BancorCarbonController.Contract.Pairs(&_BancorCarbonController.CallOpts)
}

// Pairs is a free data retrieval call binding the contract method 0xffb0a4a0.
//
// Solidity: function pairs() view returns(address[2][])
func (_BancorCarbonController *BancorCarbonControllerCallerSession) Pairs() ([][2]common.Address, error) {
	return _BancorCarbonController.Contract.Pairs(&_BancorCarbonController.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerSession) Paused() (bool, error) {
	return _BancorCarbonController.Contract.Paused(&_BancorCarbonController.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) Paused() (bool, error) {
	return _BancorCarbonController.Contract.Paused(&_BancorCarbonController.CallOpts)
}

// RoleAdmin is a free data retrieval call binding the contract method 0x93867fb5.
//
// Solidity: function roleAdmin() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCaller) RoleAdmin(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "roleAdmin")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RoleAdmin is a free data retrieval call binding the contract method 0x93867fb5.
//
// Solidity: function roleAdmin() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerSession) RoleAdmin() ([32]byte, error) {
	return _BancorCarbonController.Contract.RoleAdmin(&_BancorCarbonController.CallOpts)
}

// RoleAdmin is a free data retrieval call binding the contract method 0x93867fb5.
//
// Solidity: function roleAdmin() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) RoleAdmin() ([32]byte, error) {
	return _BancorCarbonController.Contract.RoleAdmin(&_BancorCarbonController.CallOpts)
}

// RoleEmergencyStopper is a free data retrieval call binding the contract method 0x41f435b3.
//
// Solidity: function roleEmergencyStopper() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCaller) RoleEmergencyStopper(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "roleEmergencyStopper")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RoleEmergencyStopper is a free data retrieval call binding the contract method 0x41f435b3.
//
// Solidity: function roleEmergencyStopper() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerSession) RoleEmergencyStopper() ([32]byte, error) {
	return _BancorCarbonController.Contract.RoleEmergencyStopper(&_BancorCarbonController.CallOpts)
}

// RoleEmergencyStopper is a free data retrieval call binding the contract method 0x41f435b3.
//
// Solidity: function roleEmergencyStopper() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) RoleEmergencyStopper() ([32]byte, error) {
	return _BancorCarbonController.Contract.RoleEmergencyStopper(&_BancorCarbonController.CallOpts)
}

// RoleFeesManager is a free data retrieval call binding the contract method 0x2c40de1b.
//
// Solidity: function roleFeesManager() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCaller) RoleFeesManager(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "roleFeesManager")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RoleFeesManager is a free data retrieval call binding the contract method 0x2c40de1b.
//
// Solidity: function roleFeesManager() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerSession) RoleFeesManager() ([32]byte, error) {
	return _BancorCarbonController.Contract.RoleFeesManager(&_BancorCarbonController.CallOpts)
}

// RoleFeesManager is a free data retrieval call binding the contract method 0x2c40de1b.
//
// Solidity: function roleFeesManager() pure returns(bytes32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) RoleFeesManager() ([32]byte, error) {
	return _BancorCarbonController.Contract.RoleFeesManager(&_BancorCarbonController.CallOpts)
}

// StrategiesByPair is a free data retrieval call binding the contract method 0xf74dad81.
//
// Solidity: function strategiesByPair(address token0, address token1, uint256 startIndex, uint256 endIndex) view returns((uint256,address,address[2],(uint128,uint128,uint64,uint64)[2])[])
func (_BancorCarbonController *BancorCarbonControllerCaller) StrategiesByPair(opts *bind.CallOpts, token0 common.Address, token1 common.Address, startIndex *big.Int, endIndex *big.Int) ([]Strategy, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "strategiesByPair", token0, token1, startIndex, endIndex)

	if err != nil {
		return *new([]Strategy), err
	}

	out0 := *abi.ConvertType(out[0], new([]Strategy)).(*[]Strategy)

	return out0, err

}

// StrategiesByPair is a free data retrieval call binding the contract method 0xf74dad81.
//
// Solidity: function strategiesByPair(address token0, address token1, uint256 startIndex, uint256 endIndex) view returns((uint256,address,address[2],(uint128,uint128,uint64,uint64)[2])[])
func (_BancorCarbonController *BancorCarbonControllerSession) StrategiesByPair(token0 common.Address, token1 common.Address, startIndex *big.Int, endIndex *big.Int) ([]Strategy, error) {
	return _BancorCarbonController.Contract.StrategiesByPair(&_BancorCarbonController.CallOpts, token0, token1, startIndex, endIndex)
}

// StrategiesByPair is a free data retrieval call binding the contract method 0xf74dad81.
//
// Solidity: function strategiesByPair(address token0, address token1, uint256 startIndex, uint256 endIndex) view returns((uint256,address,address[2],(uint128,uint128,uint64,uint64)[2])[])
func (_BancorCarbonController *BancorCarbonControllerCallerSession) StrategiesByPair(token0 common.Address, token1 common.Address, startIndex *big.Int, endIndex *big.Int) ([]Strategy, error) {
	return _BancorCarbonController.Contract.StrategiesByPair(&_BancorCarbonController.CallOpts, token0, token1, startIndex, endIndex)
}

// StrategiesByPairCount is a free data retrieval call binding the contract method 0x322cf844.
//
// Solidity: function strategiesByPairCount(address token0, address token1) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerCaller) StrategiesByPairCount(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "strategiesByPairCount", token0, token1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StrategiesByPairCount is a free data retrieval call binding the contract method 0x322cf844.
//
// Solidity: function strategiesByPairCount(address token0, address token1) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerSession) StrategiesByPairCount(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _BancorCarbonController.Contract.StrategiesByPairCount(&_BancorCarbonController.CallOpts, token0, token1)
}

// StrategiesByPairCount is a free data retrieval call binding the contract method 0x322cf844.
//
// Solidity: function strategiesByPairCount(address token0, address token1) view returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) StrategiesByPairCount(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _BancorCarbonController.Contract.StrategiesByPairCount(&_BancorCarbonController.CallOpts, token0, token1)
}

// Strategy is a free data retrieval call binding the contract method 0xbc88d7e4.
//
// Solidity: function strategy(uint256 id) view returns((uint256,address,address[2],(uint128,uint128,uint64,uint64)[2]))
func (_BancorCarbonController *BancorCarbonControllerCaller) Strategy(opts *bind.CallOpts, id *big.Int) (Strategy, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "strategy", id)

	if err != nil {
		return *new(Strategy), err
	}

	out0 := *abi.ConvertType(out[0], new(Strategy)).(*Strategy)

	return out0, err

}

// Strategy is a free data retrieval call binding the contract method 0xbc88d7e4.
//
// Solidity: function strategy(uint256 id) view returns((uint256,address,address[2],(uint128,uint128,uint64,uint64)[2]))
func (_BancorCarbonController *BancorCarbonControllerSession) Strategy(id *big.Int) (Strategy, error) {
	return _BancorCarbonController.Contract.Strategy(&_BancorCarbonController.CallOpts, id)
}

// Strategy is a free data retrieval call binding the contract method 0xbc88d7e4.
//
// Solidity: function strategy(uint256 id) view returns((uint256,address,address[2],(uint128,uint128,uint64,uint64)[2]))
func (_BancorCarbonController *BancorCarbonControllerCallerSession) Strategy(id *big.Int) (Strategy, error) {
	return _BancorCarbonController.Contract.Strategy(&_BancorCarbonController.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _BancorCarbonController.Contract.SupportsInterface(&_BancorCarbonController.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _BancorCarbonController.Contract.SupportsInterface(&_BancorCarbonController.CallOpts, interfaceId)
}

// TradingFeePPM is a free data retrieval call binding the contract method 0xf06f8acd.
//
// Solidity: function tradingFeePPM() view returns(uint32)
func (_BancorCarbonController *BancorCarbonControllerCaller) TradingFeePPM(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "tradingFeePPM")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// TradingFeePPM is a free data retrieval call binding the contract method 0xf06f8acd.
//
// Solidity: function tradingFeePPM() view returns(uint32)
func (_BancorCarbonController *BancorCarbonControllerSession) TradingFeePPM() (uint32, error) {
	return _BancorCarbonController.Contract.TradingFeePPM(&_BancorCarbonController.CallOpts)
}

// TradingFeePPM is a free data retrieval call binding the contract method 0xf06f8acd.
//
// Solidity: function tradingFeePPM() view returns(uint32)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) TradingFeePPM() (uint32, error) {
	return _BancorCarbonController.Contract.TradingFeePPM(&_BancorCarbonController.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint16)
func (_BancorCarbonController *BancorCarbonControllerCaller) Version(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _BancorCarbonController.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint16)
func (_BancorCarbonController *BancorCarbonControllerSession) Version() (uint16, error) {
	return _BancorCarbonController.Contract.Version(&_BancorCarbonController.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint16)
func (_BancorCarbonController *BancorCarbonControllerCallerSession) Version() (uint16, error) {
	return _BancorCarbonController.Contract.Version(&_BancorCarbonController.CallOpts)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address token0, address token1) returns((uint128,address[2]))
func (_BancorCarbonController *BancorCarbonControllerTransactor) CreatePair(opts *bind.TransactOpts, token0 common.Address, token1 common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "createPair", token0, token1)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address token0, address token1) returns((uint128,address[2]))
func (_BancorCarbonController *BancorCarbonControllerSession) CreatePair(token0 common.Address, token1 common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.CreatePair(&_BancorCarbonController.TransactOpts, token0, token1)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address token0, address token1) returns((uint128,address[2]))
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) CreatePair(token0 common.Address, token1 common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.CreatePair(&_BancorCarbonController.TransactOpts, token0, token1)
}

// CreateStrategy is a paid mutator transaction binding the contract method 0xf727473a.
//
// Solidity: function createStrategy(address token0, address token1, (uint128,uint128,uint64,uint64)[2] orders) payable returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerTransactor) CreateStrategy(opts *bind.TransactOpts, token0 common.Address, token1 common.Address, orders [2]Order) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "createStrategy", token0, token1, orders)
}

// CreateStrategy is a paid mutator transaction binding the contract method 0xf727473a.
//
// Solidity: function createStrategy(address token0, address token1, (uint128,uint128,uint64,uint64)[2] orders) payable returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerSession) CreateStrategy(token0 common.Address, token1 common.Address, orders [2]Order) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.CreateStrategy(&_BancorCarbonController.TransactOpts, token0, token1, orders)
}

// CreateStrategy is a paid mutator transaction binding the contract method 0xf727473a.
//
// Solidity: function createStrategy(address token0, address token1, (uint128,uint128,uint64,uint64)[2] orders) payable returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) CreateStrategy(token0 common.Address, token1 common.Address, orders [2]Order) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.CreateStrategy(&_BancorCarbonController.TransactOpts, token0, token1, orders)
}

// DeleteStrategy is a paid mutator transaction binding the contract method 0x87302037.
//
// Solidity: function deleteStrategy(uint256 strategyId) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) DeleteStrategy(opts *bind.TransactOpts, strategyId *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "deleteStrategy", strategyId)
}

// DeleteStrategy is a paid mutator transaction binding the contract method 0x87302037.
//
// Solidity: function deleteStrategy(uint256 strategyId) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) DeleteStrategy(strategyId *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.DeleteStrategy(&_BancorCarbonController.TransactOpts, strategyId)
}

// DeleteStrategy is a paid mutator transaction binding the contract method 0x87302037.
//
// Solidity: function deleteStrategy(uint256 strategyId) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) DeleteStrategy(strategyId *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.DeleteStrategy(&_BancorCarbonController.TransactOpts, strategyId)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.GrantRole(&_BancorCarbonController.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.GrantRole(&_BancorCarbonController.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_BancorCarbonController *BancorCarbonControllerSession) Initialize() (*types.Transaction, error) {
	return _BancorCarbonController.Contract.Initialize(&_BancorCarbonController.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) Initialize() (*types.Transaction, error) {
	return _BancorCarbonController.Contract.Initialize(&_BancorCarbonController.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BancorCarbonController *BancorCarbonControllerSession) Pause() (*types.Transaction, error) {
	return _BancorCarbonController.Contract.Pause(&_BancorCarbonController.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) Pause() (*types.Transaction, error) {
	return _BancorCarbonController.Contract.Pause(&_BancorCarbonController.TransactOpts)
}

// PostUpgrade is a paid mutator transaction binding the contract method 0x8cd2403d.
//
// Solidity: function postUpgrade(bytes data) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) PostUpgrade(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "postUpgrade", data)
}

// PostUpgrade is a paid mutator transaction binding the contract method 0x8cd2403d.
//
// Solidity: function postUpgrade(bytes data) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) PostUpgrade(data []byte) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.PostUpgrade(&_BancorCarbonController.TransactOpts, data)
}

// PostUpgrade is a paid mutator transaction binding the contract method 0x8cd2403d.
//
// Solidity: function postUpgrade(bytes data) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) PostUpgrade(data []byte) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.PostUpgrade(&_BancorCarbonController.TransactOpts, data)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.RenounceRole(&_BancorCarbonController.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.RenounceRole(&_BancorCarbonController.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.RevokeRole(&_BancorCarbonController.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.RevokeRole(&_BancorCarbonController.TransactOpts, role, account)
}

// SetPairTradingFeePPM is a paid mutator transaction binding the contract method 0x55817d1d.
//
// Solidity: function setPairTradingFeePPM(address token0, address token1, uint32 newPairTradingFeePPM) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) SetPairTradingFeePPM(opts *bind.TransactOpts, token0 common.Address, token1 common.Address, newPairTradingFeePPM uint32) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "setPairTradingFeePPM", token0, token1, newPairTradingFeePPM)
}

// SetPairTradingFeePPM is a paid mutator transaction binding the contract method 0x55817d1d.
//
// Solidity: function setPairTradingFeePPM(address token0, address token1, uint32 newPairTradingFeePPM) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) SetPairTradingFeePPM(token0 common.Address, token1 common.Address, newPairTradingFeePPM uint32) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.SetPairTradingFeePPM(&_BancorCarbonController.TransactOpts, token0, token1, newPairTradingFeePPM)
}

// SetPairTradingFeePPM is a paid mutator transaction binding the contract method 0x55817d1d.
//
// Solidity: function setPairTradingFeePPM(address token0, address token1, uint32 newPairTradingFeePPM) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) SetPairTradingFeePPM(token0 common.Address, token1 common.Address, newPairTradingFeePPM uint32) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.SetPairTradingFeePPM(&_BancorCarbonController.TransactOpts, token0, token1, newPairTradingFeePPM)
}

// SetTradingFeePPM is a paid mutator transaction binding the contract method 0x69a4dea7.
//
// Solidity: function setTradingFeePPM(uint32 newTradingFeePPM) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) SetTradingFeePPM(opts *bind.TransactOpts, newTradingFeePPM uint32) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "setTradingFeePPM", newTradingFeePPM)
}

// SetTradingFeePPM is a paid mutator transaction binding the contract method 0x69a4dea7.
//
// Solidity: function setTradingFeePPM(uint32 newTradingFeePPM) returns()
func (_BancorCarbonController *BancorCarbonControllerSession) SetTradingFeePPM(newTradingFeePPM uint32) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.SetTradingFeePPM(&_BancorCarbonController.TransactOpts, newTradingFeePPM)
}

// SetTradingFeePPM is a paid mutator transaction binding the contract method 0x69a4dea7.
//
// Solidity: function setTradingFeePPM(uint32 newTradingFeePPM) returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) SetTradingFeePPM(newTradingFeePPM uint32) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.SetTradingFeePPM(&_BancorCarbonController.TransactOpts, newTradingFeePPM)
}

// TradeBySourceAmount is a paid mutator transaction binding the contract method 0xf1c5e014.
//
// Solidity: function tradeBySourceAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions, uint256 deadline, uint128 minReturn) payable returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerTransactor) TradeBySourceAmount(opts *bind.TransactOpts, sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction, deadline *big.Int, minReturn *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "tradeBySourceAmount", sourceToken, targetToken, tradeActions, deadline, minReturn)
}

// TradeBySourceAmount is a paid mutator transaction binding the contract method 0xf1c5e014.
//
// Solidity: function tradeBySourceAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions, uint256 deadline, uint128 minReturn) payable returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerSession) TradeBySourceAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction, deadline *big.Int, minReturn *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.TradeBySourceAmount(&_BancorCarbonController.TransactOpts, sourceToken, targetToken, tradeActions, deadline, minReturn)
}

// TradeBySourceAmount is a paid mutator transaction binding the contract method 0xf1c5e014.
//
// Solidity: function tradeBySourceAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions, uint256 deadline, uint128 minReturn) payable returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) TradeBySourceAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction, deadline *big.Int, minReturn *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.TradeBySourceAmount(&_BancorCarbonController.TransactOpts, sourceToken, targetToken, tradeActions, deadline, minReturn)
}

// TradeByTargetAmount is a paid mutator transaction binding the contract method 0x102ee9ba.
//
// Solidity: function tradeByTargetAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions, uint256 deadline, uint128 maxInput) payable returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerTransactor) TradeByTargetAmount(opts *bind.TransactOpts, sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction, deadline *big.Int, maxInput *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "tradeByTargetAmount", sourceToken, targetToken, tradeActions, deadline, maxInput)
}

// TradeByTargetAmount is a paid mutator transaction binding the contract method 0x102ee9ba.
//
// Solidity: function tradeByTargetAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions, uint256 deadline, uint128 maxInput) payable returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerSession) TradeByTargetAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction, deadline *big.Int, maxInput *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.TradeByTargetAmount(&_BancorCarbonController.TransactOpts, sourceToken, targetToken, tradeActions, deadline, maxInput)
}

// TradeByTargetAmount is a paid mutator transaction binding the contract method 0x102ee9ba.
//
// Solidity: function tradeByTargetAmount(address sourceToken, address targetToken, (uint256,uint128)[] tradeActions, uint256 deadline, uint128 maxInput) payable returns(uint128)
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) TradeByTargetAmount(sourceToken common.Address, targetToken common.Address, tradeActions []TradeAction, deadline *big.Int, maxInput *big.Int) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.TradeByTargetAmount(&_BancorCarbonController.TransactOpts, sourceToken, targetToken, tradeActions, deadline, maxInput)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BancorCarbonController *BancorCarbonControllerSession) Unpause() (*types.Transaction, error) {
	return _BancorCarbonController.Contract.Unpause(&_BancorCarbonController.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) Unpause() (*types.Transaction, error) {
	return _BancorCarbonController.Contract.Unpause(&_BancorCarbonController.TransactOpts)
}

// UpdateStrategy is a paid mutator transaction binding the contract method 0x21589fa1.
//
// Solidity: function updateStrategy(uint256 strategyId, (uint128,uint128,uint64,uint64)[2] currentOrders, (uint128,uint128,uint64,uint64)[2] newOrders) payable returns()
func (_BancorCarbonController *BancorCarbonControllerTransactor) UpdateStrategy(opts *bind.TransactOpts, strategyId *big.Int, currentOrders [2]Order, newOrders [2]Order) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "updateStrategy", strategyId, currentOrders, newOrders)
}

// UpdateStrategy is a paid mutator transaction binding the contract method 0x21589fa1.
//
// Solidity: function updateStrategy(uint256 strategyId, (uint128,uint128,uint64,uint64)[2] currentOrders, (uint128,uint128,uint64,uint64)[2] newOrders) payable returns()
func (_BancorCarbonController *BancorCarbonControllerSession) UpdateStrategy(strategyId *big.Int, currentOrders [2]Order, newOrders [2]Order) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.UpdateStrategy(&_BancorCarbonController.TransactOpts, strategyId, currentOrders, newOrders)
}

// UpdateStrategy is a paid mutator transaction binding the contract method 0x21589fa1.
//
// Solidity: function updateStrategy(uint256 strategyId, (uint128,uint128,uint64,uint64)[2] currentOrders, (uint128,uint128,uint64,uint64)[2] newOrders) payable returns()
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) UpdateStrategy(strategyId *big.Int, currentOrders [2]Order, newOrders [2]Order) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.UpdateStrategy(&_BancorCarbonController.TransactOpts, strategyId, currentOrders, newOrders)
}

// WithdrawFees is a paid mutator transaction binding the contract method 0x9ba372c2.
//
// Solidity: function withdrawFees(address token, uint256 amount, address recipient) returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerTransactor) WithdrawFees(opts *bind.TransactOpts, token common.Address, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.contract.Transact(opts, "withdrawFees", token, amount, recipient)
}

// WithdrawFees is a paid mutator transaction binding the contract method 0x9ba372c2.
//
// Solidity: function withdrawFees(address token, uint256 amount, address recipient) returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerSession) WithdrawFees(token common.Address, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.WithdrawFees(&_BancorCarbonController.TransactOpts, token, amount, recipient)
}

// WithdrawFees is a paid mutator transaction binding the contract method 0x9ba372c2.
//
// Solidity: function withdrawFees(address token, uint256 amount, address recipient) returns(uint256)
func (_BancorCarbonController *BancorCarbonControllerTransactorSession) WithdrawFees(token common.Address, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _BancorCarbonController.Contract.WithdrawFees(&_BancorCarbonController.TransactOpts, token, amount, recipient)
}

// BancorCarbonControllerFeesWithdrawnIterator is returned from FilterFeesWithdrawn and is used to iterate over the raw logs and unpacked data for FeesWithdrawn events raised by the BancorCarbonController contract.
type BancorCarbonControllerFeesWithdrawnIterator struct {
	Event *BancorCarbonControllerFeesWithdrawn // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerFeesWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerFeesWithdrawn)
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
		it.Event = new(BancorCarbonControllerFeesWithdrawn)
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
func (it *BancorCarbonControllerFeesWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerFeesWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerFeesWithdrawn represents a FeesWithdrawn event raised by the BancorCarbonController contract.
type BancorCarbonControllerFeesWithdrawn struct {
	Token     common.Address
	Recipient common.Address
	Amount    *big.Int
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeesWithdrawn is a free log retrieval operation binding the contract event 0x2f4e8fcae66f01952d258445c03f43cf56d3ce389e017ecd2afa8a79e7717588.
//
// Solidity: event FeesWithdrawn(address indexed token, address indexed recipient, uint256 indexed amount, address sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterFeesWithdrawn(opts *bind.FilterOpts, token []common.Address, recipient []common.Address, amount []*big.Int) (*BancorCarbonControllerFeesWithdrawnIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var amountRule []interface{}
	for _, amountItem := range amount {
		amountRule = append(amountRule, amountItem)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "FeesWithdrawn", tokenRule, recipientRule, amountRule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerFeesWithdrawnIterator{contract: _BancorCarbonController.contract, event: "FeesWithdrawn", logs: logs, sub: sub}, nil
}

// WatchFeesWithdrawn is a free log subscription operation binding the contract event 0x2f4e8fcae66f01952d258445c03f43cf56d3ce389e017ecd2afa8a79e7717588.
//
// Solidity: event FeesWithdrawn(address indexed token, address indexed recipient, uint256 indexed amount, address sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchFeesWithdrawn(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerFeesWithdrawn, token []common.Address, recipient []common.Address, amount []*big.Int) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var amountRule []interface{}
	for _, amountItem := range amount {
		amountRule = append(amountRule, amountItem)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "FeesWithdrawn", tokenRule, recipientRule, amountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerFeesWithdrawn)
				if err := _BancorCarbonController.contract.UnpackLog(event, "FeesWithdrawn", log); err != nil {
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

// ParseFeesWithdrawn is a log parse operation binding the contract event 0x2f4e8fcae66f01952d258445c03f43cf56d3ce389e017ecd2afa8a79e7717588.
//
// Solidity: event FeesWithdrawn(address indexed token, address indexed recipient, uint256 indexed amount, address sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseFeesWithdrawn(log types.Log) (*BancorCarbonControllerFeesWithdrawn, error) {
	event := new(BancorCarbonControllerFeesWithdrawn)
	if err := _BancorCarbonController.contract.UnpackLog(event, "FeesWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the BancorCarbonController contract.
type BancorCarbonControllerInitializedIterator struct {
	Event *BancorCarbonControllerInitialized // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerInitialized)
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
		it.Event = new(BancorCarbonControllerInitialized)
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
func (it *BancorCarbonControllerInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerInitialized represents a Initialized event raised by the BancorCarbonController contract.
type BancorCarbonControllerInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterInitialized(opts *bind.FilterOpts) (*BancorCarbonControllerInitializedIterator, error) {

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerInitializedIterator{contract: _BancorCarbonController.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerInitialized) (event.Subscription, error) {

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerInitialized)
				if err := _BancorCarbonController.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseInitialized(log types.Log) (*BancorCarbonControllerInitialized, error) {
	event := new(BancorCarbonControllerInitialized)
	if err := _BancorCarbonController.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerPairCreatedIterator is returned from FilterPairCreated and is used to iterate over the raw logs and unpacked data for PairCreated events raised by the BancorCarbonController contract.
type BancorCarbonControllerPairCreatedIterator struct {
	Event *BancorCarbonControllerPairCreated // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerPairCreated)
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
		it.Event = new(BancorCarbonControllerPairCreated)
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
func (it *BancorCarbonControllerPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerPairCreated represents a PairCreated event raised by the BancorCarbonController contract.
type BancorCarbonControllerPairCreated struct {
	PairId *big.Int
	Token0 common.Address
	Token1 common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPairCreated is a free log retrieval operation binding the contract event 0x6365c594f5448f79c1cc1e6f661bdbf1d16f2e8f85747e13f8e80f1fd168b7c3.
//
// Solidity: event PairCreated(uint128 indexed pairId, address indexed token0, address indexed token1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterPairCreated(opts *bind.FilterOpts, pairId []*big.Int, token0 []common.Address, token1 []common.Address) (*BancorCarbonControllerPairCreatedIterator, error) {

	var pairIdRule []interface{}
	for _, pairIdItem := range pairId {
		pairIdRule = append(pairIdRule, pairIdItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "PairCreated", pairIdRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerPairCreatedIterator{contract: _BancorCarbonController.contract, event: "PairCreated", logs: logs, sub: sub}, nil
}

// WatchPairCreated is a free log subscription operation binding the contract event 0x6365c594f5448f79c1cc1e6f661bdbf1d16f2e8f85747e13f8e80f1fd168b7c3.
//
// Solidity: event PairCreated(uint128 indexed pairId, address indexed token0, address indexed token1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchPairCreated(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerPairCreated, pairId []*big.Int, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var pairIdRule []interface{}
	for _, pairIdItem := range pairId {
		pairIdRule = append(pairIdRule, pairIdItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "PairCreated", pairIdRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerPairCreated)
				if err := _BancorCarbonController.contract.UnpackLog(event, "PairCreated", log); err != nil {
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

// ParsePairCreated is a log parse operation binding the contract event 0x6365c594f5448f79c1cc1e6f661bdbf1d16f2e8f85747e13f8e80f1fd168b7c3.
//
// Solidity: event PairCreated(uint128 indexed pairId, address indexed token0, address indexed token1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParsePairCreated(log types.Log) (*BancorCarbonControllerPairCreated, error) {
	event := new(BancorCarbonControllerPairCreated)
	if err := _BancorCarbonController.contract.UnpackLog(event, "PairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerPairTradingFeePPMUpdatedIterator is returned from FilterPairTradingFeePPMUpdated and is used to iterate over the raw logs and unpacked data for PairTradingFeePPMUpdated events raised by the BancorCarbonController contract.
type BancorCarbonControllerPairTradingFeePPMUpdatedIterator struct {
	Event *BancorCarbonControllerPairTradingFeePPMUpdated // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerPairTradingFeePPMUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerPairTradingFeePPMUpdated)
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
		it.Event = new(BancorCarbonControllerPairTradingFeePPMUpdated)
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
func (it *BancorCarbonControllerPairTradingFeePPMUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerPairTradingFeePPMUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerPairTradingFeePPMUpdated represents a PairTradingFeePPMUpdated event raised by the BancorCarbonController contract.
type BancorCarbonControllerPairTradingFeePPMUpdated struct {
	Token0     common.Address
	Token1     common.Address
	PrevFeePPM uint32
	NewFeePPM  uint32
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterPairTradingFeePPMUpdated is a free log retrieval operation binding the contract event 0x831434d05f3ad5f63be733ea463b2933c70d2162697fd200a22b5d56f5c454b6.
//
// Solidity: event PairTradingFeePPMUpdated(address indexed token0, address indexed token1, uint32 prevFeePPM, uint32 newFeePPM)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterPairTradingFeePPMUpdated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*BancorCarbonControllerPairTradingFeePPMUpdatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "PairTradingFeePPMUpdated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerPairTradingFeePPMUpdatedIterator{contract: _BancorCarbonController.contract, event: "PairTradingFeePPMUpdated", logs: logs, sub: sub}, nil
}

// WatchPairTradingFeePPMUpdated is a free log subscription operation binding the contract event 0x831434d05f3ad5f63be733ea463b2933c70d2162697fd200a22b5d56f5c454b6.
//
// Solidity: event PairTradingFeePPMUpdated(address indexed token0, address indexed token1, uint32 prevFeePPM, uint32 newFeePPM)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchPairTradingFeePPMUpdated(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerPairTradingFeePPMUpdated, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "PairTradingFeePPMUpdated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerPairTradingFeePPMUpdated)
				if err := _BancorCarbonController.contract.UnpackLog(event, "PairTradingFeePPMUpdated", log); err != nil {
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

// ParsePairTradingFeePPMUpdated is a log parse operation binding the contract event 0x831434d05f3ad5f63be733ea463b2933c70d2162697fd200a22b5d56f5c454b6.
//
// Solidity: event PairTradingFeePPMUpdated(address indexed token0, address indexed token1, uint32 prevFeePPM, uint32 newFeePPM)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParsePairTradingFeePPMUpdated(log types.Log) (*BancorCarbonControllerPairTradingFeePPMUpdated, error) {
	event := new(BancorCarbonControllerPairTradingFeePPMUpdated)
	if err := _BancorCarbonController.contract.UnpackLog(event, "PairTradingFeePPMUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the BancorCarbonController contract.
type BancorCarbonControllerPausedIterator struct {
	Event *BancorCarbonControllerPaused // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerPaused)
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
		it.Event = new(BancorCarbonControllerPaused)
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
func (it *BancorCarbonControllerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerPaused represents a Paused event raised by the BancorCarbonController contract.
type BancorCarbonControllerPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterPaused(opts *bind.FilterOpts) (*BancorCarbonControllerPausedIterator, error) {

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerPausedIterator{contract: _BancorCarbonController.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerPaused) (event.Subscription, error) {

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerPaused)
				if err := _BancorCarbonController.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParsePaused(log types.Log) (*BancorCarbonControllerPaused, error) {
	event := new(BancorCarbonControllerPaused)
	if err := _BancorCarbonController.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the BancorCarbonController contract.
type BancorCarbonControllerRoleAdminChangedIterator struct {
	Event *BancorCarbonControllerRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerRoleAdminChanged)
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
		it.Event = new(BancorCarbonControllerRoleAdminChanged)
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
func (it *BancorCarbonControllerRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerRoleAdminChanged represents a RoleAdminChanged event raised by the BancorCarbonController contract.
type BancorCarbonControllerRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*BancorCarbonControllerRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerRoleAdminChangedIterator{contract: _BancorCarbonController.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerRoleAdminChanged)
				if err := _BancorCarbonController.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseRoleAdminChanged(log types.Log) (*BancorCarbonControllerRoleAdminChanged, error) {
	event := new(BancorCarbonControllerRoleAdminChanged)
	if err := _BancorCarbonController.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the BancorCarbonController contract.
type BancorCarbonControllerRoleGrantedIterator struct {
	Event *BancorCarbonControllerRoleGranted // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerRoleGranted)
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
		it.Event = new(BancorCarbonControllerRoleGranted)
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
func (it *BancorCarbonControllerRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerRoleGranted represents a RoleGranted event raised by the BancorCarbonController contract.
type BancorCarbonControllerRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*BancorCarbonControllerRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerRoleGrantedIterator{contract: _BancorCarbonController.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerRoleGranted)
				if err := _BancorCarbonController.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseRoleGranted(log types.Log) (*BancorCarbonControllerRoleGranted, error) {
	event := new(BancorCarbonControllerRoleGranted)
	if err := _BancorCarbonController.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the BancorCarbonController contract.
type BancorCarbonControllerRoleRevokedIterator struct {
	Event *BancorCarbonControllerRoleRevoked // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerRoleRevoked)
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
		it.Event = new(BancorCarbonControllerRoleRevoked)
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
func (it *BancorCarbonControllerRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerRoleRevoked represents a RoleRevoked event raised by the BancorCarbonController contract.
type BancorCarbonControllerRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*BancorCarbonControllerRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerRoleRevokedIterator{contract: _BancorCarbonController.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerRoleRevoked)
				if err := _BancorCarbonController.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseRoleRevoked(log types.Log) (*BancorCarbonControllerRoleRevoked, error) {
	event := new(BancorCarbonControllerRoleRevoked)
	if err := _BancorCarbonController.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerStrategyCreatedIterator is returned from FilterStrategyCreated and is used to iterate over the raw logs and unpacked data for StrategyCreated events raised by the BancorCarbonController contract.
type BancorCarbonControllerStrategyCreatedIterator struct {
	Event *BancorCarbonControllerStrategyCreated // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerStrategyCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerStrategyCreated)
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
		it.Event = new(BancorCarbonControllerStrategyCreated)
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
func (it *BancorCarbonControllerStrategyCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerStrategyCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerStrategyCreated represents a StrategyCreated event raised by the BancorCarbonController contract.
type BancorCarbonControllerStrategyCreated struct {
	Id     *big.Int
	Owner  common.Address
	Token0 common.Address
	Token1 common.Address
	Order0 Order
	Order1 Order
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStrategyCreated is a free log retrieval operation binding the contract event 0xff24554f8ccfe540435cfc8854831f8dcf1cf2068708cfaf46e8b52a4ccc4c8d.
//
// Solidity: event StrategyCreated(uint256 id, address indexed owner, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterStrategyCreated(opts *bind.FilterOpts, owner []common.Address, token0 []common.Address, token1 []common.Address) (*BancorCarbonControllerStrategyCreatedIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "StrategyCreated", ownerRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerStrategyCreatedIterator{contract: _BancorCarbonController.contract, event: "StrategyCreated", logs: logs, sub: sub}, nil
}

// WatchStrategyCreated is a free log subscription operation binding the contract event 0xff24554f8ccfe540435cfc8854831f8dcf1cf2068708cfaf46e8b52a4ccc4c8d.
//
// Solidity: event StrategyCreated(uint256 id, address indexed owner, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchStrategyCreated(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerStrategyCreated, owner []common.Address, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "StrategyCreated", ownerRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerStrategyCreated)
				if err := _BancorCarbonController.contract.UnpackLog(event, "StrategyCreated", log); err != nil {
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

// ParseStrategyCreated is a log parse operation binding the contract event 0xff24554f8ccfe540435cfc8854831f8dcf1cf2068708cfaf46e8b52a4ccc4c8d.
//
// Solidity: event StrategyCreated(uint256 id, address indexed owner, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseStrategyCreated(log types.Log) (*BancorCarbonControllerStrategyCreated, error) {
	event := new(BancorCarbonControllerStrategyCreated)
	if err := _BancorCarbonController.contract.UnpackLog(event, "StrategyCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerStrategyDeletedIterator is returned from FilterStrategyDeleted and is used to iterate over the raw logs and unpacked data for StrategyDeleted events raised by the BancorCarbonController contract.
type BancorCarbonControllerStrategyDeletedIterator struct {
	Event *BancorCarbonControllerStrategyDeleted // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerStrategyDeletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerStrategyDeleted)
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
		it.Event = new(BancorCarbonControllerStrategyDeleted)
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
func (it *BancorCarbonControllerStrategyDeletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerStrategyDeletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerStrategyDeleted represents a StrategyDeleted event raised by the BancorCarbonController contract.
type BancorCarbonControllerStrategyDeleted struct {
	Id     *big.Int
	Owner  common.Address
	Token0 common.Address
	Token1 common.Address
	Order0 Order
	Order1 Order
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStrategyDeleted is a free log retrieval operation binding the contract event 0x4d5b6e0627ea711d8e9312b6ba56f50e0b51d41816fd6fd38643495ac81d38b6.
//
// Solidity: event StrategyDeleted(uint256 id, address indexed owner, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterStrategyDeleted(opts *bind.FilterOpts, owner []common.Address, token0 []common.Address, token1 []common.Address) (*BancorCarbonControllerStrategyDeletedIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "StrategyDeleted", ownerRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerStrategyDeletedIterator{contract: _BancorCarbonController.contract, event: "StrategyDeleted", logs: logs, sub: sub}, nil
}

// WatchStrategyDeleted is a free log subscription operation binding the contract event 0x4d5b6e0627ea711d8e9312b6ba56f50e0b51d41816fd6fd38643495ac81d38b6.
//
// Solidity: event StrategyDeleted(uint256 id, address indexed owner, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchStrategyDeleted(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerStrategyDeleted, owner []common.Address, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "StrategyDeleted", ownerRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerStrategyDeleted)
				if err := _BancorCarbonController.contract.UnpackLog(event, "StrategyDeleted", log); err != nil {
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

// ParseStrategyDeleted is a log parse operation binding the contract event 0x4d5b6e0627ea711d8e9312b6ba56f50e0b51d41816fd6fd38643495ac81d38b6.
//
// Solidity: event StrategyDeleted(uint256 id, address indexed owner, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseStrategyDeleted(log types.Log) (*BancorCarbonControllerStrategyDeleted, error) {
	event := new(BancorCarbonControllerStrategyDeleted)
	if err := _BancorCarbonController.contract.UnpackLog(event, "StrategyDeleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerStrategyUpdatedIterator is returned from FilterStrategyUpdated and is used to iterate over the raw logs and unpacked data for StrategyUpdated events raised by the BancorCarbonController contract.
type BancorCarbonControllerStrategyUpdatedIterator struct {
	Event *BancorCarbonControllerStrategyUpdated // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerStrategyUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerStrategyUpdated)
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
		it.Event = new(BancorCarbonControllerStrategyUpdated)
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
func (it *BancorCarbonControllerStrategyUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerStrategyUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerStrategyUpdated represents a StrategyUpdated event raised by the BancorCarbonController contract.
type BancorCarbonControllerStrategyUpdated struct {
	Id     *big.Int
	Token0 common.Address
	Token1 common.Address
	Order0 Order
	Order1 Order
	Reason uint8
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStrategyUpdated is a free log retrieval operation binding the contract event 0x720da23a5c920b1d8827ec83c4d3c4d90d9419eadb0036b88cb4c2ffa91aef7d.
//
// Solidity: event StrategyUpdated(uint256 indexed id, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1, uint8 reason)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterStrategyUpdated(opts *bind.FilterOpts, id []*big.Int, token0 []common.Address, token1 []common.Address) (*BancorCarbonControllerStrategyUpdatedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "StrategyUpdated", idRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerStrategyUpdatedIterator{contract: _BancorCarbonController.contract, event: "StrategyUpdated", logs: logs, sub: sub}, nil
}

// WatchStrategyUpdated is a free log subscription operation binding the contract event 0x720da23a5c920b1d8827ec83c4d3c4d90d9419eadb0036b88cb4c2ffa91aef7d.
//
// Solidity: event StrategyUpdated(uint256 indexed id, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1, uint8 reason)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchStrategyUpdated(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerStrategyUpdated, id []*big.Int, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "StrategyUpdated", idRule, token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerStrategyUpdated)
				if err := _BancorCarbonController.contract.UnpackLog(event, "StrategyUpdated", log); err != nil {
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

// ParseStrategyUpdated is a log parse operation binding the contract event 0x720da23a5c920b1d8827ec83c4d3c4d90d9419eadb0036b88cb4c2ffa91aef7d.
//
// Solidity: event StrategyUpdated(uint256 indexed id, address indexed token0, address indexed token1, (uint128,uint128,uint64,uint64) order0, (uint128,uint128,uint64,uint64) order1, uint8 reason)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseStrategyUpdated(log types.Log) (*BancorCarbonControllerStrategyUpdated, error) {
	event := new(BancorCarbonControllerStrategyUpdated)
	if err := _BancorCarbonController.contract.UnpackLog(event, "StrategyUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerTokensTradedIterator is returned from FilterTokensTraded and is used to iterate over the raw logs and unpacked data for TokensTraded events raised by the BancorCarbonController contract.
type BancorCarbonControllerTokensTradedIterator struct {
	Event *BancorCarbonControllerTokensTraded // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerTokensTradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerTokensTraded)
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
		it.Event = new(BancorCarbonControllerTokensTraded)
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
func (it *BancorCarbonControllerTokensTradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerTokensTradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerTokensTraded represents a TokensTraded event raised by the BancorCarbonController contract.
type BancorCarbonControllerTokensTraded struct {
	Trader           common.Address
	SourceToken      common.Address
	TargetToken      common.Address
	SourceAmount     *big.Int
	TargetAmount     *big.Int
	TradingFeeAmount *big.Int
	ByTargetAmount   bool
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterTokensTraded is a free log retrieval operation binding the contract event 0x95f3b01351225fea0e69a46f68b164c9dea10284f12cd4a907ce66510ab7af6a.
//
// Solidity: event TokensTraded(address indexed trader, address indexed sourceToken, address indexed targetToken, uint256 sourceAmount, uint256 targetAmount, uint128 tradingFeeAmount, bool byTargetAmount)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterTokensTraded(opts *bind.FilterOpts, trader []common.Address, sourceToken []common.Address, targetToken []common.Address) (*BancorCarbonControllerTokensTradedIterator, error) {

	var traderRule []interface{}
	for _, traderItem := range trader {
		traderRule = append(traderRule, traderItem)
	}
	var sourceTokenRule []interface{}
	for _, sourceTokenItem := range sourceToken {
		sourceTokenRule = append(sourceTokenRule, sourceTokenItem)
	}
	var targetTokenRule []interface{}
	for _, targetTokenItem := range targetToken {
		targetTokenRule = append(targetTokenRule, targetTokenItem)
	}

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "TokensTraded", traderRule, sourceTokenRule, targetTokenRule)
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerTokensTradedIterator{contract: _BancorCarbonController.contract, event: "TokensTraded", logs: logs, sub: sub}, nil
}

// WatchTokensTraded is a free log subscription operation binding the contract event 0x95f3b01351225fea0e69a46f68b164c9dea10284f12cd4a907ce66510ab7af6a.
//
// Solidity: event TokensTraded(address indexed trader, address indexed sourceToken, address indexed targetToken, uint256 sourceAmount, uint256 targetAmount, uint128 tradingFeeAmount, bool byTargetAmount)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchTokensTraded(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerTokensTraded, trader []common.Address, sourceToken []common.Address, targetToken []common.Address) (event.Subscription, error) {

	var traderRule []interface{}
	for _, traderItem := range trader {
		traderRule = append(traderRule, traderItem)
	}
	var sourceTokenRule []interface{}
	for _, sourceTokenItem := range sourceToken {
		sourceTokenRule = append(sourceTokenRule, sourceTokenItem)
	}
	var targetTokenRule []interface{}
	for _, targetTokenItem := range targetToken {
		targetTokenRule = append(targetTokenRule, targetTokenItem)
	}

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "TokensTraded", traderRule, sourceTokenRule, targetTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerTokensTraded)
				if err := _BancorCarbonController.contract.UnpackLog(event, "TokensTraded", log); err != nil {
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

// ParseTokensTraded is a log parse operation binding the contract event 0x95f3b01351225fea0e69a46f68b164c9dea10284f12cd4a907ce66510ab7af6a.
//
// Solidity: event TokensTraded(address indexed trader, address indexed sourceToken, address indexed targetToken, uint256 sourceAmount, uint256 targetAmount, uint128 tradingFeeAmount, bool byTargetAmount)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseTokensTraded(log types.Log) (*BancorCarbonControllerTokensTraded, error) {
	event := new(BancorCarbonControllerTokensTraded)
	if err := _BancorCarbonController.contract.UnpackLog(event, "TokensTraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerTradingFeePPMUpdatedIterator is returned from FilterTradingFeePPMUpdated and is used to iterate over the raw logs and unpacked data for TradingFeePPMUpdated events raised by the BancorCarbonController contract.
type BancorCarbonControllerTradingFeePPMUpdatedIterator struct {
	Event *BancorCarbonControllerTradingFeePPMUpdated // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerTradingFeePPMUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerTradingFeePPMUpdated)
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
		it.Event = new(BancorCarbonControllerTradingFeePPMUpdated)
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
func (it *BancorCarbonControllerTradingFeePPMUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerTradingFeePPMUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerTradingFeePPMUpdated represents a TradingFeePPMUpdated event raised by the BancorCarbonController contract.
type BancorCarbonControllerTradingFeePPMUpdated struct {
	PrevFeePPM uint32
	NewFeePPM  uint32
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterTradingFeePPMUpdated is a free log retrieval operation binding the contract event 0x66db0986e1156e2e747795714bf0301c7e1c695c149a738cb01bcf5cfead8465.
//
// Solidity: event TradingFeePPMUpdated(uint32 prevFeePPM, uint32 newFeePPM)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterTradingFeePPMUpdated(opts *bind.FilterOpts) (*BancorCarbonControllerTradingFeePPMUpdatedIterator, error) {

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "TradingFeePPMUpdated")
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerTradingFeePPMUpdatedIterator{contract: _BancorCarbonController.contract, event: "TradingFeePPMUpdated", logs: logs, sub: sub}, nil
}

// WatchTradingFeePPMUpdated is a free log subscription operation binding the contract event 0x66db0986e1156e2e747795714bf0301c7e1c695c149a738cb01bcf5cfead8465.
//
// Solidity: event TradingFeePPMUpdated(uint32 prevFeePPM, uint32 newFeePPM)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchTradingFeePPMUpdated(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerTradingFeePPMUpdated) (event.Subscription, error) {

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "TradingFeePPMUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerTradingFeePPMUpdated)
				if err := _BancorCarbonController.contract.UnpackLog(event, "TradingFeePPMUpdated", log); err != nil {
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

// ParseTradingFeePPMUpdated is a log parse operation binding the contract event 0x66db0986e1156e2e747795714bf0301c7e1c695c149a738cb01bcf5cfead8465.
//
// Solidity: event TradingFeePPMUpdated(uint32 prevFeePPM, uint32 newFeePPM)
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseTradingFeePPMUpdated(log types.Log) (*BancorCarbonControllerTradingFeePPMUpdated, error) {
	event := new(BancorCarbonControllerTradingFeePPMUpdated)
	if err := _BancorCarbonController.contract.UnpackLog(event, "TradingFeePPMUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorCarbonControllerUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the BancorCarbonController contract.
type BancorCarbonControllerUnpausedIterator struct {
	Event *BancorCarbonControllerUnpaused // Event containing the contract specifics and raw log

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
func (it *BancorCarbonControllerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorCarbonControllerUnpaused)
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
		it.Event = new(BancorCarbonControllerUnpaused)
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
func (it *BancorCarbonControllerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorCarbonControllerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorCarbonControllerUnpaused represents a Unpaused event raised by the BancorCarbonController contract.
type BancorCarbonControllerUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_BancorCarbonController *BancorCarbonControllerFilterer) FilterUnpaused(opts *bind.FilterOpts) (*BancorCarbonControllerUnpausedIterator, error) {

	logs, sub, err := _BancorCarbonController.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &BancorCarbonControllerUnpausedIterator{contract: _BancorCarbonController.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_BancorCarbonController *BancorCarbonControllerFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *BancorCarbonControllerUnpaused) (event.Subscription, error) {

	logs, sub, err := _BancorCarbonController.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorCarbonControllerUnpaused)
				if err := _BancorCarbonController.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_BancorCarbonController *BancorCarbonControllerFilterer) ParseUnpaused(log types.Log) (*BancorCarbonControllerUnpaused, error) {
	event := new(BancorCarbonControllerUnpaused)
	if err := _BancorCarbonController.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
