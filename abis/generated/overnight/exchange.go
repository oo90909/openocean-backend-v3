// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package overnight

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

// ExchangeMintParams is an auto generated low-level Go binding around an user-defined struct.
type ExchangeMintParams struct {
	Asset    common.Address
	Amount   *big.Int
	Referral string
}

// OvernightExchangeMetaData contains all meta data concerning the OvernightExchange contract.
var OvernightExchangeMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"Abroad\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"previousAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"AdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"beacon\",\"type\":\"address\"}],\"name\":\"BeaconUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"blockGetter\",\"type\":\"address\"}],\"name\":\"BlockGetterUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeDenominator\",\"type\":\"uint256\"}],\"name\":\"BuyFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"compensateLoss\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"CompensateLossUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"label\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"referral\",\"type\":\"string\"}],\"name\":\"EventExchange\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"insurance\",\"type\":\"address\"}],\"name\":\"InsuranceUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"mark2market\",\"type\":\"address\"}],\"name\":\"Mark2MarketUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nextPayoutTime\",\"type\":\"uint256\"}],\"name\":\"NextPayoutTime\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"OnNotEnoughLimitRedeemed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oracleLoss\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"OracleLossUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"}],\"name\":\"PaidBuyFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"}],\"name\":\"PaidRedeemFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"delta\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"deltaUsdPlus\",\"type\":\"uint256\"}],\"name\":\"PayoutAbroad\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"profit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newLiquidityIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"excessProfit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"insurancePremium\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"insuranceLoss\",\"type\":\"uint256\"}],\"name\":\"PayoutEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"payoutListener\",\"type\":\"address\"}],\"name\":\"PayoutListenerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nextPayoutTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"payoutPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"payoutTimeRange\",\"type\":\"uint256\"}],\"name\":\"PayoutTimesUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"portfolioManager\",\"type\":\"address\"}],\"name\":\"PortfolioManagerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"ProfitRecipientUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeDenominator\",\"type\":\"uint256\"}],\"name\":\"RedeemFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"usdPlus\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"TokensUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"FISK_FACTOR_DM\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"FREE_RIDER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"LIQ_DELTA_DM\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PORTFOLIO_AGENT_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UNIT_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"abroadMax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"abroadMin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"blockGetter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"buy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"buyFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"buyFeeDenominator\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"changeAdminRoles\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"compensateLoss\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"compensateLossDenominator\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"insurance\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastBlockNumber\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mark2market\",\"outputs\":[{\"internalType\":\"contractIMark2Market\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"referral\",\"type\":\"string\"}],\"internalType\":\"structExchange.MintParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nextPayoutTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oracleLoss\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oracleLossDenominator\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payout\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payoutListener\",\"outputs\":[{\"internalType\":\"contractIPayoutListener\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payoutPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payoutTimeRange\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"portfolioManager\",\"outputs\":[{\"internalType\":\"contractIPortfolioManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"profitRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"redeemFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"redeemFeeDenominator\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_max\",\"type\":\"uint256\"}],\"name\":\"setAbroad\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_blockGetter\",\"type\":\"address\"}],\"name\":\"setBlockGetter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeDenominator\",\"type\":\"uint256\"}],\"name\":\"setBuyFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_compensateLoss\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_denominator\",\"type\":\"uint256\"}],\"name\":\"setCompensateLoss\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_insurance\",\"type\":\"address\"}],\"name\":\"setInsurance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_mark2market\",\"type\":\"address\"}],\"name\":\"setMark2Market\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_oracleLoss\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_denominator\",\"type\":\"uint256\"}],\"name\":\"setOracleLoss\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_payoutListener\",\"type\":\"address\"}],\"name\":\"setPayoutListener\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_nextPayoutTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_payoutPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_payoutTimeRange\",\"type\":\"uint256\"}],\"name\":\"setPayoutTimes\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_portfolioManager\",\"type\":\"address\"}],\"name\":\"setPortfolioManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_profitRecipient\",\"type\":\"address\"}],\"name\":\"setProfitRecipient\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeDenominator\",\"type\":\"uint256\"}],\"name\":\"setRedeemFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_usdPlus\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"setTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"upgradeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usdPlus\",\"outputs\":[{\"internalType\":\"contractUsdPlusToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usdc\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// OvernightExchangeABI is the input ABI used to generate the binding from.
// Deprecated: Use OvernightExchangeMetaData.ABI instead.
var OvernightExchangeABI = OvernightExchangeMetaData.ABI

// OvernightExchange is an auto generated Go binding around an Ethereum contract.
type OvernightExchange struct {
	OvernightExchangeCaller     // Read-only binding to the contract
	OvernightExchangeTransactor // Write-only binding to the contract
	OvernightExchangeFilterer   // Log filterer for contract events
}

// OvernightExchangeCaller is an auto generated read-only Go binding around an Ethereum contract.
type OvernightExchangeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OvernightExchangeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OvernightExchangeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OvernightExchangeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OvernightExchangeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OvernightExchangeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OvernightExchangeSession struct {
	Contract     *OvernightExchange // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// OvernightExchangeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OvernightExchangeCallerSession struct {
	Contract *OvernightExchangeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// OvernightExchangeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OvernightExchangeTransactorSession struct {
	Contract     *OvernightExchangeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// OvernightExchangeRaw is an auto generated low-level Go binding around an Ethereum contract.
type OvernightExchangeRaw struct {
	Contract *OvernightExchange // Generic contract binding to access the raw methods on
}

// OvernightExchangeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OvernightExchangeCallerRaw struct {
	Contract *OvernightExchangeCaller // Generic read-only contract binding to access the raw methods on
}

// OvernightExchangeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OvernightExchangeTransactorRaw struct {
	Contract *OvernightExchangeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOvernightExchange creates a new instance of OvernightExchange, bound to a specific deployed contract.
func NewOvernightExchange(address common.Address, backend bind.ContractBackend) (*OvernightExchange, error) {
	contract, err := bindOvernightExchange(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OvernightExchange{OvernightExchangeCaller: OvernightExchangeCaller{contract: contract}, OvernightExchangeTransactor: OvernightExchangeTransactor{contract: contract}, OvernightExchangeFilterer: OvernightExchangeFilterer{contract: contract}}, nil
}

// NewOvernightExchangeCaller creates a new read-only instance of OvernightExchange, bound to a specific deployed contract.
func NewOvernightExchangeCaller(address common.Address, caller bind.ContractCaller) (*OvernightExchangeCaller, error) {
	contract, err := bindOvernightExchange(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeCaller{contract: contract}, nil
}

// NewOvernightExchangeTransactor creates a new write-only instance of OvernightExchange, bound to a specific deployed contract.
func NewOvernightExchangeTransactor(address common.Address, transactor bind.ContractTransactor) (*OvernightExchangeTransactor, error) {
	contract, err := bindOvernightExchange(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeTransactor{contract: contract}, nil
}

// NewOvernightExchangeFilterer creates a new log filterer instance of OvernightExchange, bound to a specific deployed contract.
func NewOvernightExchangeFilterer(address common.Address, filterer bind.ContractFilterer) (*OvernightExchangeFilterer, error) {
	contract, err := bindOvernightExchange(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeFilterer{contract: contract}, nil
}

// bindOvernightExchange binds a generic wrapper to an already deployed contract.
func bindOvernightExchange(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OvernightExchangeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OvernightExchange *OvernightExchangeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OvernightExchange.Contract.OvernightExchangeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OvernightExchange *OvernightExchangeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.Contract.OvernightExchangeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OvernightExchange *OvernightExchangeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OvernightExchange.Contract.OvernightExchangeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OvernightExchange *OvernightExchangeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OvernightExchange.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OvernightExchange *OvernightExchangeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OvernightExchange *OvernightExchangeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OvernightExchange.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.DEFAULTADMINROLE(&_OvernightExchange.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.DEFAULTADMINROLE(&_OvernightExchange.CallOpts)
}

// FISKFACTORDM is a free data retrieval call binding the contract method 0x771d147e.
//
// Solidity: function FISK_FACTOR_DM() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) FISKFACTORDM(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "FISK_FACTOR_DM")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FISKFACTORDM is a free data retrieval call binding the contract method 0x771d147e.
//
// Solidity: function FISK_FACTOR_DM() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) FISKFACTORDM() (*big.Int, error) {
	return _OvernightExchange.Contract.FISKFACTORDM(&_OvernightExchange.CallOpts)
}

// FISKFACTORDM is a free data retrieval call binding the contract method 0x771d147e.
//
// Solidity: function FISK_FACTOR_DM() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) FISKFACTORDM() (*big.Int, error) {
	return _OvernightExchange.Contract.FISKFACTORDM(&_OvernightExchange.CallOpts)
}

// FREERIDERROLE is a free data retrieval call binding the contract method 0x7559c329.
//
// Solidity: function FREE_RIDER_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCaller) FREERIDERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "FREE_RIDER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// FREERIDERROLE is a free data retrieval call binding the contract method 0x7559c329.
//
// Solidity: function FREE_RIDER_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeSession) FREERIDERROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.FREERIDERROLE(&_OvernightExchange.CallOpts)
}

// FREERIDERROLE is a free data retrieval call binding the contract method 0x7559c329.
//
// Solidity: function FREE_RIDER_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCallerSession) FREERIDERROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.FREERIDERROLE(&_OvernightExchange.CallOpts)
}

// LIQDELTADM is a free data retrieval call binding the contract method 0xd31a1934.
//
// Solidity: function LIQ_DELTA_DM() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) LIQDELTADM(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "LIQ_DELTA_DM")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LIQDELTADM is a free data retrieval call binding the contract method 0xd31a1934.
//
// Solidity: function LIQ_DELTA_DM() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) LIQDELTADM() (*big.Int, error) {
	return _OvernightExchange.Contract.LIQDELTADM(&_OvernightExchange.CallOpts)
}

// LIQDELTADM is a free data retrieval call binding the contract method 0xd31a1934.
//
// Solidity: function LIQ_DELTA_DM() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) LIQDELTADM() (*big.Int, error) {
	return _OvernightExchange.Contract.LIQDELTADM(&_OvernightExchange.CallOpts)
}

// PORTFOLIOAGENTROLE is a free data retrieval call binding the contract method 0x5dbd733a.
//
// Solidity: function PORTFOLIO_AGENT_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCaller) PORTFOLIOAGENTROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "PORTFOLIO_AGENT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PORTFOLIOAGENTROLE is a free data retrieval call binding the contract method 0x5dbd733a.
//
// Solidity: function PORTFOLIO_AGENT_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeSession) PORTFOLIOAGENTROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.PORTFOLIOAGENTROLE(&_OvernightExchange.CallOpts)
}

// PORTFOLIOAGENTROLE is a free data retrieval call binding the contract method 0x5dbd733a.
//
// Solidity: function PORTFOLIO_AGENT_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCallerSession) PORTFOLIOAGENTROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.PORTFOLIOAGENTROLE(&_OvernightExchange.CallOpts)
}

// UNITROLE is a free data retrieval call binding the contract method 0x497d9192.
//
// Solidity: function UNIT_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCaller) UNITROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "UNIT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UNITROLE is a free data retrieval call binding the contract method 0x497d9192.
//
// Solidity: function UNIT_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeSession) UNITROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.UNITROLE(&_OvernightExchange.CallOpts)
}

// UNITROLE is a free data retrieval call binding the contract method 0x497d9192.
//
// Solidity: function UNIT_ROLE() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCallerSession) UNITROLE() ([32]byte, error) {
	return _OvernightExchange.Contract.UNITROLE(&_OvernightExchange.CallOpts)
}

// AbroadMax is a free data retrieval call binding the contract method 0x7c5261d8.
//
// Solidity: function abroadMax() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) AbroadMax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "abroadMax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AbroadMax is a free data retrieval call binding the contract method 0x7c5261d8.
//
// Solidity: function abroadMax() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) AbroadMax() (*big.Int, error) {
	return _OvernightExchange.Contract.AbroadMax(&_OvernightExchange.CallOpts)
}

// AbroadMax is a free data retrieval call binding the contract method 0x7c5261d8.
//
// Solidity: function abroadMax() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) AbroadMax() (*big.Int, error) {
	return _OvernightExchange.Contract.AbroadMax(&_OvernightExchange.CallOpts)
}

// AbroadMin is a free data retrieval call binding the contract method 0x2b78fe78.
//
// Solidity: function abroadMin() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) AbroadMin(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "abroadMin")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AbroadMin is a free data retrieval call binding the contract method 0x2b78fe78.
//
// Solidity: function abroadMin() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) AbroadMin() (*big.Int, error) {
	return _OvernightExchange.Contract.AbroadMin(&_OvernightExchange.CallOpts)
}

// AbroadMin is a free data retrieval call binding the contract method 0x2b78fe78.
//
// Solidity: function abroadMin() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) AbroadMin() (*big.Int, error) {
	return _OvernightExchange.Contract.AbroadMin(&_OvernightExchange.CallOpts)
}

// BlockGetter is a free data retrieval call binding the contract method 0x30205603.
//
// Solidity: function blockGetter() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) BlockGetter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "blockGetter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BlockGetter is a free data retrieval call binding the contract method 0x30205603.
//
// Solidity: function blockGetter() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) BlockGetter() (common.Address, error) {
	return _OvernightExchange.Contract.BlockGetter(&_OvernightExchange.CallOpts)
}

// BlockGetter is a free data retrieval call binding the contract method 0x30205603.
//
// Solidity: function blockGetter() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) BlockGetter() (common.Address, error) {
	return _OvernightExchange.Contract.BlockGetter(&_OvernightExchange.CallOpts)
}

// BuyFee is a free data retrieval call binding the contract method 0x47062402.
//
// Solidity: function buyFee() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) BuyFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "buyFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BuyFee is a free data retrieval call binding the contract method 0x47062402.
//
// Solidity: function buyFee() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) BuyFee() (*big.Int, error) {
	return _OvernightExchange.Contract.BuyFee(&_OvernightExchange.CallOpts)
}

// BuyFee is a free data retrieval call binding the contract method 0x47062402.
//
// Solidity: function buyFee() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) BuyFee() (*big.Int, error) {
	return _OvernightExchange.Contract.BuyFee(&_OvernightExchange.CallOpts)
}

// BuyFeeDenominator is a free data retrieval call binding the contract method 0x62f09895.
//
// Solidity: function buyFeeDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) BuyFeeDenominator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "buyFeeDenominator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BuyFeeDenominator is a free data retrieval call binding the contract method 0x62f09895.
//
// Solidity: function buyFeeDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) BuyFeeDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.BuyFeeDenominator(&_OvernightExchange.CallOpts)
}

// BuyFeeDenominator is a free data retrieval call binding the contract method 0x62f09895.
//
// Solidity: function buyFeeDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) BuyFeeDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.BuyFeeDenominator(&_OvernightExchange.CallOpts)
}

// CompensateLoss is a free data retrieval call binding the contract method 0x25990d63.
//
// Solidity: function compensateLoss() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) CompensateLoss(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "compensateLoss")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CompensateLoss is a free data retrieval call binding the contract method 0x25990d63.
//
// Solidity: function compensateLoss() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) CompensateLoss() (*big.Int, error) {
	return _OvernightExchange.Contract.CompensateLoss(&_OvernightExchange.CallOpts)
}

// CompensateLoss is a free data retrieval call binding the contract method 0x25990d63.
//
// Solidity: function compensateLoss() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) CompensateLoss() (*big.Int, error) {
	return _OvernightExchange.Contract.CompensateLoss(&_OvernightExchange.CallOpts)
}

// CompensateLossDenominator is a free data retrieval call binding the contract method 0x1346c9e7.
//
// Solidity: function compensateLossDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) CompensateLossDenominator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "compensateLossDenominator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CompensateLossDenominator is a free data retrieval call binding the contract method 0x1346c9e7.
//
// Solidity: function compensateLossDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) CompensateLossDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.CompensateLossDenominator(&_OvernightExchange.CallOpts)
}

// CompensateLossDenominator is a free data retrieval call binding the contract method 0x1346c9e7.
//
// Solidity: function compensateLossDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) CompensateLossDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.CompensateLossDenominator(&_OvernightExchange.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_OvernightExchange *OvernightExchangeSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _OvernightExchange.Contract.GetRoleAdmin(&_OvernightExchange.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _OvernightExchange.Contract.GetRoleAdmin(&_OvernightExchange.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_OvernightExchange *OvernightExchangeCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_OvernightExchange *OvernightExchangeSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _OvernightExchange.Contract.HasRole(&_OvernightExchange.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_OvernightExchange *OvernightExchangeCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _OvernightExchange.Contract.HasRole(&_OvernightExchange.CallOpts, role, account)
}

// Insurance is a free data retrieval call binding the contract method 0x89cf3204.
//
// Solidity: function insurance() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) Insurance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "insurance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Insurance is a free data retrieval call binding the contract method 0x89cf3204.
//
// Solidity: function insurance() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) Insurance() (common.Address, error) {
	return _OvernightExchange.Contract.Insurance(&_OvernightExchange.CallOpts)
}

// Insurance is a free data retrieval call binding the contract method 0x89cf3204.
//
// Solidity: function insurance() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) Insurance() (common.Address, error) {
	return _OvernightExchange.Contract.Insurance(&_OvernightExchange.CallOpts)
}

// LastBlockNumber is a free data retrieval call binding the contract method 0x2552317c.
//
// Solidity: function lastBlockNumber() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) LastBlockNumber(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "lastBlockNumber")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastBlockNumber is a free data retrieval call binding the contract method 0x2552317c.
//
// Solidity: function lastBlockNumber() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) LastBlockNumber() (*big.Int, error) {
	return _OvernightExchange.Contract.LastBlockNumber(&_OvernightExchange.CallOpts)
}

// LastBlockNumber is a free data retrieval call binding the contract method 0x2552317c.
//
// Solidity: function lastBlockNumber() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) LastBlockNumber() (*big.Int, error) {
	return _OvernightExchange.Contract.LastBlockNumber(&_OvernightExchange.CallOpts)
}

// Mark2market is a free data retrieval call binding the contract method 0xf6951693.
//
// Solidity: function mark2market() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) Mark2market(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "mark2market")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Mark2market is a free data retrieval call binding the contract method 0xf6951693.
//
// Solidity: function mark2market() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) Mark2market() (common.Address, error) {
	return _OvernightExchange.Contract.Mark2market(&_OvernightExchange.CallOpts)
}

// Mark2market is a free data retrieval call binding the contract method 0xf6951693.
//
// Solidity: function mark2market() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) Mark2market() (common.Address, error) {
	return _OvernightExchange.Contract.Mark2market(&_OvernightExchange.CallOpts)
}

// NextPayoutTime is a free data retrieval call binding the contract method 0x6d8ebaa8.
//
// Solidity: function nextPayoutTime() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) NextPayoutTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "nextPayoutTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NextPayoutTime is a free data retrieval call binding the contract method 0x6d8ebaa8.
//
// Solidity: function nextPayoutTime() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) NextPayoutTime() (*big.Int, error) {
	return _OvernightExchange.Contract.NextPayoutTime(&_OvernightExchange.CallOpts)
}

// NextPayoutTime is a free data retrieval call binding the contract method 0x6d8ebaa8.
//
// Solidity: function nextPayoutTime() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) NextPayoutTime() (*big.Int, error) {
	return _OvernightExchange.Contract.NextPayoutTime(&_OvernightExchange.CallOpts)
}

// OracleLoss is a free data retrieval call binding the contract method 0xe3d9fc28.
//
// Solidity: function oracleLoss() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) OracleLoss(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "oracleLoss")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OracleLoss is a free data retrieval call binding the contract method 0xe3d9fc28.
//
// Solidity: function oracleLoss() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) OracleLoss() (*big.Int, error) {
	return _OvernightExchange.Contract.OracleLoss(&_OvernightExchange.CallOpts)
}

// OracleLoss is a free data retrieval call binding the contract method 0xe3d9fc28.
//
// Solidity: function oracleLoss() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) OracleLoss() (*big.Int, error) {
	return _OvernightExchange.Contract.OracleLoss(&_OvernightExchange.CallOpts)
}

// OracleLossDenominator is a free data retrieval call binding the contract method 0x9d70c129.
//
// Solidity: function oracleLossDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) OracleLossDenominator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "oracleLossDenominator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OracleLossDenominator is a free data retrieval call binding the contract method 0x9d70c129.
//
// Solidity: function oracleLossDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) OracleLossDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.OracleLossDenominator(&_OvernightExchange.CallOpts)
}

// OracleLossDenominator is a free data retrieval call binding the contract method 0x9d70c129.
//
// Solidity: function oracleLossDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) OracleLossDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.OracleLossDenominator(&_OvernightExchange.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OvernightExchange *OvernightExchangeCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OvernightExchange *OvernightExchangeSession) Paused() (bool, error) {
	return _OvernightExchange.Contract.Paused(&_OvernightExchange.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OvernightExchange *OvernightExchangeCallerSession) Paused() (bool, error) {
	return _OvernightExchange.Contract.Paused(&_OvernightExchange.CallOpts)
}

// PayoutListener is a free data retrieval call binding the contract method 0x182531f8.
//
// Solidity: function payoutListener() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) PayoutListener(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "payoutListener")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PayoutListener is a free data retrieval call binding the contract method 0x182531f8.
//
// Solidity: function payoutListener() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) PayoutListener() (common.Address, error) {
	return _OvernightExchange.Contract.PayoutListener(&_OvernightExchange.CallOpts)
}

// PayoutListener is a free data retrieval call binding the contract method 0x182531f8.
//
// Solidity: function payoutListener() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) PayoutListener() (common.Address, error) {
	return _OvernightExchange.Contract.PayoutListener(&_OvernightExchange.CallOpts)
}

// PayoutPeriod is a free data retrieval call binding the contract method 0xce1aa76b.
//
// Solidity: function payoutPeriod() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) PayoutPeriod(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "payoutPeriod")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PayoutPeriod is a free data retrieval call binding the contract method 0xce1aa76b.
//
// Solidity: function payoutPeriod() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) PayoutPeriod() (*big.Int, error) {
	return _OvernightExchange.Contract.PayoutPeriod(&_OvernightExchange.CallOpts)
}

// PayoutPeriod is a free data retrieval call binding the contract method 0xce1aa76b.
//
// Solidity: function payoutPeriod() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) PayoutPeriod() (*big.Int, error) {
	return _OvernightExchange.Contract.PayoutPeriod(&_OvernightExchange.CallOpts)
}

// PayoutTimeRange is a free data retrieval call binding the contract method 0xcecbbc07.
//
// Solidity: function payoutTimeRange() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) PayoutTimeRange(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "payoutTimeRange")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PayoutTimeRange is a free data retrieval call binding the contract method 0xcecbbc07.
//
// Solidity: function payoutTimeRange() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) PayoutTimeRange() (*big.Int, error) {
	return _OvernightExchange.Contract.PayoutTimeRange(&_OvernightExchange.CallOpts)
}

// PayoutTimeRange is a free data retrieval call binding the contract method 0xcecbbc07.
//
// Solidity: function payoutTimeRange() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) PayoutTimeRange() (*big.Int, error) {
	return _OvernightExchange.Contract.PayoutTimeRange(&_OvernightExchange.CallOpts)
}

// PortfolioManager is a free data retrieval call binding the contract method 0x620b75df.
//
// Solidity: function portfolioManager() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) PortfolioManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "portfolioManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PortfolioManager is a free data retrieval call binding the contract method 0x620b75df.
//
// Solidity: function portfolioManager() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) PortfolioManager() (common.Address, error) {
	return _OvernightExchange.Contract.PortfolioManager(&_OvernightExchange.CallOpts)
}

// PortfolioManager is a free data retrieval call binding the contract method 0x620b75df.
//
// Solidity: function portfolioManager() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) PortfolioManager() (common.Address, error) {
	return _OvernightExchange.Contract.PortfolioManager(&_OvernightExchange.CallOpts)
}

// ProfitRecipient is a free data retrieval call binding the contract method 0x7e2bad1e.
//
// Solidity: function profitRecipient() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) ProfitRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "profitRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProfitRecipient is a free data retrieval call binding the contract method 0x7e2bad1e.
//
// Solidity: function profitRecipient() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) ProfitRecipient() (common.Address, error) {
	return _OvernightExchange.Contract.ProfitRecipient(&_OvernightExchange.CallOpts)
}

// ProfitRecipient is a free data retrieval call binding the contract method 0x7e2bad1e.
//
// Solidity: function profitRecipient() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) ProfitRecipient() (common.Address, error) {
	return _OvernightExchange.Contract.ProfitRecipient(&_OvernightExchange.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeSession) ProxiableUUID() ([32]byte, error) {
	return _OvernightExchange.Contract.ProxiableUUID(&_OvernightExchange.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_OvernightExchange *OvernightExchangeCallerSession) ProxiableUUID() ([32]byte, error) {
	return _OvernightExchange.Contract.ProxiableUUID(&_OvernightExchange.CallOpts)
}

// RedeemFee is a free data retrieval call binding the contract method 0x965fa21e.
//
// Solidity: function redeemFee() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) RedeemFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "redeemFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RedeemFee is a free data retrieval call binding the contract method 0x965fa21e.
//
// Solidity: function redeemFee() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) RedeemFee() (*big.Int, error) {
	return _OvernightExchange.Contract.RedeemFee(&_OvernightExchange.CallOpts)
}

// RedeemFee is a free data retrieval call binding the contract method 0x965fa21e.
//
// Solidity: function redeemFee() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) RedeemFee() (*big.Int, error) {
	return _OvernightExchange.Contract.RedeemFee(&_OvernightExchange.CallOpts)
}

// RedeemFeeDenominator is a free data retrieval call binding the contract method 0xc12e90e9.
//
// Solidity: function redeemFeeDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCaller) RedeemFeeDenominator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "redeemFeeDenominator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RedeemFeeDenominator is a free data retrieval call binding the contract method 0xc12e90e9.
//
// Solidity: function redeemFeeDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) RedeemFeeDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.RedeemFeeDenominator(&_OvernightExchange.CallOpts)
}

// RedeemFeeDenominator is a free data retrieval call binding the contract method 0xc12e90e9.
//
// Solidity: function redeemFeeDenominator() view returns(uint256)
func (_OvernightExchange *OvernightExchangeCallerSession) RedeemFeeDenominator() (*big.Int, error) {
	return _OvernightExchange.Contract.RedeemFeeDenominator(&_OvernightExchange.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_OvernightExchange *OvernightExchangeCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_OvernightExchange *OvernightExchangeSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _OvernightExchange.Contract.SupportsInterface(&_OvernightExchange.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_OvernightExchange *OvernightExchangeCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _OvernightExchange.Contract.SupportsInterface(&_OvernightExchange.CallOpts, interfaceId)
}

// UsdPlus is a free data retrieval call binding the contract method 0x514e460a.
//
// Solidity: function usdPlus() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) UsdPlus(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "usdPlus")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UsdPlus is a free data retrieval call binding the contract method 0x514e460a.
//
// Solidity: function usdPlus() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) UsdPlus() (common.Address, error) {
	return _OvernightExchange.Contract.UsdPlus(&_OvernightExchange.CallOpts)
}

// UsdPlus is a free data retrieval call binding the contract method 0x514e460a.
//
// Solidity: function usdPlus() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) UsdPlus() (common.Address, error) {
	return _OvernightExchange.Contract.UsdPlus(&_OvernightExchange.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_OvernightExchange *OvernightExchangeCaller) Usdc(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OvernightExchange.contract.Call(opts, &out, "usdc")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_OvernightExchange *OvernightExchangeSession) Usdc() (common.Address, error) {
	return _OvernightExchange.Contract.Usdc(&_OvernightExchange.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_OvernightExchange *OvernightExchangeCallerSession) Usdc() (common.Address, error) {
	return _OvernightExchange.Contract.Usdc(&_OvernightExchange.CallOpts)
}

// Buy is a paid mutator transaction binding the contract method 0xcce7ec13.
//
// Solidity: function buy(address _asset, uint256 _amount) returns(uint256)
func (_OvernightExchange *OvernightExchangeTransactor) Buy(opts *bind.TransactOpts, _asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "buy", _asset, _amount)
}

// Buy is a paid mutator transaction binding the contract method 0xcce7ec13.
//
// Solidity: function buy(address _asset, uint256 _amount) returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) Buy(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.Buy(&_OvernightExchange.TransactOpts, _asset, _amount)
}

// Buy is a paid mutator transaction binding the contract method 0xcce7ec13.
//
// Solidity: function buy(address _asset, uint256 _amount) returns(uint256)
func (_OvernightExchange *OvernightExchangeTransactorSession) Buy(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.Buy(&_OvernightExchange.TransactOpts, _asset, _amount)
}

// ChangeAdminRoles is a paid mutator transaction binding the contract method 0x5d8658b1.
//
// Solidity: function changeAdminRoles() returns()
func (_OvernightExchange *OvernightExchangeTransactor) ChangeAdminRoles(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "changeAdminRoles")
}

// ChangeAdminRoles is a paid mutator transaction binding the contract method 0x5d8658b1.
//
// Solidity: function changeAdminRoles() returns()
func (_OvernightExchange *OvernightExchangeSession) ChangeAdminRoles() (*types.Transaction, error) {
	return _OvernightExchange.Contract.ChangeAdminRoles(&_OvernightExchange.TransactOpts)
}

// ChangeAdminRoles is a paid mutator transaction binding the contract method 0x5d8658b1.
//
// Solidity: function changeAdminRoles() returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) ChangeAdminRoles() (*types.Transaction, error) {
	return _OvernightExchange.Contract.ChangeAdminRoles(&_OvernightExchange.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.GrantRole(&_OvernightExchange.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.GrantRole(&_OvernightExchange.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_OvernightExchange *OvernightExchangeTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_OvernightExchange *OvernightExchangeSession) Initialize() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Initialize(&_OvernightExchange.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) Initialize() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Initialize(&_OvernightExchange.TransactOpts)
}

// Mint is a paid mutator transaction binding the contract method 0x9629300c.
//
// Solidity: function mint((address,uint256,string) params) returns(uint256)
func (_OvernightExchange *OvernightExchangeTransactor) Mint(opts *bind.TransactOpts, params ExchangeMintParams) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "mint", params)
}

// Mint is a paid mutator transaction binding the contract method 0x9629300c.
//
// Solidity: function mint((address,uint256,string) params) returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) Mint(params ExchangeMintParams) (*types.Transaction, error) {
	return _OvernightExchange.Contract.Mint(&_OvernightExchange.TransactOpts, params)
}

// Mint is a paid mutator transaction binding the contract method 0x9629300c.
//
// Solidity: function mint((address,uint256,string) params) returns(uint256)
func (_OvernightExchange *OvernightExchangeTransactorSession) Mint(params ExchangeMintParams) (*types.Transaction, error) {
	return _OvernightExchange.Contract.Mint(&_OvernightExchange.TransactOpts, params)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OvernightExchange *OvernightExchangeTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OvernightExchange *OvernightExchangeSession) Pause() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Pause(&_OvernightExchange.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) Pause() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Pause(&_OvernightExchange.TransactOpts)
}

// Payout is a paid mutator transaction binding the contract method 0x63bd1d4a.
//
// Solidity: function payout() returns()
func (_OvernightExchange *OvernightExchangeTransactor) Payout(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "payout")
}

// Payout is a paid mutator transaction binding the contract method 0x63bd1d4a.
//
// Solidity: function payout() returns()
func (_OvernightExchange *OvernightExchangeSession) Payout() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Payout(&_OvernightExchange.TransactOpts)
}

// Payout is a paid mutator transaction binding the contract method 0x63bd1d4a.
//
// Solidity: function payout() returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) Payout() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Payout(&_OvernightExchange.TransactOpts)
}

// Redeem is a paid mutator transaction binding the contract method 0x1e9a6950.
//
// Solidity: function redeem(address _asset, uint256 _amount) returns(uint256)
func (_OvernightExchange *OvernightExchangeTransactor) Redeem(opts *bind.TransactOpts, _asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "redeem", _asset, _amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x1e9a6950.
//
// Solidity: function redeem(address _asset, uint256 _amount) returns(uint256)
func (_OvernightExchange *OvernightExchangeSession) Redeem(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.Redeem(&_OvernightExchange.TransactOpts, _asset, _amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x1e9a6950.
//
// Solidity: function redeem(address _asset, uint256 _amount) returns(uint256)
func (_OvernightExchange *OvernightExchangeTransactorSession) Redeem(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.Redeem(&_OvernightExchange.TransactOpts, _asset, _amount)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.RenounceRole(&_OvernightExchange.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.RenounceRole(&_OvernightExchange.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.RevokeRole(&_OvernightExchange.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.RevokeRole(&_OvernightExchange.TransactOpts, role, account)
}

// SetAbroad is a paid mutator transaction binding the contract method 0x9cca16d8.
//
// Solidity: function setAbroad(uint256 _min, uint256 _max) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetAbroad(opts *bind.TransactOpts, _min *big.Int, _max *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setAbroad", _min, _max)
}

// SetAbroad is a paid mutator transaction binding the contract method 0x9cca16d8.
//
// Solidity: function setAbroad(uint256 _min, uint256 _max) returns()
func (_OvernightExchange *OvernightExchangeSession) SetAbroad(_min *big.Int, _max *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetAbroad(&_OvernightExchange.TransactOpts, _min, _max)
}

// SetAbroad is a paid mutator transaction binding the contract method 0x9cca16d8.
//
// Solidity: function setAbroad(uint256 _min, uint256 _max) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetAbroad(_min *big.Int, _max *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetAbroad(&_OvernightExchange.TransactOpts, _min, _max)
}

// SetBlockGetter is a paid mutator transaction binding the contract method 0x8c754ef1.
//
// Solidity: function setBlockGetter(address _blockGetter) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetBlockGetter(opts *bind.TransactOpts, _blockGetter common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setBlockGetter", _blockGetter)
}

// SetBlockGetter is a paid mutator transaction binding the contract method 0x8c754ef1.
//
// Solidity: function setBlockGetter(address _blockGetter) returns()
func (_OvernightExchange *OvernightExchangeSession) SetBlockGetter(_blockGetter common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetBlockGetter(&_OvernightExchange.TransactOpts, _blockGetter)
}

// SetBlockGetter is a paid mutator transaction binding the contract method 0x8c754ef1.
//
// Solidity: function setBlockGetter(address _blockGetter) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetBlockGetter(_blockGetter common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetBlockGetter(&_OvernightExchange.TransactOpts, _blockGetter)
}

// SetBuyFee is a paid mutator transaction binding the contract method 0xfb0ecfa4.
//
// Solidity: function setBuyFee(uint256 _fee, uint256 _feeDenominator) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetBuyFee(opts *bind.TransactOpts, _fee *big.Int, _feeDenominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setBuyFee", _fee, _feeDenominator)
}

// SetBuyFee is a paid mutator transaction binding the contract method 0xfb0ecfa4.
//
// Solidity: function setBuyFee(uint256 _fee, uint256 _feeDenominator) returns()
func (_OvernightExchange *OvernightExchangeSession) SetBuyFee(_fee *big.Int, _feeDenominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetBuyFee(&_OvernightExchange.TransactOpts, _fee, _feeDenominator)
}

// SetBuyFee is a paid mutator transaction binding the contract method 0xfb0ecfa4.
//
// Solidity: function setBuyFee(uint256 _fee, uint256 _feeDenominator) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetBuyFee(_fee *big.Int, _feeDenominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetBuyFee(&_OvernightExchange.TransactOpts, _fee, _feeDenominator)
}

// SetCompensateLoss is a paid mutator transaction binding the contract method 0xbd2160c2.
//
// Solidity: function setCompensateLoss(uint256 _compensateLoss, uint256 _denominator) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetCompensateLoss(opts *bind.TransactOpts, _compensateLoss *big.Int, _denominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setCompensateLoss", _compensateLoss, _denominator)
}

// SetCompensateLoss is a paid mutator transaction binding the contract method 0xbd2160c2.
//
// Solidity: function setCompensateLoss(uint256 _compensateLoss, uint256 _denominator) returns()
func (_OvernightExchange *OvernightExchangeSession) SetCompensateLoss(_compensateLoss *big.Int, _denominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetCompensateLoss(&_OvernightExchange.TransactOpts, _compensateLoss, _denominator)
}

// SetCompensateLoss is a paid mutator transaction binding the contract method 0xbd2160c2.
//
// Solidity: function setCompensateLoss(uint256 _compensateLoss, uint256 _denominator) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetCompensateLoss(_compensateLoss *big.Int, _denominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetCompensateLoss(&_OvernightExchange.TransactOpts, _compensateLoss, _denominator)
}

// SetInsurance is a paid mutator transaction binding the contract method 0x6cd7751f.
//
// Solidity: function setInsurance(address _insurance) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetInsurance(opts *bind.TransactOpts, _insurance common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setInsurance", _insurance)
}

// SetInsurance is a paid mutator transaction binding the contract method 0x6cd7751f.
//
// Solidity: function setInsurance(address _insurance) returns()
func (_OvernightExchange *OvernightExchangeSession) SetInsurance(_insurance common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetInsurance(&_OvernightExchange.TransactOpts, _insurance)
}

// SetInsurance is a paid mutator transaction binding the contract method 0x6cd7751f.
//
// Solidity: function setInsurance(address _insurance) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetInsurance(_insurance common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetInsurance(&_OvernightExchange.TransactOpts, _insurance)
}

// SetMark2Market is a paid mutator transaction binding the contract method 0x37044771.
//
// Solidity: function setMark2Market(address _mark2market) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetMark2Market(opts *bind.TransactOpts, _mark2market common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setMark2Market", _mark2market)
}

// SetMark2Market is a paid mutator transaction binding the contract method 0x37044771.
//
// Solidity: function setMark2Market(address _mark2market) returns()
func (_OvernightExchange *OvernightExchangeSession) SetMark2Market(_mark2market common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetMark2Market(&_OvernightExchange.TransactOpts, _mark2market)
}

// SetMark2Market is a paid mutator transaction binding the contract method 0x37044771.
//
// Solidity: function setMark2Market(address _mark2market) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetMark2Market(_mark2market common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetMark2Market(&_OvernightExchange.TransactOpts, _mark2market)
}

// SetOracleLoss is a paid mutator transaction binding the contract method 0x2d8cc004.
//
// Solidity: function setOracleLoss(uint256 _oracleLoss, uint256 _denominator) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetOracleLoss(opts *bind.TransactOpts, _oracleLoss *big.Int, _denominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setOracleLoss", _oracleLoss, _denominator)
}

// SetOracleLoss is a paid mutator transaction binding the contract method 0x2d8cc004.
//
// Solidity: function setOracleLoss(uint256 _oracleLoss, uint256 _denominator) returns()
func (_OvernightExchange *OvernightExchangeSession) SetOracleLoss(_oracleLoss *big.Int, _denominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetOracleLoss(&_OvernightExchange.TransactOpts, _oracleLoss, _denominator)
}

// SetOracleLoss is a paid mutator transaction binding the contract method 0x2d8cc004.
//
// Solidity: function setOracleLoss(uint256 _oracleLoss, uint256 _denominator) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetOracleLoss(_oracleLoss *big.Int, _denominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetOracleLoss(&_OvernightExchange.TransactOpts, _oracleLoss, _denominator)
}

// SetPayoutListener is a paid mutator transaction binding the contract method 0xa4bb42a1.
//
// Solidity: function setPayoutListener(address _payoutListener) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetPayoutListener(opts *bind.TransactOpts, _payoutListener common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setPayoutListener", _payoutListener)
}

// SetPayoutListener is a paid mutator transaction binding the contract method 0xa4bb42a1.
//
// Solidity: function setPayoutListener(address _payoutListener) returns()
func (_OvernightExchange *OvernightExchangeSession) SetPayoutListener(_payoutListener common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetPayoutListener(&_OvernightExchange.TransactOpts, _payoutListener)
}

// SetPayoutListener is a paid mutator transaction binding the contract method 0xa4bb42a1.
//
// Solidity: function setPayoutListener(address _payoutListener) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetPayoutListener(_payoutListener common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetPayoutListener(&_OvernightExchange.TransactOpts, _payoutListener)
}

// SetPayoutTimes is a paid mutator transaction binding the contract method 0xf3869e8d.
//
// Solidity: function setPayoutTimes(uint256 _nextPayoutTime, uint256 _payoutPeriod, uint256 _payoutTimeRange) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetPayoutTimes(opts *bind.TransactOpts, _nextPayoutTime *big.Int, _payoutPeriod *big.Int, _payoutTimeRange *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setPayoutTimes", _nextPayoutTime, _payoutPeriod, _payoutTimeRange)
}

// SetPayoutTimes is a paid mutator transaction binding the contract method 0xf3869e8d.
//
// Solidity: function setPayoutTimes(uint256 _nextPayoutTime, uint256 _payoutPeriod, uint256 _payoutTimeRange) returns()
func (_OvernightExchange *OvernightExchangeSession) SetPayoutTimes(_nextPayoutTime *big.Int, _payoutPeriod *big.Int, _payoutTimeRange *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetPayoutTimes(&_OvernightExchange.TransactOpts, _nextPayoutTime, _payoutPeriod, _payoutTimeRange)
}

// SetPayoutTimes is a paid mutator transaction binding the contract method 0xf3869e8d.
//
// Solidity: function setPayoutTimes(uint256 _nextPayoutTime, uint256 _payoutPeriod, uint256 _payoutTimeRange) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetPayoutTimes(_nextPayoutTime *big.Int, _payoutPeriod *big.Int, _payoutTimeRange *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetPayoutTimes(&_OvernightExchange.TransactOpts, _nextPayoutTime, _payoutPeriod, _payoutTimeRange)
}

// SetPortfolioManager is a paid mutator transaction binding the contract method 0xa440b21a.
//
// Solidity: function setPortfolioManager(address _portfolioManager) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetPortfolioManager(opts *bind.TransactOpts, _portfolioManager common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setPortfolioManager", _portfolioManager)
}

// SetPortfolioManager is a paid mutator transaction binding the contract method 0xa440b21a.
//
// Solidity: function setPortfolioManager(address _portfolioManager) returns()
func (_OvernightExchange *OvernightExchangeSession) SetPortfolioManager(_portfolioManager common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetPortfolioManager(&_OvernightExchange.TransactOpts, _portfolioManager)
}

// SetPortfolioManager is a paid mutator transaction binding the contract method 0xa440b21a.
//
// Solidity: function setPortfolioManager(address _portfolioManager) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetPortfolioManager(_portfolioManager common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetPortfolioManager(&_OvernightExchange.TransactOpts, _portfolioManager)
}

// SetProfitRecipient is a paid mutator transaction binding the contract method 0x4795084f.
//
// Solidity: function setProfitRecipient(address _profitRecipient) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetProfitRecipient(opts *bind.TransactOpts, _profitRecipient common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setProfitRecipient", _profitRecipient)
}

// SetProfitRecipient is a paid mutator transaction binding the contract method 0x4795084f.
//
// Solidity: function setProfitRecipient(address _profitRecipient) returns()
func (_OvernightExchange *OvernightExchangeSession) SetProfitRecipient(_profitRecipient common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetProfitRecipient(&_OvernightExchange.TransactOpts, _profitRecipient)
}

// SetProfitRecipient is a paid mutator transaction binding the contract method 0x4795084f.
//
// Solidity: function setProfitRecipient(address _profitRecipient) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetProfitRecipient(_profitRecipient common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetProfitRecipient(&_OvernightExchange.TransactOpts, _profitRecipient)
}

// SetRedeemFee is a paid mutator transaction binding the contract method 0xbc56bebf.
//
// Solidity: function setRedeemFee(uint256 _fee, uint256 _feeDenominator) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetRedeemFee(opts *bind.TransactOpts, _fee *big.Int, _feeDenominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setRedeemFee", _fee, _feeDenominator)
}

// SetRedeemFee is a paid mutator transaction binding the contract method 0xbc56bebf.
//
// Solidity: function setRedeemFee(uint256 _fee, uint256 _feeDenominator) returns()
func (_OvernightExchange *OvernightExchangeSession) SetRedeemFee(_fee *big.Int, _feeDenominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetRedeemFee(&_OvernightExchange.TransactOpts, _fee, _feeDenominator)
}

// SetRedeemFee is a paid mutator transaction binding the contract method 0xbc56bebf.
//
// Solidity: function setRedeemFee(uint256 _fee, uint256 _feeDenominator) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetRedeemFee(_fee *big.Int, _feeDenominator *big.Int) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetRedeemFee(&_OvernightExchange.TransactOpts, _fee, _feeDenominator)
}

// SetTokens is a paid mutator transaction binding the contract method 0xcbc7854e.
//
// Solidity: function setTokens(address _usdPlus, address _asset) returns()
func (_OvernightExchange *OvernightExchangeTransactor) SetTokens(opts *bind.TransactOpts, _usdPlus common.Address, _asset common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "setTokens", _usdPlus, _asset)
}

// SetTokens is a paid mutator transaction binding the contract method 0xcbc7854e.
//
// Solidity: function setTokens(address _usdPlus, address _asset) returns()
func (_OvernightExchange *OvernightExchangeSession) SetTokens(_usdPlus common.Address, _asset common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetTokens(&_OvernightExchange.TransactOpts, _usdPlus, _asset)
}

// SetTokens is a paid mutator transaction binding the contract method 0xcbc7854e.
//
// Solidity: function setTokens(address _usdPlus, address _asset) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) SetTokens(_usdPlus common.Address, _asset common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.SetTokens(&_OvernightExchange.TransactOpts, _usdPlus, _asset)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_OvernightExchange *OvernightExchangeTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_OvernightExchange *OvernightExchangeSession) Unpause() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Unpause(&_OvernightExchange.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) Unpause() (*types.Transaction, error) {
	return _OvernightExchange.Contract.Unpause(&_OvernightExchange.TransactOpts)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_OvernightExchange *OvernightExchangeTransactor) UpgradeTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "upgradeTo", newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_OvernightExchange *OvernightExchangeSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.UpgradeTo(&_OvernightExchange.TransactOpts, newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _OvernightExchange.Contract.UpgradeTo(&_OvernightExchange.TransactOpts, newImplementation)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_OvernightExchange *OvernightExchangeTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _OvernightExchange.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_OvernightExchange *OvernightExchangeSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _OvernightExchange.Contract.UpgradeToAndCall(&_OvernightExchange.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_OvernightExchange *OvernightExchangeTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _OvernightExchange.Contract.UpgradeToAndCall(&_OvernightExchange.TransactOpts, newImplementation, data)
}

// OvernightExchangeAbroadIterator is returned from FilterAbroad and is used to iterate over the raw logs and unpacked data for Abroad events raised by the OvernightExchange contract.
type OvernightExchangeAbroadIterator struct {
	Event *OvernightExchangeAbroad // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeAbroadIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeAbroad)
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
		it.Event = new(OvernightExchangeAbroad)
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
func (it *OvernightExchangeAbroadIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeAbroadIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeAbroad represents a Abroad event raised by the OvernightExchange contract.
type OvernightExchangeAbroad struct {
	Min *big.Int
	Max *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterAbroad is a free log retrieval operation binding the contract event 0x164d29c07aa1410447214bda4ceeae682b23796531b6b4d1d674f72953aa7f65.
//
// Solidity: event Abroad(uint256 min, uint256 max)
func (_OvernightExchange *OvernightExchangeFilterer) FilterAbroad(opts *bind.FilterOpts) (*OvernightExchangeAbroadIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "Abroad")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeAbroadIterator{contract: _OvernightExchange.contract, event: "Abroad", logs: logs, sub: sub}, nil
}

// WatchAbroad is a free log subscription operation binding the contract event 0x164d29c07aa1410447214bda4ceeae682b23796531b6b4d1d674f72953aa7f65.
//
// Solidity: event Abroad(uint256 min, uint256 max)
func (_OvernightExchange *OvernightExchangeFilterer) WatchAbroad(opts *bind.WatchOpts, sink chan<- *OvernightExchangeAbroad) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "Abroad")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeAbroad)
				if err := _OvernightExchange.contract.UnpackLog(event, "Abroad", log); err != nil {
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

// ParseAbroad is a log parse operation binding the contract event 0x164d29c07aa1410447214bda4ceeae682b23796531b6b4d1d674f72953aa7f65.
//
// Solidity: event Abroad(uint256 min, uint256 max)
func (_OvernightExchange *OvernightExchangeFilterer) ParseAbroad(log types.Log) (*OvernightExchangeAbroad, error) {
	event := new(OvernightExchangeAbroad)
	if err := _OvernightExchange.contract.UnpackLog(event, "Abroad", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeAdminChangedIterator is returned from FilterAdminChanged and is used to iterate over the raw logs and unpacked data for AdminChanged events raised by the OvernightExchange contract.
type OvernightExchangeAdminChangedIterator struct {
	Event *OvernightExchangeAdminChanged // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeAdminChanged)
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
		it.Event = new(OvernightExchangeAdminChanged)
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
func (it *OvernightExchangeAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeAdminChanged represents a AdminChanged event raised by the OvernightExchange contract.
type OvernightExchangeAdminChanged struct {
	PreviousAdmin common.Address
	NewAdmin      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAdminChanged is a free log retrieval operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_OvernightExchange *OvernightExchangeFilterer) FilterAdminChanged(opts *bind.FilterOpts) (*OvernightExchangeAdminChangedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeAdminChangedIterator{contract: _OvernightExchange.contract, event: "AdminChanged", logs: logs, sub: sub}, nil
}

// WatchAdminChanged is a free log subscription operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_OvernightExchange *OvernightExchangeFilterer) WatchAdminChanged(opts *bind.WatchOpts, sink chan<- *OvernightExchangeAdminChanged) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeAdminChanged)
				if err := _OvernightExchange.contract.UnpackLog(event, "AdminChanged", log); err != nil {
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

// ParseAdminChanged is a log parse operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_OvernightExchange *OvernightExchangeFilterer) ParseAdminChanged(log types.Log) (*OvernightExchangeAdminChanged, error) {
	event := new(OvernightExchangeAdminChanged)
	if err := _OvernightExchange.contract.UnpackLog(event, "AdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeBeaconUpgradedIterator is returned from FilterBeaconUpgraded and is used to iterate over the raw logs and unpacked data for BeaconUpgraded events raised by the OvernightExchange contract.
type OvernightExchangeBeaconUpgradedIterator struct {
	Event *OvernightExchangeBeaconUpgraded // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeBeaconUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeBeaconUpgraded)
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
		it.Event = new(OvernightExchangeBeaconUpgraded)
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
func (it *OvernightExchangeBeaconUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeBeaconUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeBeaconUpgraded represents a BeaconUpgraded event raised by the OvernightExchange contract.
type OvernightExchangeBeaconUpgraded struct {
	Beacon common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBeaconUpgraded is a free log retrieval operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_OvernightExchange *OvernightExchangeFilterer) FilterBeaconUpgraded(opts *bind.FilterOpts, beacon []common.Address) (*OvernightExchangeBeaconUpgradedIterator, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeBeaconUpgradedIterator{contract: _OvernightExchange.contract, event: "BeaconUpgraded", logs: logs, sub: sub}, nil
}

// WatchBeaconUpgraded is a free log subscription operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_OvernightExchange *OvernightExchangeFilterer) WatchBeaconUpgraded(opts *bind.WatchOpts, sink chan<- *OvernightExchangeBeaconUpgraded, beacon []common.Address) (event.Subscription, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeBeaconUpgraded)
				if err := _OvernightExchange.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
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

// ParseBeaconUpgraded is a log parse operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_OvernightExchange *OvernightExchangeFilterer) ParseBeaconUpgraded(log types.Log) (*OvernightExchangeBeaconUpgraded, error) {
	event := new(OvernightExchangeBeaconUpgraded)
	if err := _OvernightExchange.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeBlockGetterUpdatedIterator is returned from FilterBlockGetterUpdated and is used to iterate over the raw logs and unpacked data for BlockGetterUpdated events raised by the OvernightExchange contract.
type OvernightExchangeBlockGetterUpdatedIterator struct {
	Event *OvernightExchangeBlockGetterUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeBlockGetterUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeBlockGetterUpdated)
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
		it.Event = new(OvernightExchangeBlockGetterUpdated)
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
func (it *OvernightExchangeBlockGetterUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeBlockGetterUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeBlockGetterUpdated represents a BlockGetterUpdated event raised by the OvernightExchange contract.
type OvernightExchangeBlockGetterUpdated struct {
	BlockGetter common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterBlockGetterUpdated is a free log retrieval operation binding the contract event 0x2836b367ff6dd5ad0072110d2cabfe7150e1dd4e4571aefaacb20936a2fa2d6a.
//
// Solidity: event BlockGetterUpdated(address blockGetter)
func (_OvernightExchange *OvernightExchangeFilterer) FilterBlockGetterUpdated(opts *bind.FilterOpts) (*OvernightExchangeBlockGetterUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "BlockGetterUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeBlockGetterUpdatedIterator{contract: _OvernightExchange.contract, event: "BlockGetterUpdated", logs: logs, sub: sub}, nil
}

// WatchBlockGetterUpdated is a free log subscription operation binding the contract event 0x2836b367ff6dd5ad0072110d2cabfe7150e1dd4e4571aefaacb20936a2fa2d6a.
//
// Solidity: event BlockGetterUpdated(address blockGetter)
func (_OvernightExchange *OvernightExchangeFilterer) WatchBlockGetterUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeBlockGetterUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "BlockGetterUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeBlockGetterUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "BlockGetterUpdated", log); err != nil {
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

// ParseBlockGetterUpdated is a log parse operation binding the contract event 0x2836b367ff6dd5ad0072110d2cabfe7150e1dd4e4571aefaacb20936a2fa2d6a.
//
// Solidity: event BlockGetterUpdated(address blockGetter)
func (_OvernightExchange *OvernightExchangeFilterer) ParseBlockGetterUpdated(log types.Log) (*OvernightExchangeBlockGetterUpdated, error) {
	event := new(OvernightExchangeBlockGetterUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "BlockGetterUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeBuyFeeUpdatedIterator is returned from FilterBuyFeeUpdated and is used to iterate over the raw logs and unpacked data for BuyFeeUpdated events raised by the OvernightExchange contract.
type OvernightExchangeBuyFeeUpdatedIterator struct {
	Event *OvernightExchangeBuyFeeUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeBuyFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeBuyFeeUpdated)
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
		it.Event = new(OvernightExchangeBuyFeeUpdated)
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
func (it *OvernightExchangeBuyFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeBuyFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeBuyFeeUpdated represents a BuyFeeUpdated event raised by the OvernightExchange contract.
type OvernightExchangeBuyFeeUpdated struct {
	Fee            *big.Int
	FeeDenominator *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBuyFeeUpdated is a free log retrieval operation binding the contract event 0x28e297c7c282931a994191b735b01eaf17558295f761512a7047f4e1b8dc3b0b.
//
// Solidity: event BuyFeeUpdated(uint256 fee, uint256 feeDenominator)
func (_OvernightExchange *OvernightExchangeFilterer) FilterBuyFeeUpdated(opts *bind.FilterOpts) (*OvernightExchangeBuyFeeUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "BuyFeeUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeBuyFeeUpdatedIterator{contract: _OvernightExchange.contract, event: "BuyFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchBuyFeeUpdated is a free log subscription operation binding the contract event 0x28e297c7c282931a994191b735b01eaf17558295f761512a7047f4e1b8dc3b0b.
//
// Solidity: event BuyFeeUpdated(uint256 fee, uint256 feeDenominator)
func (_OvernightExchange *OvernightExchangeFilterer) WatchBuyFeeUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeBuyFeeUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "BuyFeeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeBuyFeeUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "BuyFeeUpdated", log); err != nil {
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

// ParseBuyFeeUpdated is a log parse operation binding the contract event 0x28e297c7c282931a994191b735b01eaf17558295f761512a7047f4e1b8dc3b0b.
//
// Solidity: event BuyFeeUpdated(uint256 fee, uint256 feeDenominator)
func (_OvernightExchange *OvernightExchangeFilterer) ParseBuyFeeUpdated(log types.Log) (*OvernightExchangeBuyFeeUpdated, error) {
	event := new(OvernightExchangeBuyFeeUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "BuyFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeCompensateLossUpdateIterator is returned from FilterCompensateLossUpdate and is used to iterate over the raw logs and unpacked data for CompensateLossUpdate events raised by the OvernightExchange contract.
type OvernightExchangeCompensateLossUpdateIterator struct {
	Event *OvernightExchangeCompensateLossUpdate // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeCompensateLossUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeCompensateLossUpdate)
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
		it.Event = new(OvernightExchangeCompensateLossUpdate)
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
func (it *OvernightExchangeCompensateLossUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeCompensateLossUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeCompensateLossUpdate represents a CompensateLossUpdate event raised by the OvernightExchange contract.
type OvernightExchangeCompensateLossUpdate struct {
	CompensateLoss *big.Int
	Denominator    *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterCompensateLossUpdate is a free log retrieval operation binding the contract event 0x40406e80205f7a30d291067fc0c9c2b1c8715c2e7e8941c5d49feb4dc64f049b.
//
// Solidity: event CompensateLossUpdate(uint256 compensateLoss, uint256 denominator)
func (_OvernightExchange *OvernightExchangeFilterer) FilterCompensateLossUpdate(opts *bind.FilterOpts) (*OvernightExchangeCompensateLossUpdateIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "CompensateLossUpdate")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeCompensateLossUpdateIterator{contract: _OvernightExchange.contract, event: "CompensateLossUpdate", logs: logs, sub: sub}, nil
}

// WatchCompensateLossUpdate is a free log subscription operation binding the contract event 0x40406e80205f7a30d291067fc0c9c2b1c8715c2e7e8941c5d49feb4dc64f049b.
//
// Solidity: event CompensateLossUpdate(uint256 compensateLoss, uint256 denominator)
func (_OvernightExchange *OvernightExchangeFilterer) WatchCompensateLossUpdate(opts *bind.WatchOpts, sink chan<- *OvernightExchangeCompensateLossUpdate) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "CompensateLossUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeCompensateLossUpdate)
				if err := _OvernightExchange.contract.UnpackLog(event, "CompensateLossUpdate", log); err != nil {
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

// ParseCompensateLossUpdate is a log parse operation binding the contract event 0x40406e80205f7a30d291067fc0c9c2b1c8715c2e7e8941c5d49feb4dc64f049b.
//
// Solidity: event CompensateLossUpdate(uint256 compensateLoss, uint256 denominator)
func (_OvernightExchange *OvernightExchangeFilterer) ParseCompensateLossUpdate(log types.Log) (*OvernightExchangeCompensateLossUpdate, error) {
	event := new(OvernightExchangeCompensateLossUpdate)
	if err := _OvernightExchange.contract.UnpackLog(event, "CompensateLossUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeEventExchangeIterator is returned from FilterEventExchange and is used to iterate over the raw logs and unpacked data for EventExchange events raised by the OvernightExchange contract.
type OvernightExchangeEventExchangeIterator struct {
	Event *OvernightExchangeEventExchange // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeEventExchangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeEventExchange)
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
		it.Event = new(OvernightExchangeEventExchange)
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
func (it *OvernightExchangeEventExchangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeEventExchangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeEventExchange represents a EventExchange event raised by the OvernightExchange contract.
type OvernightExchangeEventExchange struct {
	Label    string
	Amount   *big.Int
	Fee      *big.Int
	Sender   common.Address
	Referral string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterEventExchange is a free log retrieval operation binding the contract event 0x5215f03b099407f64e52d76ef2416a46b32915d572e87db5d40282538ed36484.
//
// Solidity: event EventExchange(string label, uint256 amount, uint256 fee, address sender, string referral)
func (_OvernightExchange *OvernightExchangeFilterer) FilterEventExchange(opts *bind.FilterOpts) (*OvernightExchangeEventExchangeIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "EventExchange")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeEventExchangeIterator{contract: _OvernightExchange.contract, event: "EventExchange", logs: logs, sub: sub}, nil
}

// WatchEventExchange is a free log subscription operation binding the contract event 0x5215f03b099407f64e52d76ef2416a46b32915d572e87db5d40282538ed36484.
//
// Solidity: event EventExchange(string label, uint256 amount, uint256 fee, address sender, string referral)
func (_OvernightExchange *OvernightExchangeFilterer) WatchEventExchange(opts *bind.WatchOpts, sink chan<- *OvernightExchangeEventExchange) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "EventExchange")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeEventExchange)
				if err := _OvernightExchange.contract.UnpackLog(event, "EventExchange", log); err != nil {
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

// ParseEventExchange is a log parse operation binding the contract event 0x5215f03b099407f64e52d76ef2416a46b32915d572e87db5d40282538ed36484.
//
// Solidity: event EventExchange(string label, uint256 amount, uint256 fee, address sender, string referral)
func (_OvernightExchange *OvernightExchangeFilterer) ParseEventExchange(log types.Log) (*OvernightExchangeEventExchange, error) {
	event := new(OvernightExchangeEventExchange)
	if err := _OvernightExchange.contract.UnpackLog(event, "EventExchange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the OvernightExchange contract.
type OvernightExchangeInitializedIterator struct {
	Event *OvernightExchangeInitialized // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeInitialized)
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
		it.Event = new(OvernightExchangeInitialized)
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
func (it *OvernightExchangeInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeInitialized represents a Initialized event raised by the OvernightExchange contract.
type OvernightExchangeInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_OvernightExchange *OvernightExchangeFilterer) FilterInitialized(opts *bind.FilterOpts) (*OvernightExchangeInitializedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeInitializedIterator{contract: _OvernightExchange.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_OvernightExchange *OvernightExchangeFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *OvernightExchangeInitialized) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeInitialized)
				if err := _OvernightExchange.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_OvernightExchange *OvernightExchangeFilterer) ParseInitialized(log types.Log) (*OvernightExchangeInitialized, error) {
	event := new(OvernightExchangeInitialized)
	if err := _OvernightExchange.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeInsuranceUpdatedIterator is returned from FilterInsuranceUpdated and is used to iterate over the raw logs and unpacked data for InsuranceUpdated events raised by the OvernightExchange contract.
type OvernightExchangeInsuranceUpdatedIterator struct {
	Event *OvernightExchangeInsuranceUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeInsuranceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeInsuranceUpdated)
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
		it.Event = new(OvernightExchangeInsuranceUpdated)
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
func (it *OvernightExchangeInsuranceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeInsuranceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeInsuranceUpdated represents a InsuranceUpdated event raised by the OvernightExchange contract.
type OvernightExchangeInsuranceUpdated struct {
	Insurance common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterInsuranceUpdated is a free log retrieval operation binding the contract event 0x85a0f0b1d49c1f8eb76d236b1f5cdbb4acb94862ea575640d7399ae8530b0760.
//
// Solidity: event InsuranceUpdated(address insurance)
func (_OvernightExchange *OvernightExchangeFilterer) FilterInsuranceUpdated(opts *bind.FilterOpts) (*OvernightExchangeInsuranceUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "InsuranceUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeInsuranceUpdatedIterator{contract: _OvernightExchange.contract, event: "InsuranceUpdated", logs: logs, sub: sub}, nil
}

// WatchInsuranceUpdated is a free log subscription operation binding the contract event 0x85a0f0b1d49c1f8eb76d236b1f5cdbb4acb94862ea575640d7399ae8530b0760.
//
// Solidity: event InsuranceUpdated(address insurance)
func (_OvernightExchange *OvernightExchangeFilterer) WatchInsuranceUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeInsuranceUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "InsuranceUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeInsuranceUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "InsuranceUpdated", log); err != nil {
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

// ParseInsuranceUpdated is a log parse operation binding the contract event 0x85a0f0b1d49c1f8eb76d236b1f5cdbb4acb94862ea575640d7399ae8530b0760.
//
// Solidity: event InsuranceUpdated(address insurance)
func (_OvernightExchange *OvernightExchangeFilterer) ParseInsuranceUpdated(log types.Log) (*OvernightExchangeInsuranceUpdated, error) {
	event := new(OvernightExchangeInsuranceUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "InsuranceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeMark2MarketUpdatedIterator is returned from FilterMark2MarketUpdated and is used to iterate over the raw logs and unpacked data for Mark2MarketUpdated events raised by the OvernightExchange contract.
type OvernightExchangeMark2MarketUpdatedIterator struct {
	Event *OvernightExchangeMark2MarketUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeMark2MarketUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeMark2MarketUpdated)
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
		it.Event = new(OvernightExchangeMark2MarketUpdated)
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
func (it *OvernightExchangeMark2MarketUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeMark2MarketUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeMark2MarketUpdated represents a Mark2MarketUpdated event raised by the OvernightExchange contract.
type OvernightExchangeMark2MarketUpdated struct {
	Mark2market common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMark2MarketUpdated is a free log retrieval operation binding the contract event 0x2387291c358bb5414b9fdcdfeb40efddb696908065a6533e47bf60b395f7dcfd.
//
// Solidity: event Mark2MarketUpdated(address mark2market)
func (_OvernightExchange *OvernightExchangeFilterer) FilterMark2MarketUpdated(opts *bind.FilterOpts) (*OvernightExchangeMark2MarketUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "Mark2MarketUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeMark2MarketUpdatedIterator{contract: _OvernightExchange.contract, event: "Mark2MarketUpdated", logs: logs, sub: sub}, nil
}

// WatchMark2MarketUpdated is a free log subscription operation binding the contract event 0x2387291c358bb5414b9fdcdfeb40efddb696908065a6533e47bf60b395f7dcfd.
//
// Solidity: event Mark2MarketUpdated(address mark2market)
func (_OvernightExchange *OvernightExchangeFilterer) WatchMark2MarketUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeMark2MarketUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "Mark2MarketUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeMark2MarketUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "Mark2MarketUpdated", log); err != nil {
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

// ParseMark2MarketUpdated is a log parse operation binding the contract event 0x2387291c358bb5414b9fdcdfeb40efddb696908065a6533e47bf60b395f7dcfd.
//
// Solidity: event Mark2MarketUpdated(address mark2market)
func (_OvernightExchange *OvernightExchangeFilterer) ParseMark2MarketUpdated(log types.Log) (*OvernightExchangeMark2MarketUpdated, error) {
	event := new(OvernightExchangeMark2MarketUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "Mark2MarketUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeNextPayoutTimeIterator is returned from FilterNextPayoutTime and is used to iterate over the raw logs and unpacked data for NextPayoutTime events raised by the OvernightExchange contract.
type OvernightExchangeNextPayoutTimeIterator struct {
	Event *OvernightExchangeNextPayoutTime // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeNextPayoutTimeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeNextPayoutTime)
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
		it.Event = new(OvernightExchangeNextPayoutTime)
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
func (it *OvernightExchangeNextPayoutTimeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeNextPayoutTimeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeNextPayoutTime represents a NextPayoutTime event raised by the OvernightExchange contract.
type OvernightExchangeNextPayoutTime struct {
	NextPayoutTime *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterNextPayoutTime is a free log retrieval operation binding the contract event 0x6654b7187a0560c4c326844142156c2adf52738d0a615487e0e2a5cd9823c2c4.
//
// Solidity: event NextPayoutTime(uint256 nextPayoutTime)
func (_OvernightExchange *OvernightExchangeFilterer) FilterNextPayoutTime(opts *bind.FilterOpts) (*OvernightExchangeNextPayoutTimeIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "NextPayoutTime")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeNextPayoutTimeIterator{contract: _OvernightExchange.contract, event: "NextPayoutTime", logs: logs, sub: sub}, nil
}

// WatchNextPayoutTime is a free log subscription operation binding the contract event 0x6654b7187a0560c4c326844142156c2adf52738d0a615487e0e2a5cd9823c2c4.
//
// Solidity: event NextPayoutTime(uint256 nextPayoutTime)
func (_OvernightExchange *OvernightExchangeFilterer) WatchNextPayoutTime(opts *bind.WatchOpts, sink chan<- *OvernightExchangeNextPayoutTime) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "NextPayoutTime")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeNextPayoutTime)
				if err := _OvernightExchange.contract.UnpackLog(event, "NextPayoutTime", log); err != nil {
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

// ParseNextPayoutTime is a log parse operation binding the contract event 0x6654b7187a0560c4c326844142156c2adf52738d0a615487e0e2a5cd9823c2c4.
//
// Solidity: event NextPayoutTime(uint256 nextPayoutTime)
func (_OvernightExchange *OvernightExchangeFilterer) ParseNextPayoutTime(log types.Log) (*OvernightExchangeNextPayoutTime, error) {
	event := new(OvernightExchangeNextPayoutTime)
	if err := _OvernightExchange.contract.UnpackLog(event, "NextPayoutTime", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeOnNotEnoughLimitRedeemedIterator is returned from FilterOnNotEnoughLimitRedeemed and is used to iterate over the raw logs and unpacked data for OnNotEnoughLimitRedeemed events raised by the OvernightExchange contract.
type OvernightExchangeOnNotEnoughLimitRedeemedIterator struct {
	Event *OvernightExchangeOnNotEnoughLimitRedeemed // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeOnNotEnoughLimitRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeOnNotEnoughLimitRedeemed)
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
		it.Event = new(OvernightExchangeOnNotEnoughLimitRedeemed)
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
func (it *OvernightExchangeOnNotEnoughLimitRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeOnNotEnoughLimitRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeOnNotEnoughLimitRedeemed represents a OnNotEnoughLimitRedeemed event raised by the OvernightExchange contract.
type OvernightExchangeOnNotEnoughLimitRedeemed struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOnNotEnoughLimitRedeemed is a free log retrieval operation binding the contract event 0x30322a55c7b6683edf027854413bfb9e4cf2ca88257b35d4d86d3cc5e20983fa.
//
// Solidity: event OnNotEnoughLimitRedeemed(address token, uint256 amount)
func (_OvernightExchange *OvernightExchangeFilterer) FilterOnNotEnoughLimitRedeemed(opts *bind.FilterOpts) (*OvernightExchangeOnNotEnoughLimitRedeemedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "OnNotEnoughLimitRedeemed")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeOnNotEnoughLimitRedeemedIterator{contract: _OvernightExchange.contract, event: "OnNotEnoughLimitRedeemed", logs: logs, sub: sub}, nil
}

// WatchOnNotEnoughLimitRedeemed is a free log subscription operation binding the contract event 0x30322a55c7b6683edf027854413bfb9e4cf2ca88257b35d4d86d3cc5e20983fa.
//
// Solidity: event OnNotEnoughLimitRedeemed(address token, uint256 amount)
func (_OvernightExchange *OvernightExchangeFilterer) WatchOnNotEnoughLimitRedeemed(opts *bind.WatchOpts, sink chan<- *OvernightExchangeOnNotEnoughLimitRedeemed) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "OnNotEnoughLimitRedeemed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeOnNotEnoughLimitRedeemed)
				if err := _OvernightExchange.contract.UnpackLog(event, "OnNotEnoughLimitRedeemed", log); err != nil {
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

// ParseOnNotEnoughLimitRedeemed is a log parse operation binding the contract event 0x30322a55c7b6683edf027854413bfb9e4cf2ca88257b35d4d86d3cc5e20983fa.
//
// Solidity: event OnNotEnoughLimitRedeemed(address token, uint256 amount)
func (_OvernightExchange *OvernightExchangeFilterer) ParseOnNotEnoughLimitRedeemed(log types.Log) (*OvernightExchangeOnNotEnoughLimitRedeemed, error) {
	event := new(OvernightExchangeOnNotEnoughLimitRedeemed)
	if err := _OvernightExchange.contract.UnpackLog(event, "OnNotEnoughLimitRedeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeOracleLossUpdateIterator is returned from FilterOracleLossUpdate and is used to iterate over the raw logs and unpacked data for OracleLossUpdate events raised by the OvernightExchange contract.
type OvernightExchangeOracleLossUpdateIterator struct {
	Event *OvernightExchangeOracleLossUpdate // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeOracleLossUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeOracleLossUpdate)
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
		it.Event = new(OvernightExchangeOracleLossUpdate)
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
func (it *OvernightExchangeOracleLossUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeOracleLossUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeOracleLossUpdate represents a OracleLossUpdate event raised by the OvernightExchange contract.
type OvernightExchangeOracleLossUpdate struct {
	OracleLoss  *big.Int
	Denominator *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterOracleLossUpdate is a free log retrieval operation binding the contract event 0xfd477784a91e10a1a8ac1832d94895eef49a29940452ad3635cc3e8eab77e4b7.
//
// Solidity: event OracleLossUpdate(uint256 oracleLoss, uint256 denominator)
func (_OvernightExchange *OvernightExchangeFilterer) FilterOracleLossUpdate(opts *bind.FilterOpts) (*OvernightExchangeOracleLossUpdateIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "OracleLossUpdate")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeOracleLossUpdateIterator{contract: _OvernightExchange.contract, event: "OracleLossUpdate", logs: logs, sub: sub}, nil
}

// WatchOracleLossUpdate is a free log subscription operation binding the contract event 0xfd477784a91e10a1a8ac1832d94895eef49a29940452ad3635cc3e8eab77e4b7.
//
// Solidity: event OracleLossUpdate(uint256 oracleLoss, uint256 denominator)
func (_OvernightExchange *OvernightExchangeFilterer) WatchOracleLossUpdate(opts *bind.WatchOpts, sink chan<- *OvernightExchangeOracleLossUpdate) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "OracleLossUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeOracleLossUpdate)
				if err := _OvernightExchange.contract.UnpackLog(event, "OracleLossUpdate", log); err != nil {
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

// ParseOracleLossUpdate is a log parse operation binding the contract event 0xfd477784a91e10a1a8ac1832d94895eef49a29940452ad3635cc3e8eab77e4b7.
//
// Solidity: event OracleLossUpdate(uint256 oracleLoss, uint256 denominator)
func (_OvernightExchange *OvernightExchangeFilterer) ParseOracleLossUpdate(log types.Log) (*OvernightExchangeOracleLossUpdate, error) {
	event := new(OvernightExchangeOracleLossUpdate)
	if err := _OvernightExchange.contract.UnpackLog(event, "OracleLossUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePaidBuyFeeIterator is returned from FilterPaidBuyFee and is used to iterate over the raw logs and unpacked data for PaidBuyFee events raised by the OvernightExchange contract.
type OvernightExchangePaidBuyFeeIterator struct {
	Event *OvernightExchangePaidBuyFee // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePaidBuyFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePaidBuyFee)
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
		it.Event = new(OvernightExchangePaidBuyFee)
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
func (it *OvernightExchangePaidBuyFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePaidBuyFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePaidBuyFee represents a PaidBuyFee event raised by the OvernightExchange contract.
type OvernightExchangePaidBuyFee struct {
	Amount    *big.Int
	FeeAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPaidBuyFee is a free log retrieval operation binding the contract event 0xadcdce2403b31a56ae72c878c17b5cd8aaa8f5b92b7fe536355619df57a52387.
//
// Solidity: event PaidBuyFee(uint256 amount, uint256 feeAmount)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPaidBuyFee(opts *bind.FilterOpts) (*OvernightExchangePaidBuyFeeIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PaidBuyFee")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePaidBuyFeeIterator{contract: _OvernightExchange.contract, event: "PaidBuyFee", logs: logs, sub: sub}, nil
}

// WatchPaidBuyFee is a free log subscription operation binding the contract event 0xadcdce2403b31a56ae72c878c17b5cd8aaa8f5b92b7fe536355619df57a52387.
//
// Solidity: event PaidBuyFee(uint256 amount, uint256 feeAmount)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPaidBuyFee(opts *bind.WatchOpts, sink chan<- *OvernightExchangePaidBuyFee) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PaidBuyFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePaidBuyFee)
				if err := _OvernightExchange.contract.UnpackLog(event, "PaidBuyFee", log); err != nil {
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

// ParsePaidBuyFee is a log parse operation binding the contract event 0xadcdce2403b31a56ae72c878c17b5cd8aaa8f5b92b7fe536355619df57a52387.
//
// Solidity: event PaidBuyFee(uint256 amount, uint256 feeAmount)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePaidBuyFee(log types.Log) (*OvernightExchangePaidBuyFee, error) {
	event := new(OvernightExchangePaidBuyFee)
	if err := _OvernightExchange.contract.UnpackLog(event, "PaidBuyFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePaidRedeemFeeIterator is returned from FilterPaidRedeemFee and is used to iterate over the raw logs and unpacked data for PaidRedeemFee events raised by the OvernightExchange contract.
type OvernightExchangePaidRedeemFeeIterator struct {
	Event *OvernightExchangePaidRedeemFee // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePaidRedeemFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePaidRedeemFee)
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
		it.Event = new(OvernightExchangePaidRedeemFee)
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
func (it *OvernightExchangePaidRedeemFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePaidRedeemFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePaidRedeemFee represents a PaidRedeemFee event raised by the OvernightExchange contract.
type OvernightExchangePaidRedeemFee struct {
	Amount    *big.Int
	FeeAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPaidRedeemFee is a free log retrieval operation binding the contract event 0xa95a790e5c54b3292db47a5f1a6ff76b459c701961dfc6c7c88448e7a2b7024d.
//
// Solidity: event PaidRedeemFee(uint256 amount, uint256 feeAmount)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPaidRedeemFee(opts *bind.FilterOpts) (*OvernightExchangePaidRedeemFeeIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PaidRedeemFee")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePaidRedeemFeeIterator{contract: _OvernightExchange.contract, event: "PaidRedeemFee", logs: logs, sub: sub}, nil
}

// WatchPaidRedeemFee is a free log subscription operation binding the contract event 0xa95a790e5c54b3292db47a5f1a6ff76b459c701961dfc6c7c88448e7a2b7024d.
//
// Solidity: event PaidRedeemFee(uint256 amount, uint256 feeAmount)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPaidRedeemFee(opts *bind.WatchOpts, sink chan<- *OvernightExchangePaidRedeemFee) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PaidRedeemFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePaidRedeemFee)
				if err := _OvernightExchange.contract.UnpackLog(event, "PaidRedeemFee", log); err != nil {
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

// ParsePaidRedeemFee is a log parse operation binding the contract event 0xa95a790e5c54b3292db47a5f1a6ff76b459c701961dfc6c7c88448e7a2b7024d.
//
// Solidity: event PaidRedeemFee(uint256 amount, uint256 feeAmount)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePaidRedeemFee(log types.Log) (*OvernightExchangePaidRedeemFee, error) {
	event := new(OvernightExchangePaidRedeemFee)
	if err := _OvernightExchange.contract.UnpackLog(event, "PaidRedeemFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the OvernightExchange contract.
type OvernightExchangePausedIterator struct {
	Event *OvernightExchangePaused // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePaused)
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
		it.Event = new(OvernightExchangePaused)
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
func (it *OvernightExchangePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePaused represents a Paused event raised by the OvernightExchange contract.
type OvernightExchangePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPaused(opts *bind.FilterOpts) (*OvernightExchangePausedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePausedIterator{contract: _OvernightExchange.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *OvernightExchangePaused) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePaused)
				if err := _OvernightExchange.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_OvernightExchange *OvernightExchangeFilterer) ParsePaused(log types.Log) (*OvernightExchangePaused, error) {
	event := new(OvernightExchangePaused)
	if err := _OvernightExchange.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePayoutAbroadIterator is returned from FilterPayoutAbroad and is used to iterate over the raw logs and unpacked data for PayoutAbroad events raised by the OvernightExchange contract.
type OvernightExchangePayoutAbroadIterator struct {
	Event *OvernightExchangePayoutAbroad // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePayoutAbroadIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePayoutAbroad)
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
		it.Event = new(OvernightExchangePayoutAbroad)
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
func (it *OvernightExchangePayoutAbroadIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePayoutAbroadIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePayoutAbroad represents a PayoutAbroad event raised by the OvernightExchange contract.
type OvernightExchangePayoutAbroad struct {
	Delta        *big.Int
	DeltaUsdPlus *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPayoutAbroad is a free log retrieval operation binding the contract event 0x9f35b3f5cda5a9a53bf06364ee7748a81dcc712e1083ab0673499b10efaa8120.
//
// Solidity: event PayoutAbroad(uint256 delta, uint256 deltaUsdPlus)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPayoutAbroad(opts *bind.FilterOpts) (*OvernightExchangePayoutAbroadIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PayoutAbroad")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePayoutAbroadIterator{contract: _OvernightExchange.contract, event: "PayoutAbroad", logs: logs, sub: sub}, nil
}

// WatchPayoutAbroad is a free log subscription operation binding the contract event 0x9f35b3f5cda5a9a53bf06364ee7748a81dcc712e1083ab0673499b10efaa8120.
//
// Solidity: event PayoutAbroad(uint256 delta, uint256 deltaUsdPlus)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPayoutAbroad(opts *bind.WatchOpts, sink chan<- *OvernightExchangePayoutAbroad) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PayoutAbroad")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePayoutAbroad)
				if err := _OvernightExchange.contract.UnpackLog(event, "PayoutAbroad", log); err != nil {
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

// ParsePayoutAbroad is a log parse operation binding the contract event 0x9f35b3f5cda5a9a53bf06364ee7748a81dcc712e1083ab0673499b10efaa8120.
//
// Solidity: event PayoutAbroad(uint256 delta, uint256 deltaUsdPlus)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePayoutAbroad(log types.Log) (*OvernightExchangePayoutAbroad, error) {
	event := new(OvernightExchangePayoutAbroad)
	if err := _OvernightExchange.contract.UnpackLog(event, "PayoutAbroad", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePayoutEventIterator is returned from FilterPayoutEvent and is used to iterate over the raw logs and unpacked data for PayoutEvent events raised by the OvernightExchange contract.
type OvernightExchangePayoutEventIterator struct {
	Event *OvernightExchangePayoutEvent // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePayoutEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePayoutEvent)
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
		it.Event = new(OvernightExchangePayoutEvent)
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
func (it *OvernightExchangePayoutEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePayoutEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePayoutEvent represents a PayoutEvent event raised by the OvernightExchange contract.
type OvernightExchangePayoutEvent struct {
	Profit            *big.Int
	NewLiquidityIndex *big.Int
	ExcessProfit      *big.Int
	InsurancePremium  *big.Int
	InsuranceLoss     *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterPayoutEvent is a free log retrieval operation binding the contract event 0x8dd3783ac3ed2cabfce0fa4347c2cab93b8273171a7e30b28a83147b099c4038.
//
// Solidity: event PayoutEvent(uint256 profit, uint256 newLiquidityIndex, uint256 excessProfit, uint256 insurancePremium, uint256 insuranceLoss)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPayoutEvent(opts *bind.FilterOpts) (*OvernightExchangePayoutEventIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PayoutEvent")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePayoutEventIterator{contract: _OvernightExchange.contract, event: "PayoutEvent", logs: logs, sub: sub}, nil
}

// WatchPayoutEvent is a free log subscription operation binding the contract event 0x8dd3783ac3ed2cabfce0fa4347c2cab93b8273171a7e30b28a83147b099c4038.
//
// Solidity: event PayoutEvent(uint256 profit, uint256 newLiquidityIndex, uint256 excessProfit, uint256 insurancePremium, uint256 insuranceLoss)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPayoutEvent(opts *bind.WatchOpts, sink chan<- *OvernightExchangePayoutEvent) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PayoutEvent")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePayoutEvent)
				if err := _OvernightExchange.contract.UnpackLog(event, "PayoutEvent", log); err != nil {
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

// ParsePayoutEvent is a log parse operation binding the contract event 0x8dd3783ac3ed2cabfce0fa4347c2cab93b8273171a7e30b28a83147b099c4038.
//
// Solidity: event PayoutEvent(uint256 profit, uint256 newLiquidityIndex, uint256 excessProfit, uint256 insurancePremium, uint256 insuranceLoss)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePayoutEvent(log types.Log) (*OvernightExchangePayoutEvent, error) {
	event := new(OvernightExchangePayoutEvent)
	if err := _OvernightExchange.contract.UnpackLog(event, "PayoutEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePayoutListenerUpdatedIterator is returned from FilterPayoutListenerUpdated and is used to iterate over the raw logs and unpacked data for PayoutListenerUpdated events raised by the OvernightExchange contract.
type OvernightExchangePayoutListenerUpdatedIterator struct {
	Event *OvernightExchangePayoutListenerUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePayoutListenerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePayoutListenerUpdated)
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
		it.Event = new(OvernightExchangePayoutListenerUpdated)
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
func (it *OvernightExchangePayoutListenerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePayoutListenerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePayoutListenerUpdated represents a PayoutListenerUpdated event raised by the OvernightExchange contract.
type OvernightExchangePayoutListenerUpdated struct {
	PayoutListener common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterPayoutListenerUpdated is a free log retrieval operation binding the contract event 0xc388495b5a8a549e1885691ef3b8b1cb2b97a91365bbc9f26f488d28caaab84d.
//
// Solidity: event PayoutListenerUpdated(address payoutListener)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPayoutListenerUpdated(opts *bind.FilterOpts) (*OvernightExchangePayoutListenerUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PayoutListenerUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePayoutListenerUpdatedIterator{contract: _OvernightExchange.contract, event: "PayoutListenerUpdated", logs: logs, sub: sub}, nil
}

// WatchPayoutListenerUpdated is a free log subscription operation binding the contract event 0xc388495b5a8a549e1885691ef3b8b1cb2b97a91365bbc9f26f488d28caaab84d.
//
// Solidity: event PayoutListenerUpdated(address payoutListener)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPayoutListenerUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangePayoutListenerUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PayoutListenerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePayoutListenerUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "PayoutListenerUpdated", log); err != nil {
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

// ParsePayoutListenerUpdated is a log parse operation binding the contract event 0xc388495b5a8a549e1885691ef3b8b1cb2b97a91365bbc9f26f488d28caaab84d.
//
// Solidity: event PayoutListenerUpdated(address payoutListener)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePayoutListenerUpdated(log types.Log) (*OvernightExchangePayoutListenerUpdated, error) {
	event := new(OvernightExchangePayoutListenerUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "PayoutListenerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePayoutTimesUpdatedIterator is returned from FilterPayoutTimesUpdated and is used to iterate over the raw logs and unpacked data for PayoutTimesUpdated events raised by the OvernightExchange contract.
type OvernightExchangePayoutTimesUpdatedIterator struct {
	Event *OvernightExchangePayoutTimesUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePayoutTimesUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePayoutTimesUpdated)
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
		it.Event = new(OvernightExchangePayoutTimesUpdated)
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
func (it *OvernightExchangePayoutTimesUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePayoutTimesUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePayoutTimesUpdated represents a PayoutTimesUpdated event raised by the OvernightExchange contract.
type OvernightExchangePayoutTimesUpdated struct {
	NextPayoutTime  *big.Int
	PayoutPeriod    *big.Int
	PayoutTimeRange *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPayoutTimesUpdated is a free log retrieval operation binding the contract event 0x182705f356ea3bbbd12c7b4761586a554d391a7703345f81166bbe3f94644499.
//
// Solidity: event PayoutTimesUpdated(uint256 nextPayoutTime, uint256 payoutPeriod, uint256 payoutTimeRange)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPayoutTimesUpdated(opts *bind.FilterOpts) (*OvernightExchangePayoutTimesUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PayoutTimesUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePayoutTimesUpdatedIterator{contract: _OvernightExchange.contract, event: "PayoutTimesUpdated", logs: logs, sub: sub}, nil
}

// WatchPayoutTimesUpdated is a free log subscription operation binding the contract event 0x182705f356ea3bbbd12c7b4761586a554d391a7703345f81166bbe3f94644499.
//
// Solidity: event PayoutTimesUpdated(uint256 nextPayoutTime, uint256 payoutPeriod, uint256 payoutTimeRange)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPayoutTimesUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangePayoutTimesUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PayoutTimesUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePayoutTimesUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "PayoutTimesUpdated", log); err != nil {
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

// ParsePayoutTimesUpdated is a log parse operation binding the contract event 0x182705f356ea3bbbd12c7b4761586a554d391a7703345f81166bbe3f94644499.
//
// Solidity: event PayoutTimesUpdated(uint256 nextPayoutTime, uint256 payoutPeriod, uint256 payoutTimeRange)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePayoutTimesUpdated(log types.Log) (*OvernightExchangePayoutTimesUpdated, error) {
	event := new(OvernightExchangePayoutTimesUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "PayoutTimesUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangePortfolioManagerUpdatedIterator is returned from FilterPortfolioManagerUpdated and is used to iterate over the raw logs and unpacked data for PortfolioManagerUpdated events raised by the OvernightExchange contract.
type OvernightExchangePortfolioManagerUpdatedIterator struct {
	Event *OvernightExchangePortfolioManagerUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangePortfolioManagerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangePortfolioManagerUpdated)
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
		it.Event = new(OvernightExchangePortfolioManagerUpdated)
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
func (it *OvernightExchangePortfolioManagerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangePortfolioManagerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangePortfolioManagerUpdated represents a PortfolioManagerUpdated event raised by the OvernightExchange contract.
type OvernightExchangePortfolioManagerUpdated struct {
	PortfolioManager common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterPortfolioManagerUpdated is a free log retrieval operation binding the contract event 0xf7b449fcd5cfb7379dcd34cb69428dd9f882033b15be33d83b42d91daa28eeb7.
//
// Solidity: event PortfolioManagerUpdated(address portfolioManager)
func (_OvernightExchange *OvernightExchangeFilterer) FilterPortfolioManagerUpdated(opts *bind.FilterOpts) (*OvernightExchangePortfolioManagerUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "PortfolioManagerUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangePortfolioManagerUpdatedIterator{contract: _OvernightExchange.contract, event: "PortfolioManagerUpdated", logs: logs, sub: sub}, nil
}

// WatchPortfolioManagerUpdated is a free log subscription operation binding the contract event 0xf7b449fcd5cfb7379dcd34cb69428dd9f882033b15be33d83b42d91daa28eeb7.
//
// Solidity: event PortfolioManagerUpdated(address portfolioManager)
func (_OvernightExchange *OvernightExchangeFilterer) WatchPortfolioManagerUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangePortfolioManagerUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "PortfolioManagerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangePortfolioManagerUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "PortfolioManagerUpdated", log); err != nil {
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

// ParsePortfolioManagerUpdated is a log parse operation binding the contract event 0xf7b449fcd5cfb7379dcd34cb69428dd9f882033b15be33d83b42d91daa28eeb7.
//
// Solidity: event PortfolioManagerUpdated(address portfolioManager)
func (_OvernightExchange *OvernightExchangeFilterer) ParsePortfolioManagerUpdated(log types.Log) (*OvernightExchangePortfolioManagerUpdated, error) {
	event := new(OvernightExchangePortfolioManagerUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "PortfolioManagerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeProfitRecipientUpdatedIterator is returned from FilterProfitRecipientUpdated and is used to iterate over the raw logs and unpacked data for ProfitRecipientUpdated events raised by the OvernightExchange contract.
type OvernightExchangeProfitRecipientUpdatedIterator struct {
	Event *OvernightExchangeProfitRecipientUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeProfitRecipientUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeProfitRecipientUpdated)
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
		it.Event = new(OvernightExchangeProfitRecipientUpdated)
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
func (it *OvernightExchangeProfitRecipientUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeProfitRecipientUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeProfitRecipientUpdated represents a ProfitRecipientUpdated event raised by the OvernightExchange contract.
type OvernightExchangeProfitRecipientUpdated struct {
	Recipient common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProfitRecipientUpdated is a free log retrieval operation binding the contract event 0x97519908572e1d17b754081a3fd2ac67644cf8cda617d672983db516e2308e7c.
//
// Solidity: event ProfitRecipientUpdated(address recipient)
func (_OvernightExchange *OvernightExchangeFilterer) FilterProfitRecipientUpdated(opts *bind.FilterOpts) (*OvernightExchangeProfitRecipientUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "ProfitRecipientUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeProfitRecipientUpdatedIterator{contract: _OvernightExchange.contract, event: "ProfitRecipientUpdated", logs: logs, sub: sub}, nil
}

// WatchProfitRecipientUpdated is a free log subscription operation binding the contract event 0x97519908572e1d17b754081a3fd2ac67644cf8cda617d672983db516e2308e7c.
//
// Solidity: event ProfitRecipientUpdated(address recipient)
func (_OvernightExchange *OvernightExchangeFilterer) WatchProfitRecipientUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeProfitRecipientUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "ProfitRecipientUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeProfitRecipientUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "ProfitRecipientUpdated", log); err != nil {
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

// ParseProfitRecipientUpdated is a log parse operation binding the contract event 0x97519908572e1d17b754081a3fd2ac67644cf8cda617d672983db516e2308e7c.
//
// Solidity: event ProfitRecipientUpdated(address recipient)
func (_OvernightExchange *OvernightExchangeFilterer) ParseProfitRecipientUpdated(log types.Log) (*OvernightExchangeProfitRecipientUpdated, error) {
	event := new(OvernightExchangeProfitRecipientUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "ProfitRecipientUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeRedeemFeeUpdatedIterator is returned from FilterRedeemFeeUpdated and is used to iterate over the raw logs and unpacked data for RedeemFeeUpdated events raised by the OvernightExchange contract.
type OvernightExchangeRedeemFeeUpdatedIterator struct {
	Event *OvernightExchangeRedeemFeeUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeRedeemFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeRedeemFeeUpdated)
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
		it.Event = new(OvernightExchangeRedeemFeeUpdated)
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
func (it *OvernightExchangeRedeemFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeRedeemFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeRedeemFeeUpdated represents a RedeemFeeUpdated event raised by the OvernightExchange contract.
type OvernightExchangeRedeemFeeUpdated struct {
	Fee            *big.Int
	FeeDenominator *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterRedeemFeeUpdated is a free log retrieval operation binding the contract event 0x9fb7dbd1f2c1bd33dd68f78a38f699ff1ca487d7a7211ecc7df31d919f52043d.
//
// Solidity: event RedeemFeeUpdated(uint256 fee, uint256 feeDenominator)
func (_OvernightExchange *OvernightExchangeFilterer) FilterRedeemFeeUpdated(opts *bind.FilterOpts) (*OvernightExchangeRedeemFeeUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "RedeemFeeUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeRedeemFeeUpdatedIterator{contract: _OvernightExchange.contract, event: "RedeemFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchRedeemFeeUpdated is a free log subscription operation binding the contract event 0x9fb7dbd1f2c1bd33dd68f78a38f699ff1ca487d7a7211ecc7df31d919f52043d.
//
// Solidity: event RedeemFeeUpdated(uint256 fee, uint256 feeDenominator)
func (_OvernightExchange *OvernightExchangeFilterer) WatchRedeemFeeUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeRedeemFeeUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "RedeemFeeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeRedeemFeeUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "RedeemFeeUpdated", log); err != nil {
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

// ParseRedeemFeeUpdated is a log parse operation binding the contract event 0x9fb7dbd1f2c1bd33dd68f78a38f699ff1ca487d7a7211ecc7df31d919f52043d.
//
// Solidity: event RedeemFeeUpdated(uint256 fee, uint256 feeDenominator)
func (_OvernightExchange *OvernightExchangeFilterer) ParseRedeemFeeUpdated(log types.Log) (*OvernightExchangeRedeemFeeUpdated, error) {
	event := new(OvernightExchangeRedeemFeeUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "RedeemFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the OvernightExchange contract.
type OvernightExchangeRoleAdminChangedIterator struct {
	Event *OvernightExchangeRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeRoleAdminChanged)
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
		it.Event = new(OvernightExchangeRoleAdminChanged)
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
func (it *OvernightExchangeRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeRoleAdminChanged represents a RoleAdminChanged event raised by the OvernightExchange contract.
type OvernightExchangeRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_OvernightExchange *OvernightExchangeFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*OvernightExchangeRoleAdminChangedIterator, error) {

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

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeRoleAdminChangedIterator{contract: _OvernightExchange.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_OvernightExchange *OvernightExchangeFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *OvernightExchangeRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeRoleAdminChanged)
				if err := _OvernightExchange.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_OvernightExchange *OvernightExchangeFilterer) ParseRoleAdminChanged(log types.Log) (*OvernightExchangeRoleAdminChanged, error) {
	event := new(OvernightExchangeRoleAdminChanged)
	if err := _OvernightExchange.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the OvernightExchange contract.
type OvernightExchangeRoleGrantedIterator struct {
	Event *OvernightExchangeRoleGranted // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeRoleGranted)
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
		it.Event = new(OvernightExchangeRoleGranted)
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
func (it *OvernightExchangeRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeRoleGranted represents a RoleGranted event raised by the OvernightExchange contract.
type OvernightExchangeRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_OvernightExchange *OvernightExchangeFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*OvernightExchangeRoleGrantedIterator, error) {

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

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeRoleGrantedIterator{contract: _OvernightExchange.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_OvernightExchange *OvernightExchangeFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *OvernightExchangeRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeRoleGranted)
				if err := _OvernightExchange.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_OvernightExchange *OvernightExchangeFilterer) ParseRoleGranted(log types.Log) (*OvernightExchangeRoleGranted, error) {
	event := new(OvernightExchangeRoleGranted)
	if err := _OvernightExchange.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the OvernightExchange contract.
type OvernightExchangeRoleRevokedIterator struct {
	Event *OvernightExchangeRoleRevoked // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeRoleRevoked)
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
		it.Event = new(OvernightExchangeRoleRevoked)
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
func (it *OvernightExchangeRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeRoleRevoked represents a RoleRevoked event raised by the OvernightExchange contract.
type OvernightExchangeRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_OvernightExchange *OvernightExchangeFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*OvernightExchangeRoleRevokedIterator, error) {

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

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeRoleRevokedIterator{contract: _OvernightExchange.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_OvernightExchange *OvernightExchangeFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *OvernightExchangeRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeRoleRevoked)
				if err := _OvernightExchange.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_OvernightExchange *OvernightExchangeFilterer) ParseRoleRevoked(log types.Log) (*OvernightExchangeRoleRevoked, error) {
	event := new(OvernightExchangeRoleRevoked)
	if err := _OvernightExchange.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeTokensUpdatedIterator is returned from FilterTokensUpdated and is used to iterate over the raw logs and unpacked data for TokensUpdated events raised by the OvernightExchange contract.
type OvernightExchangeTokensUpdatedIterator struct {
	Event *OvernightExchangeTokensUpdated // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeTokensUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeTokensUpdated)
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
		it.Event = new(OvernightExchangeTokensUpdated)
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
func (it *OvernightExchangeTokensUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeTokensUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeTokensUpdated represents a TokensUpdated event raised by the OvernightExchange contract.
type OvernightExchangeTokensUpdated struct {
	UsdPlus common.Address
	Asset   common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTokensUpdated is a free log retrieval operation binding the contract event 0xdcc6331013de89f8c595d5328f0a724194f113cb6f8f2a707b3dff6de13f0d17.
//
// Solidity: event TokensUpdated(address usdPlus, address asset)
func (_OvernightExchange *OvernightExchangeFilterer) FilterTokensUpdated(opts *bind.FilterOpts) (*OvernightExchangeTokensUpdatedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "TokensUpdated")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeTokensUpdatedIterator{contract: _OvernightExchange.contract, event: "TokensUpdated", logs: logs, sub: sub}, nil
}

// WatchTokensUpdated is a free log subscription operation binding the contract event 0xdcc6331013de89f8c595d5328f0a724194f113cb6f8f2a707b3dff6de13f0d17.
//
// Solidity: event TokensUpdated(address usdPlus, address asset)
func (_OvernightExchange *OvernightExchangeFilterer) WatchTokensUpdated(opts *bind.WatchOpts, sink chan<- *OvernightExchangeTokensUpdated) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "TokensUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeTokensUpdated)
				if err := _OvernightExchange.contract.UnpackLog(event, "TokensUpdated", log); err != nil {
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

// ParseTokensUpdated is a log parse operation binding the contract event 0xdcc6331013de89f8c595d5328f0a724194f113cb6f8f2a707b3dff6de13f0d17.
//
// Solidity: event TokensUpdated(address usdPlus, address asset)
func (_OvernightExchange *OvernightExchangeFilterer) ParseTokensUpdated(log types.Log) (*OvernightExchangeTokensUpdated, error) {
	event := new(OvernightExchangeTokensUpdated)
	if err := _OvernightExchange.contract.UnpackLog(event, "TokensUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the OvernightExchange contract.
type OvernightExchangeUnpausedIterator struct {
	Event *OvernightExchangeUnpaused // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeUnpaused)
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
		it.Event = new(OvernightExchangeUnpaused)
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
func (it *OvernightExchangeUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeUnpaused represents a Unpaused event raised by the OvernightExchange contract.
type OvernightExchangeUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OvernightExchange *OvernightExchangeFilterer) FilterUnpaused(opts *bind.FilterOpts) (*OvernightExchangeUnpausedIterator, error) {

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeUnpausedIterator{contract: _OvernightExchange.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OvernightExchange *OvernightExchangeFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *OvernightExchangeUnpaused) (event.Subscription, error) {

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeUnpaused)
				if err := _OvernightExchange.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_OvernightExchange *OvernightExchangeFilterer) ParseUnpaused(log types.Log) (*OvernightExchangeUnpaused, error) {
	event := new(OvernightExchangeUnpaused)
	if err := _OvernightExchange.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OvernightExchangeUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the OvernightExchange contract.
type OvernightExchangeUpgradedIterator struct {
	Event *OvernightExchangeUpgraded // Event containing the contract specifics and raw log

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
func (it *OvernightExchangeUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OvernightExchangeUpgraded)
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
		it.Event = new(OvernightExchangeUpgraded)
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
func (it *OvernightExchangeUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OvernightExchangeUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OvernightExchangeUpgraded represents a Upgraded event raised by the OvernightExchange contract.
type OvernightExchangeUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_OvernightExchange *OvernightExchangeFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*OvernightExchangeUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _OvernightExchange.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &OvernightExchangeUpgradedIterator{contract: _OvernightExchange.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_OvernightExchange *OvernightExchangeFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *OvernightExchangeUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _OvernightExchange.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OvernightExchangeUpgraded)
				if err := _OvernightExchange.contract.UnpackLog(event, "Upgraded", log); err != nil {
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

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_OvernightExchange *OvernightExchangeFilterer) ParseUpgraded(log types.Log) (*OvernightExchangeUpgraded, error) {
	event := new(OvernightExchangeUpgraded)
	if err := _OvernightExchange.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
