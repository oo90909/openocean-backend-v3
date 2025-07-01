// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package dexalot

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

// IPortfolioXFER is an auto generated low-level Go binding around an user-defined struct.
type IPortfolioXFER struct {
	Nonce       uint64
	Transaction uint8
	Trader      [32]byte
	Symbol      [32]byte
	Quantity    *big.Int
	Timestamp   *big.Int
	Customdata  [18]byte
}

// MainnetRFQOrder is an auto generated low-level Go binding around an user-defined struct.
type MainnetRFQOrder struct {
	NonceAndMeta *big.Int
	Expiry       *big.Int
	MakerAsset   common.Address
	TakerAsset   common.Address
	Maker        common.Address
	Taker        common.Address
	MakerAmount  *big.Int
	TakerAmount  *big.Int
}

// MainnetRFQPendingSwap is an auto generated low-level Go binding around an user-defined struct.
type MainnetRFQPendingSwap struct {
	Trader   common.Address
	Quantity *big.Int
	Symbol   [32]byte
}

// MainnetRFQXChainSwap is an auto generated low-level Go binding around an user-defined struct.
type MainnetRFQXChainSwap struct {
	From           [32]byte
	To             [32]byte
	MakerSymbol    [32]byte
	MakerAsset     [32]byte
	TakerAsset     [32]byte
	MakerAmount    *big.Int
	TakerAmount    *big.Int
	Nonce          *big.Int
	Expiry         uint32
	DestChainId    uint32
	BridgeProvider uint8
}

// MainnetRFQMetaData contains all meta data concerning the MainnetRFQ contract.
var MainnetRFQMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"actionName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAddress\",\"type\":\"address\"}],\"name\":\"AddressSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RebalancerWithdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"actionName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"updatedRole\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"updatedAddress\",\"type\":\"address\"}],\"name\":\"RoleUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"nonceAndMeta\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"taker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destTrader\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"destChainId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcAsset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destAsset\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"srcAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"}],\"name\":\"SwapExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonceAndMeta\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"SwapExpired\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"action\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonceAndMeta\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"quantity\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"symbol\",\"type\":\"bytes32\"}],\"indexed\":false,\"internalType\":\"structMainnetRFQ.PendingSwap\",\"name\":\"pendingSwap\",\"type\":\"tuple\"}],\"name\":\"SwapQueue\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newSwapSigner\",\"type\":\"address\"}],\"name\":\"SwapSignerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"nonceAndMeta\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"symbol\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"XChainFinalized\",\"type\":\"event\"},{\"stateMutability\":\"nonpayable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PORTFOLIO_BRIDGE_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REBALANCER_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"VERSION\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"VOLATILITY_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"addAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"addRebalancer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"addVolatilityAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_assets\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchClaimBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"claimBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"completedSwaps\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"expiredSwaps\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_swapSigner\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isAdmin\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isRebalancer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_hash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"}],\"name\":\"isValidSignature\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"nonceAndMeta\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"expiry\",\"type\":\"uint128\"},{\"internalType\":\"address\",\"name\":\"makerAsset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"takerAsset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"taker\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"takerAmount\",\"type\":\"uint256\"}],\"internalType\":\"structMainnetRFQ.Order\",\"name\":\"_order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"_takerAmount\",\"type\":\"uint256\"}],\"name\":\"partialSwap\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"portfolioBridge\",\"outputs\":[{\"internalType\":\"contractIPortfolioBridge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"portfolioMain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"nonce\",\"type\":\"uint64\"},{\"internalType\":\"enumIPortfolio.Tx\",\"name\":\"transaction\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"trader\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"symbol\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"quantity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"bytes18\",\"name\":\"customdata\",\"type\":\"bytes18\"}],\"internalType\":\"structIPortfolio.XFER\",\"name\":\"_xfer\",\"type\":\"tuple\"}],\"name\":\"processXFerPayload\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"removeAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_nonceAndMeta\",\"type\":\"uint256\"}],\"name\":\"removeFromSwapQueue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"removeRebalancer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"removeVolatilityAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_portfolioBridge\",\"type\":\"address\"}],\"name\":\"setPortfolioBridge\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"setPortfolioMain\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"_slipBpsKeys\",\"type\":\"uint256[]\"},{\"internalType\":\"uint24[]\",\"name\":\"_slipBpsPoints\",\"type\":\"uint24[]\"}],\"name\":\"setSlippagePoints\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_swapSigner\",\"type\":\"address\"}],\"name\":\"setSwapSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wrappedToken\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_keepWrapped\",\"type\":\"bool\"}],\"name\":\"setWrapped\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"nonceAndMeta\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"expiry\",\"type\":\"uint128\"},{\"internalType\":\"address\",\"name\":\"makerAsset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"takerAsset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"taker\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"takerAmount\",\"type\":\"uint256\"}],\"internalType\":\"structMainnetRFQ.Order\",\"name\":\"_order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"}],\"name\":\"simpleSwap\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"slippagePoints\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slippageTolerance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"swapQueue\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"quantity\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"symbol\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapSigner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_nonceAndMeta\",\"type\":\"uint256\"}],\"name\":\"updateSwapExpiry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"volatilePairs\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wrappedInfo\",\"outputs\":[{\"internalType\":\"contractIWrappedToken\",\"name\":\"wrappedNative\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"keepWrapped\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"from\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"to\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"makerSymbol\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"makerAsset\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"takerAsset\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"makerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"takerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint96\",\"name\":\"nonce\",\"type\":\"uint96\"},{\"internalType\":\"uint32\",\"name\":\"expiry\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"destChainId\",\"type\":\"uint32\"},{\"internalType\":\"enumIPortfolioBridge.BridgeProvider\",\"name\":\"bridgeProvider\",\"type\":\"uint8\"}],\"internalType\":\"structMainnetRFQ.XChainSwap\",\"name\":\"_order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"}],\"name\":\"xChainSwap\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// MainnetRFQABI is the input ABI used to generate the binding from.
// Deprecated: Use MainnetRFQMetaData.ABI instead.
var MainnetRFQABI = MainnetRFQMetaData.ABI

// MainnetRFQ is an auto generated Go binding around an Ethereum contract.
type MainnetRFQ struct {
	MainnetRFQCaller     // Read-only binding to the contract
	MainnetRFQTransactor // Write-only binding to the contract
	MainnetRFQFilterer   // Log filterer for contract events
}

// MainnetRFQCaller is an auto generated read-only Go binding around an Ethereum contract.
type MainnetRFQCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MainnetRFQTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MainnetRFQTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MainnetRFQFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MainnetRFQFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MainnetRFQSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MainnetRFQSession struct {
	Contract     *MainnetRFQ       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MainnetRFQCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MainnetRFQCallerSession struct {
	Contract *MainnetRFQCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// MainnetRFQTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MainnetRFQTransactorSession struct {
	Contract     *MainnetRFQTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// MainnetRFQRaw is an auto generated low-level Go binding around an Ethereum contract.
type MainnetRFQRaw struct {
	Contract *MainnetRFQ // Generic contract binding to access the raw methods on
}

// MainnetRFQCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MainnetRFQCallerRaw struct {
	Contract *MainnetRFQCaller // Generic read-only contract binding to access the raw methods on
}

// MainnetRFQTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MainnetRFQTransactorRaw struct {
	Contract *MainnetRFQTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMainnetRFQ creates a new instance of MainnetRFQ, bound to a specific deployed contract.
func NewMainnetRFQ(address common.Address, backend bind.ContractBackend) (*MainnetRFQ, error) {
	contract, err := bindMainnetRFQ(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQ{MainnetRFQCaller: MainnetRFQCaller{contract: contract}, MainnetRFQTransactor: MainnetRFQTransactor{contract: contract}, MainnetRFQFilterer: MainnetRFQFilterer{contract: contract}}, nil
}

// NewMainnetRFQCaller creates a new read-only instance of MainnetRFQ, bound to a specific deployed contract.
func NewMainnetRFQCaller(address common.Address, caller bind.ContractCaller) (*MainnetRFQCaller, error) {
	contract, err := bindMainnetRFQ(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQCaller{contract: contract}, nil
}

// NewMainnetRFQTransactor creates a new write-only instance of MainnetRFQ, bound to a specific deployed contract.
func NewMainnetRFQTransactor(address common.Address, transactor bind.ContractTransactor) (*MainnetRFQTransactor, error) {
	contract, err := bindMainnetRFQ(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQTransactor{contract: contract}, nil
}

// NewMainnetRFQFilterer creates a new log filterer instance of MainnetRFQ, bound to a specific deployed contract.
func NewMainnetRFQFilterer(address common.Address, filterer bind.ContractFilterer) (*MainnetRFQFilterer, error) {
	contract, err := bindMainnetRFQ(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQFilterer{contract: contract}, nil
}

// bindMainnetRFQ binds a generic wrapper to an already deployed contract.
func bindMainnetRFQ(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MainnetRFQMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MainnetRFQ *MainnetRFQRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MainnetRFQ.Contract.MainnetRFQCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MainnetRFQ *MainnetRFQRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.MainnetRFQTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MainnetRFQ *MainnetRFQRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.MainnetRFQTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MainnetRFQ *MainnetRFQCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MainnetRFQ.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MainnetRFQ *MainnetRFQTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MainnetRFQ *MainnetRFQTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.DEFAULTADMINROLE(&_MainnetRFQ.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.DEFAULTADMINROLE(&_MainnetRFQ.CallOpts)
}

// PORTFOLIOBRIDGEROLE is a free data retrieval call binding the contract method 0x23fe4b97.
//
// Solidity: function PORTFOLIO_BRIDGE_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCaller) PORTFOLIOBRIDGEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "PORTFOLIO_BRIDGE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PORTFOLIOBRIDGEROLE is a free data retrieval call binding the contract method 0x23fe4b97.
//
// Solidity: function PORTFOLIO_BRIDGE_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQSession) PORTFOLIOBRIDGEROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.PORTFOLIOBRIDGEROLE(&_MainnetRFQ.CallOpts)
}

// PORTFOLIOBRIDGEROLE is a free data retrieval call binding the contract method 0x23fe4b97.
//
// Solidity: function PORTFOLIO_BRIDGE_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCallerSession) PORTFOLIOBRIDGEROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.PORTFOLIOBRIDGEROLE(&_MainnetRFQ.CallOpts)
}

// REBALANCERADMINROLE is a free data retrieval call binding the contract method 0x3111133c.
//
// Solidity: function REBALANCER_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCaller) REBALANCERADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "REBALANCER_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// REBALANCERADMINROLE is a free data retrieval call binding the contract method 0x3111133c.
//
// Solidity: function REBALANCER_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQSession) REBALANCERADMINROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.REBALANCERADMINROLE(&_MainnetRFQ.CallOpts)
}

// REBALANCERADMINROLE is a free data retrieval call binding the contract method 0x3111133c.
//
// Solidity: function REBALANCER_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCallerSession) REBALANCERADMINROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.REBALANCERADMINROLE(&_MainnetRFQ.CallOpts)
}

// VERSION is a free data retrieval call binding the contract method 0xffa1ad74.
//
// Solidity: function VERSION() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCaller) VERSION(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "VERSION")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// VERSION is a free data retrieval call binding the contract method 0xffa1ad74.
//
// Solidity: function VERSION() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQSession) VERSION() ([32]byte, error) {
	return _MainnetRFQ.Contract.VERSION(&_MainnetRFQ.CallOpts)
}

// VERSION is a free data retrieval call binding the contract method 0xffa1ad74.
//
// Solidity: function VERSION() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCallerSession) VERSION() ([32]byte, error) {
	return _MainnetRFQ.Contract.VERSION(&_MainnetRFQ.CallOpts)
}

// VOLATILITYADMINROLE is a free data retrieval call binding the contract method 0xf1f26dcf.
//
// Solidity: function VOLATILITY_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCaller) VOLATILITYADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "VOLATILITY_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// VOLATILITYADMINROLE is a free data retrieval call binding the contract method 0xf1f26dcf.
//
// Solidity: function VOLATILITY_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQSession) VOLATILITYADMINROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.VOLATILITYADMINROLE(&_MainnetRFQ.CallOpts)
}

// VOLATILITYADMINROLE is a free data retrieval call binding the contract method 0xf1f26dcf.
//
// Solidity: function VOLATILITY_ADMIN_ROLE() view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCallerSession) VOLATILITYADMINROLE() ([32]byte, error) {
	return _MainnetRFQ.Contract.VOLATILITYADMINROLE(&_MainnetRFQ.CallOpts)
}

// CompletedSwaps is a free data retrieval call binding the contract method 0xed7df71a.
//
// Solidity: function completedSwaps(uint256 ) view returns(uint256)
func (_MainnetRFQ *MainnetRFQCaller) CompletedSwaps(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "completedSwaps", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CompletedSwaps is a free data retrieval call binding the contract method 0xed7df71a.
//
// Solidity: function completedSwaps(uint256 ) view returns(uint256)
func (_MainnetRFQ *MainnetRFQSession) CompletedSwaps(arg0 *big.Int) (*big.Int, error) {
	return _MainnetRFQ.Contract.CompletedSwaps(&_MainnetRFQ.CallOpts, arg0)
}

// CompletedSwaps is a free data retrieval call binding the contract method 0xed7df71a.
//
// Solidity: function completedSwaps(uint256 ) view returns(uint256)
func (_MainnetRFQ *MainnetRFQCallerSession) CompletedSwaps(arg0 *big.Int) (*big.Int, error) {
	return _MainnetRFQ.Contract.CompletedSwaps(&_MainnetRFQ.CallOpts, arg0)
}

// ExpiredSwaps is a free data retrieval call binding the contract method 0xd4c2c752.
//
// Solidity: function expiredSwaps(uint256 ) view returns(uint256)
func (_MainnetRFQ *MainnetRFQCaller) ExpiredSwaps(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "expiredSwaps", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExpiredSwaps is a free data retrieval call binding the contract method 0xd4c2c752.
//
// Solidity: function expiredSwaps(uint256 ) view returns(uint256)
func (_MainnetRFQ *MainnetRFQSession) ExpiredSwaps(arg0 *big.Int) (*big.Int, error) {
	return _MainnetRFQ.Contract.ExpiredSwaps(&_MainnetRFQ.CallOpts, arg0)
}

// ExpiredSwaps is a free data retrieval call binding the contract method 0xd4c2c752.
//
// Solidity: function expiredSwaps(uint256 ) view returns(uint256)
func (_MainnetRFQ *MainnetRFQCallerSession) ExpiredSwaps(arg0 *big.Int) (*big.Int, error) {
	return _MainnetRFQ.Contract.ExpiredSwaps(&_MainnetRFQ.CallOpts, arg0)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_MainnetRFQ *MainnetRFQSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _MainnetRFQ.Contract.GetRoleAdmin(&_MainnetRFQ.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_MainnetRFQ *MainnetRFQCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _MainnetRFQ.Contract.GetRoleAdmin(&_MainnetRFQ.CallOpts, role)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_MainnetRFQ *MainnetRFQCaller) GetRoleMember(opts *bind.CallOpts, role [32]byte, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "getRoleMember", role, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_MainnetRFQ *MainnetRFQSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _MainnetRFQ.Contract.GetRoleMember(&_MainnetRFQ.CallOpts, role, index)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_MainnetRFQ *MainnetRFQCallerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _MainnetRFQ.Contract.GetRoleMember(&_MainnetRFQ.CallOpts, role, index)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_MainnetRFQ *MainnetRFQCaller) GetRoleMemberCount(opts *bind.CallOpts, role [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "getRoleMemberCount", role)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_MainnetRFQ *MainnetRFQSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _MainnetRFQ.Contract.GetRoleMemberCount(&_MainnetRFQ.CallOpts, role)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_MainnetRFQ *MainnetRFQCallerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _MainnetRFQ.Contract.GetRoleMemberCount(&_MainnetRFQ.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_MainnetRFQ *MainnetRFQCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_MainnetRFQ *MainnetRFQSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _MainnetRFQ.Contract.HasRole(&_MainnetRFQ.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_MainnetRFQ *MainnetRFQCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _MainnetRFQ.Contract.HasRole(&_MainnetRFQ.CallOpts, role, account)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address _address) view returns(bool)
func (_MainnetRFQ *MainnetRFQCaller) IsAdmin(opts *bind.CallOpts, _address common.Address) (bool, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "isAdmin", _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address _address) view returns(bool)
func (_MainnetRFQ *MainnetRFQSession) IsAdmin(_address common.Address) (bool, error) {
	return _MainnetRFQ.Contract.IsAdmin(&_MainnetRFQ.CallOpts, _address)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address _address) view returns(bool)
func (_MainnetRFQ *MainnetRFQCallerSession) IsAdmin(_address common.Address) (bool, error) {
	return _MainnetRFQ.Contract.IsAdmin(&_MainnetRFQ.CallOpts, _address)
}

// IsRebalancer is a free data retrieval call binding the contract method 0x467c9eff.
//
// Solidity: function isRebalancer(address _address) view returns(bool)
func (_MainnetRFQ *MainnetRFQCaller) IsRebalancer(opts *bind.CallOpts, _address common.Address) (bool, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "isRebalancer", _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsRebalancer is a free data retrieval call binding the contract method 0x467c9eff.
//
// Solidity: function isRebalancer(address _address) view returns(bool)
func (_MainnetRFQ *MainnetRFQSession) IsRebalancer(_address common.Address) (bool, error) {
	return _MainnetRFQ.Contract.IsRebalancer(&_MainnetRFQ.CallOpts, _address)
}

// IsRebalancer is a free data retrieval call binding the contract method 0x467c9eff.
//
// Solidity: function isRebalancer(address _address) view returns(bool)
func (_MainnetRFQ *MainnetRFQCallerSession) IsRebalancer(_address common.Address) (bool, error) {
	return _MainnetRFQ.Contract.IsRebalancer(&_MainnetRFQ.CallOpts, _address)
}

// IsValidSignature is a free data retrieval call binding the contract method 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 _hash, bytes _signature) view returns(bytes4)
func (_MainnetRFQ *MainnetRFQCaller) IsValidSignature(opts *bind.CallOpts, _hash [32]byte, _signature []byte) ([4]byte, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "isValidSignature", _hash, _signature)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// IsValidSignature is a free data retrieval call binding the contract method 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 _hash, bytes _signature) view returns(bytes4)
func (_MainnetRFQ *MainnetRFQSession) IsValidSignature(_hash [32]byte, _signature []byte) ([4]byte, error) {
	return _MainnetRFQ.Contract.IsValidSignature(&_MainnetRFQ.CallOpts, _hash, _signature)
}

// IsValidSignature is a free data retrieval call binding the contract method 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 _hash, bytes _signature) view returns(bytes4)
func (_MainnetRFQ *MainnetRFQCallerSession) IsValidSignature(_hash [32]byte, _signature []byte) ([4]byte, error) {
	return _MainnetRFQ.Contract.IsValidSignature(&_MainnetRFQ.CallOpts, _hash, _signature)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_MainnetRFQ *MainnetRFQCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_MainnetRFQ *MainnetRFQSession) Paused() (bool, error) {
	return _MainnetRFQ.Contract.Paused(&_MainnetRFQ.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_MainnetRFQ *MainnetRFQCallerSession) Paused() (bool, error) {
	return _MainnetRFQ.Contract.Paused(&_MainnetRFQ.CallOpts)
}

// PortfolioBridge is a free data retrieval call binding the contract method 0xed6ec96f.
//
// Solidity: function portfolioBridge() view returns(address)
func (_MainnetRFQ *MainnetRFQCaller) PortfolioBridge(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "portfolioBridge")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PortfolioBridge is a free data retrieval call binding the contract method 0xed6ec96f.
//
// Solidity: function portfolioBridge() view returns(address)
func (_MainnetRFQ *MainnetRFQSession) PortfolioBridge() (common.Address, error) {
	return _MainnetRFQ.Contract.PortfolioBridge(&_MainnetRFQ.CallOpts)
}

// PortfolioBridge is a free data retrieval call binding the contract method 0xed6ec96f.
//
// Solidity: function portfolioBridge() view returns(address)
func (_MainnetRFQ *MainnetRFQCallerSession) PortfolioBridge() (common.Address, error) {
	return _MainnetRFQ.Contract.PortfolioBridge(&_MainnetRFQ.CallOpts)
}

// PortfolioMain is a free data retrieval call binding the contract method 0x8c18bdac.
//
// Solidity: function portfolioMain() view returns(address)
func (_MainnetRFQ *MainnetRFQCaller) PortfolioMain(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "portfolioMain")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PortfolioMain is a free data retrieval call binding the contract method 0x8c18bdac.
//
// Solidity: function portfolioMain() view returns(address)
func (_MainnetRFQ *MainnetRFQSession) PortfolioMain() (common.Address, error) {
	return _MainnetRFQ.Contract.PortfolioMain(&_MainnetRFQ.CallOpts)
}

// PortfolioMain is a free data retrieval call binding the contract method 0x8c18bdac.
//
// Solidity: function portfolioMain() view returns(address)
func (_MainnetRFQ *MainnetRFQCallerSession) PortfolioMain() (common.Address, error) {
	return _MainnetRFQ.Contract.PortfolioMain(&_MainnetRFQ.CallOpts)
}

// SlippagePoints is a free data retrieval call binding the contract method 0xbb85695e.
//
// Solidity: function slippagePoints(uint256 ) view returns(uint24)
func (_MainnetRFQ *MainnetRFQCaller) SlippagePoints(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "slippagePoints", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SlippagePoints is a free data retrieval call binding the contract method 0xbb85695e.
//
// Solidity: function slippagePoints(uint256 ) view returns(uint24)
func (_MainnetRFQ *MainnetRFQSession) SlippagePoints(arg0 *big.Int) (*big.Int, error) {
	return _MainnetRFQ.Contract.SlippagePoints(&_MainnetRFQ.CallOpts, arg0)
}

// SlippagePoints is a free data retrieval call binding the contract method 0xbb85695e.
//
// Solidity: function slippagePoints(uint256 ) view returns(uint24)
func (_MainnetRFQ *MainnetRFQCallerSession) SlippagePoints(arg0 *big.Int) (*big.Int, error) {
	return _MainnetRFQ.Contract.SlippagePoints(&_MainnetRFQ.CallOpts, arg0)
}

// SlippageTolerance is a free data retrieval call binding the contract method 0xd03153aa.
//
// Solidity: function slippageTolerance() view returns(uint256)
func (_MainnetRFQ *MainnetRFQCaller) SlippageTolerance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "slippageTolerance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SlippageTolerance is a free data retrieval call binding the contract method 0xd03153aa.
//
// Solidity: function slippageTolerance() view returns(uint256)
func (_MainnetRFQ *MainnetRFQSession) SlippageTolerance() (*big.Int, error) {
	return _MainnetRFQ.Contract.SlippageTolerance(&_MainnetRFQ.CallOpts)
}

// SlippageTolerance is a free data retrieval call binding the contract method 0xd03153aa.
//
// Solidity: function slippageTolerance() view returns(uint256)
func (_MainnetRFQ *MainnetRFQCallerSession) SlippageTolerance() (*big.Int, error) {
	return _MainnetRFQ.Contract.SlippageTolerance(&_MainnetRFQ.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_MainnetRFQ *MainnetRFQCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_MainnetRFQ *MainnetRFQSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _MainnetRFQ.Contract.SupportsInterface(&_MainnetRFQ.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_MainnetRFQ *MainnetRFQCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _MainnetRFQ.Contract.SupportsInterface(&_MainnetRFQ.CallOpts, interfaceId)
}

// SwapQueue is a free data retrieval call binding the contract method 0xb63c7837.
//
// Solidity: function swapQueue(uint256 ) view returns(address trader, uint256 quantity, bytes32 symbol)
func (_MainnetRFQ *MainnetRFQCaller) SwapQueue(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Trader   common.Address
	Quantity *big.Int
	Symbol   [32]byte
}, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "swapQueue", arg0)

	outstruct := new(struct {
		Trader   common.Address
		Quantity *big.Int
		Symbol   [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Trader = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Quantity = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Symbol = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// SwapQueue is a free data retrieval call binding the contract method 0xb63c7837.
//
// Solidity: function swapQueue(uint256 ) view returns(address trader, uint256 quantity, bytes32 symbol)
func (_MainnetRFQ *MainnetRFQSession) SwapQueue(arg0 *big.Int) (struct {
	Trader   common.Address
	Quantity *big.Int
	Symbol   [32]byte
}, error) {
	return _MainnetRFQ.Contract.SwapQueue(&_MainnetRFQ.CallOpts, arg0)
}

// SwapQueue is a free data retrieval call binding the contract method 0xb63c7837.
//
// Solidity: function swapQueue(uint256 ) view returns(address trader, uint256 quantity, bytes32 symbol)
func (_MainnetRFQ *MainnetRFQCallerSession) SwapQueue(arg0 *big.Int) (struct {
	Trader   common.Address
	Quantity *big.Int
	Symbol   [32]byte
}, error) {
	return _MainnetRFQ.Contract.SwapQueue(&_MainnetRFQ.CallOpts, arg0)
}

// SwapSigner is a free data retrieval call binding the contract method 0x822a6572.
//
// Solidity: function swapSigner() view returns(address)
func (_MainnetRFQ *MainnetRFQCaller) SwapSigner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "swapSigner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapSigner is a free data retrieval call binding the contract method 0x822a6572.
//
// Solidity: function swapSigner() view returns(address)
func (_MainnetRFQ *MainnetRFQSession) SwapSigner() (common.Address, error) {
	return _MainnetRFQ.Contract.SwapSigner(&_MainnetRFQ.CallOpts)
}

// SwapSigner is a free data retrieval call binding the contract method 0x822a6572.
//
// Solidity: function swapSigner() view returns(address)
func (_MainnetRFQ *MainnetRFQCallerSession) SwapSigner() (common.Address, error) {
	return _MainnetRFQ.Contract.SwapSigner(&_MainnetRFQ.CallOpts)
}

// VolatilePairs is a free data retrieval call binding the contract method 0xc5e12f32.
//
// Solidity: function volatilePairs() view returns(uint256)
func (_MainnetRFQ *MainnetRFQCaller) VolatilePairs(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "volatilePairs")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VolatilePairs is a free data retrieval call binding the contract method 0xc5e12f32.
//
// Solidity: function volatilePairs() view returns(uint256)
func (_MainnetRFQ *MainnetRFQSession) VolatilePairs() (*big.Int, error) {
	return _MainnetRFQ.Contract.VolatilePairs(&_MainnetRFQ.CallOpts)
}

// VolatilePairs is a free data retrieval call binding the contract method 0xc5e12f32.
//
// Solidity: function volatilePairs() view returns(uint256)
func (_MainnetRFQ *MainnetRFQCallerSession) VolatilePairs() (*big.Int, error) {
	return _MainnetRFQ.Contract.VolatilePairs(&_MainnetRFQ.CallOpts)
}

// WrappedInfo is a free data retrieval call binding the contract method 0xfc66c986.
//
// Solidity: function wrappedInfo() view returns(address wrappedNative, bool keepWrapped)
func (_MainnetRFQ *MainnetRFQCaller) WrappedInfo(opts *bind.CallOpts) (struct {
	WrappedNative common.Address
	KeepWrapped   bool
}, error) {
	var out []interface{}
	err := _MainnetRFQ.contract.Call(opts, &out, "wrappedInfo")

	outstruct := new(struct {
		WrappedNative common.Address
		KeepWrapped   bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.WrappedNative = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.KeepWrapped = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// WrappedInfo is a free data retrieval call binding the contract method 0xfc66c986.
//
// Solidity: function wrappedInfo() view returns(address wrappedNative, bool keepWrapped)
func (_MainnetRFQ *MainnetRFQSession) WrappedInfo() (struct {
	WrappedNative common.Address
	KeepWrapped   bool
}, error) {
	return _MainnetRFQ.Contract.WrappedInfo(&_MainnetRFQ.CallOpts)
}

// WrappedInfo is a free data retrieval call binding the contract method 0xfc66c986.
//
// Solidity: function wrappedInfo() view returns(address wrappedNative, bool keepWrapped)
func (_MainnetRFQ *MainnetRFQCallerSession) WrappedInfo() (struct {
	WrappedNative common.Address
	KeepWrapped   bool
}, error) {
	return _MainnetRFQ.Contract.WrappedInfo(&_MainnetRFQ.CallOpts)
}

// AddAdmin is a paid mutator transaction binding the contract method 0x70480275.
//
// Solidity: function addAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactor) AddAdmin(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "addAdmin", _address)
}

// AddAdmin is a paid mutator transaction binding the contract method 0x70480275.
//
// Solidity: function addAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQSession) AddAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.AddAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// AddAdmin is a paid mutator transaction binding the contract method 0x70480275.
//
// Solidity: function addAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) AddAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.AddAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// AddRebalancer is a paid mutator transaction binding the contract method 0x0c979919.
//
// Solidity: function addRebalancer(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactor) AddRebalancer(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "addRebalancer", _address)
}

// AddRebalancer is a paid mutator transaction binding the contract method 0x0c979919.
//
// Solidity: function addRebalancer(address _address) returns()
func (_MainnetRFQ *MainnetRFQSession) AddRebalancer(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.AddRebalancer(&_MainnetRFQ.TransactOpts, _address)
}

// AddRebalancer is a paid mutator transaction binding the contract method 0x0c979919.
//
// Solidity: function addRebalancer(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) AddRebalancer(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.AddRebalancer(&_MainnetRFQ.TransactOpts, _address)
}

// AddVolatilityAdmin is a paid mutator transaction binding the contract method 0xa309df9a.
//
// Solidity: function addVolatilityAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactor) AddVolatilityAdmin(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "addVolatilityAdmin", _address)
}

// AddVolatilityAdmin is a paid mutator transaction binding the contract method 0xa309df9a.
//
// Solidity: function addVolatilityAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQSession) AddVolatilityAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.AddVolatilityAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// AddVolatilityAdmin is a paid mutator transaction binding the contract method 0xa309df9a.
//
// Solidity: function addVolatilityAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) AddVolatilityAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.AddVolatilityAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// BatchClaimBalance is a paid mutator transaction binding the contract method 0xc1ad7e20.
//
// Solidity: function batchClaimBalance(address[] _assets, uint256[] _amounts) returns()
func (_MainnetRFQ *MainnetRFQTransactor) BatchClaimBalance(opts *bind.TransactOpts, _assets []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "batchClaimBalance", _assets, _amounts)
}

// BatchClaimBalance is a paid mutator transaction binding the contract method 0xc1ad7e20.
//
// Solidity: function batchClaimBalance(address[] _assets, uint256[] _amounts) returns()
func (_MainnetRFQ *MainnetRFQSession) BatchClaimBalance(_assets []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.BatchClaimBalance(&_MainnetRFQ.TransactOpts, _assets, _amounts)
}

// BatchClaimBalance is a paid mutator transaction binding the contract method 0xc1ad7e20.
//
// Solidity: function batchClaimBalance(address[] _assets, uint256[] _amounts) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) BatchClaimBalance(_assets []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.BatchClaimBalance(&_MainnetRFQ.TransactOpts, _assets, _amounts)
}

// ClaimBalance is a paid mutator transaction binding the contract method 0xaa8b38d9.
//
// Solidity: function claimBalance(address _asset, uint256 _amount) returns()
func (_MainnetRFQ *MainnetRFQTransactor) ClaimBalance(opts *bind.TransactOpts, _asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "claimBalance", _asset, _amount)
}

// ClaimBalance is a paid mutator transaction binding the contract method 0xaa8b38d9.
//
// Solidity: function claimBalance(address _asset, uint256 _amount) returns()
func (_MainnetRFQ *MainnetRFQSession) ClaimBalance(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.ClaimBalance(&_MainnetRFQ.TransactOpts, _asset, _amount)
}

// ClaimBalance is a paid mutator transaction binding the contract method 0xaa8b38d9.
//
// Solidity: function claimBalance(address _asset, uint256 _amount) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) ClaimBalance(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.ClaimBalance(&_MainnetRFQ.TransactOpts, _asset, _amount)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.GrantRole(&_MainnetRFQ.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.GrantRole(&_MainnetRFQ.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address _swapSigner) returns()
func (_MainnetRFQ *MainnetRFQTransactor) Initialize(opts *bind.TransactOpts, _swapSigner common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "initialize", _swapSigner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address _swapSigner) returns()
func (_MainnetRFQ *MainnetRFQSession) Initialize(_swapSigner common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Initialize(&_MainnetRFQ.TransactOpts, _swapSigner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address _swapSigner) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) Initialize(_swapSigner common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Initialize(&_MainnetRFQ.TransactOpts, _swapSigner)
}

// PartialSwap is a paid mutator transaction binding the contract method 0x944bda00.
//
// Solidity: function partialSwap((uint256,uint128,address,address,address,address,uint256,uint256) _order, bytes _signature, uint256 _takerAmount) payable returns()
func (_MainnetRFQ *MainnetRFQTransactor) PartialSwap(opts *bind.TransactOpts, _order MainnetRFQOrder, _signature []byte, _takerAmount *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "partialSwap", _order, _signature, _takerAmount)
}

// PartialSwap is a paid mutator transaction binding the contract method 0x944bda00.
//
// Solidity: function partialSwap((uint256,uint128,address,address,address,address,uint256,uint256) _order, bytes _signature, uint256 _takerAmount) payable returns()
func (_MainnetRFQ *MainnetRFQSession) PartialSwap(_order MainnetRFQOrder, _signature []byte, _takerAmount *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.PartialSwap(&_MainnetRFQ.TransactOpts, _order, _signature, _takerAmount)
}

// PartialSwap is a paid mutator transaction binding the contract method 0x944bda00.
//
// Solidity: function partialSwap((uint256,uint128,address,address,address,address,uint256,uint256) _order, bytes _signature, uint256 _takerAmount) payable returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) PartialSwap(_order MainnetRFQOrder, _signature []byte, _takerAmount *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.PartialSwap(&_MainnetRFQ.TransactOpts, _order, _signature, _takerAmount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_MainnetRFQ *MainnetRFQTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_MainnetRFQ *MainnetRFQSession) Pause() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Pause(&_MainnetRFQ.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) Pause() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Pause(&_MainnetRFQ.TransactOpts)
}

// ProcessXFerPayload is a paid mutator transaction binding the contract method 0x6a92b767.
//
// Solidity: function processXFerPayload((uint64,uint8,bytes32,bytes32,uint256,uint256,bytes18) _xfer) returns()
func (_MainnetRFQ *MainnetRFQTransactor) ProcessXFerPayload(opts *bind.TransactOpts, _xfer IPortfolioXFER) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "processXFerPayload", _xfer)
}

// ProcessXFerPayload is a paid mutator transaction binding the contract method 0x6a92b767.
//
// Solidity: function processXFerPayload((uint64,uint8,bytes32,bytes32,uint256,uint256,bytes18) _xfer) returns()
func (_MainnetRFQ *MainnetRFQSession) ProcessXFerPayload(_xfer IPortfolioXFER) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.ProcessXFerPayload(&_MainnetRFQ.TransactOpts, _xfer)
}

// ProcessXFerPayload is a paid mutator transaction binding the contract method 0x6a92b767.
//
// Solidity: function processXFerPayload((uint64,uint8,bytes32,bytes32,uint256,uint256,bytes18) _xfer) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) ProcessXFerPayload(_xfer IPortfolioXFER) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.ProcessXFerPayload(&_MainnetRFQ.TransactOpts, _xfer)
}

// RemoveAdmin is a paid mutator transaction binding the contract method 0x1785f53c.
//
// Solidity: function removeAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactor) RemoveAdmin(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "removeAdmin", _address)
}

// RemoveAdmin is a paid mutator transaction binding the contract method 0x1785f53c.
//
// Solidity: function removeAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQSession) RemoveAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// RemoveAdmin is a paid mutator transaction binding the contract method 0x1785f53c.
//
// Solidity: function removeAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) RemoveAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// RemoveFromSwapQueue is a paid mutator transaction binding the contract method 0xd28f48d3.
//
// Solidity: function removeFromSwapQueue(uint256 _nonceAndMeta) returns()
func (_MainnetRFQ *MainnetRFQTransactor) RemoveFromSwapQueue(opts *bind.TransactOpts, _nonceAndMeta *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "removeFromSwapQueue", _nonceAndMeta)
}

// RemoveFromSwapQueue is a paid mutator transaction binding the contract method 0xd28f48d3.
//
// Solidity: function removeFromSwapQueue(uint256 _nonceAndMeta) returns()
func (_MainnetRFQ *MainnetRFQSession) RemoveFromSwapQueue(_nonceAndMeta *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveFromSwapQueue(&_MainnetRFQ.TransactOpts, _nonceAndMeta)
}

// RemoveFromSwapQueue is a paid mutator transaction binding the contract method 0xd28f48d3.
//
// Solidity: function removeFromSwapQueue(uint256 _nonceAndMeta) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) RemoveFromSwapQueue(_nonceAndMeta *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveFromSwapQueue(&_MainnetRFQ.TransactOpts, _nonceAndMeta)
}

// RemoveRebalancer is a paid mutator transaction binding the contract method 0x43bc4b9a.
//
// Solidity: function removeRebalancer(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactor) RemoveRebalancer(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "removeRebalancer", _address)
}

// RemoveRebalancer is a paid mutator transaction binding the contract method 0x43bc4b9a.
//
// Solidity: function removeRebalancer(address _address) returns()
func (_MainnetRFQ *MainnetRFQSession) RemoveRebalancer(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveRebalancer(&_MainnetRFQ.TransactOpts, _address)
}

// RemoveRebalancer is a paid mutator transaction binding the contract method 0x43bc4b9a.
//
// Solidity: function removeRebalancer(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) RemoveRebalancer(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveRebalancer(&_MainnetRFQ.TransactOpts, _address)
}

// RemoveVolatilityAdmin is a paid mutator transaction binding the contract method 0xc03f2f43.
//
// Solidity: function removeVolatilityAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactor) RemoveVolatilityAdmin(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "removeVolatilityAdmin", _address)
}

// RemoveVolatilityAdmin is a paid mutator transaction binding the contract method 0xc03f2f43.
//
// Solidity: function removeVolatilityAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQSession) RemoveVolatilityAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveVolatilityAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// RemoveVolatilityAdmin is a paid mutator transaction binding the contract method 0xc03f2f43.
//
// Solidity: function removeVolatilityAdmin(address _address) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) RemoveVolatilityAdmin(_address common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RemoveVolatilityAdmin(&_MainnetRFQ.TransactOpts, _address)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RenounceRole(&_MainnetRFQ.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RenounceRole(&_MainnetRFQ.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RevokeRole(&_MainnetRFQ.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.RevokeRole(&_MainnetRFQ.TransactOpts, role, account)
}

// SetPortfolioBridge is a paid mutator transaction binding the contract method 0x756c470a.
//
// Solidity: function setPortfolioBridge(address _portfolioBridge) returns()
func (_MainnetRFQ *MainnetRFQTransactor) SetPortfolioBridge(opts *bind.TransactOpts, _portfolioBridge common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "setPortfolioBridge", _portfolioBridge)
}

// SetPortfolioBridge is a paid mutator transaction binding the contract method 0x756c470a.
//
// Solidity: function setPortfolioBridge(address _portfolioBridge) returns()
func (_MainnetRFQ *MainnetRFQSession) SetPortfolioBridge(_portfolioBridge common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetPortfolioBridge(&_MainnetRFQ.TransactOpts, _portfolioBridge)
}

// SetPortfolioBridge is a paid mutator transaction binding the contract method 0x756c470a.
//
// Solidity: function setPortfolioBridge(address _portfolioBridge) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) SetPortfolioBridge(_portfolioBridge common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetPortfolioBridge(&_MainnetRFQ.TransactOpts, _portfolioBridge)
}

// SetPortfolioMain is a paid mutator transaction binding the contract method 0x94f59fe7.
//
// Solidity: function setPortfolioMain() returns()
func (_MainnetRFQ *MainnetRFQTransactor) SetPortfolioMain(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "setPortfolioMain")
}

// SetPortfolioMain is a paid mutator transaction binding the contract method 0x94f59fe7.
//
// Solidity: function setPortfolioMain() returns()
func (_MainnetRFQ *MainnetRFQSession) SetPortfolioMain() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetPortfolioMain(&_MainnetRFQ.TransactOpts)
}

// SetPortfolioMain is a paid mutator transaction binding the contract method 0x94f59fe7.
//
// Solidity: function setPortfolioMain() returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) SetPortfolioMain() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetPortfolioMain(&_MainnetRFQ.TransactOpts)
}

// SetSlippagePoints is a paid mutator transaction binding the contract method 0xb6a217a3.
//
// Solidity: function setSlippagePoints(uint256[] _slipBpsKeys, uint24[] _slipBpsPoints) returns()
func (_MainnetRFQ *MainnetRFQTransactor) SetSlippagePoints(opts *bind.TransactOpts, _slipBpsKeys []*big.Int, _slipBpsPoints []*big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "setSlippagePoints", _slipBpsKeys, _slipBpsPoints)
}

// SetSlippagePoints is a paid mutator transaction binding the contract method 0xb6a217a3.
//
// Solidity: function setSlippagePoints(uint256[] _slipBpsKeys, uint24[] _slipBpsPoints) returns()
func (_MainnetRFQ *MainnetRFQSession) SetSlippagePoints(_slipBpsKeys []*big.Int, _slipBpsPoints []*big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetSlippagePoints(&_MainnetRFQ.TransactOpts, _slipBpsKeys, _slipBpsPoints)
}

// SetSlippagePoints is a paid mutator transaction binding the contract method 0xb6a217a3.
//
// Solidity: function setSlippagePoints(uint256[] _slipBpsKeys, uint24[] _slipBpsPoints) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) SetSlippagePoints(_slipBpsKeys []*big.Int, _slipBpsPoints []*big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetSlippagePoints(&_MainnetRFQ.TransactOpts, _slipBpsKeys, _slipBpsPoints)
}

// SetSwapSigner is a paid mutator transaction binding the contract method 0x80ca29f4.
//
// Solidity: function setSwapSigner(address _swapSigner) returns()
func (_MainnetRFQ *MainnetRFQTransactor) SetSwapSigner(opts *bind.TransactOpts, _swapSigner common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "setSwapSigner", _swapSigner)
}

// SetSwapSigner is a paid mutator transaction binding the contract method 0x80ca29f4.
//
// Solidity: function setSwapSigner(address _swapSigner) returns()
func (_MainnetRFQ *MainnetRFQSession) SetSwapSigner(_swapSigner common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetSwapSigner(&_MainnetRFQ.TransactOpts, _swapSigner)
}

// SetSwapSigner is a paid mutator transaction binding the contract method 0x80ca29f4.
//
// Solidity: function setSwapSigner(address _swapSigner) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) SetSwapSigner(_swapSigner common.Address) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetSwapSigner(&_MainnetRFQ.TransactOpts, _swapSigner)
}

// SetWrapped is a paid mutator transaction binding the contract method 0xeadfa1f8.
//
// Solidity: function setWrapped(address _wrappedToken, bool _keepWrapped) returns()
func (_MainnetRFQ *MainnetRFQTransactor) SetWrapped(opts *bind.TransactOpts, _wrappedToken common.Address, _keepWrapped bool) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "setWrapped", _wrappedToken, _keepWrapped)
}

// SetWrapped is a paid mutator transaction binding the contract method 0xeadfa1f8.
//
// Solidity: function setWrapped(address _wrappedToken, bool _keepWrapped) returns()
func (_MainnetRFQ *MainnetRFQSession) SetWrapped(_wrappedToken common.Address, _keepWrapped bool) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetWrapped(&_MainnetRFQ.TransactOpts, _wrappedToken, _keepWrapped)
}

// SetWrapped is a paid mutator transaction binding the contract method 0xeadfa1f8.
//
// Solidity: function setWrapped(address _wrappedToken, bool _keepWrapped) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) SetWrapped(_wrappedToken common.Address, _keepWrapped bool) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SetWrapped(&_MainnetRFQ.TransactOpts, _wrappedToken, _keepWrapped)
}

// SimpleSwap is a paid mutator transaction binding the contract method 0x6c75d6f5.
//
// Solidity: function simpleSwap((uint256,uint128,address,address,address,address,uint256,uint256) _order, bytes _signature) payable returns()
func (_MainnetRFQ *MainnetRFQTransactor) SimpleSwap(opts *bind.TransactOpts, _order MainnetRFQOrder, _signature []byte) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "simpleSwap", _order, _signature)
}

// SimpleSwap is a paid mutator transaction binding the contract method 0x6c75d6f5.
//
// Solidity: function simpleSwap((uint256,uint128,address,address,address,address,uint256,uint256) _order, bytes _signature) payable returns()
func (_MainnetRFQ *MainnetRFQSession) SimpleSwap(_order MainnetRFQOrder, _signature []byte) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SimpleSwap(&_MainnetRFQ.TransactOpts, _order, _signature)
}

// SimpleSwap is a paid mutator transaction binding the contract method 0x6c75d6f5.
//
// Solidity: function simpleSwap((uint256,uint128,address,address,address,address,uint256,uint256) _order, bytes _signature) payable returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) SimpleSwap(_order MainnetRFQOrder, _signature []byte) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.SimpleSwap(&_MainnetRFQ.TransactOpts, _order, _signature)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_MainnetRFQ *MainnetRFQTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_MainnetRFQ *MainnetRFQSession) Unpause() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Unpause(&_MainnetRFQ.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) Unpause() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Unpause(&_MainnetRFQ.TransactOpts)
}

// UpdateSwapExpiry is a paid mutator transaction binding the contract method 0x009310ba.
//
// Solidity: function updateSwapExpiry(uint256 _nonceAndMeta) returns()
func (_MainnetRFQ *MainnetRFQTransactor) UpdateSwapExpiry(opts *bind.TransactOpts, _nonceAndMeta *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "updateSwapExpiry", _nonceAndMeta)
}

// UpdateSwapExpiry is a paid mutator transaction binding the contract method 0x009310ba.
//
// Solidity: function updateSwapExpiry(uint256 _nonceAndMeta) returns()
func (_MainnetRFQ *MainnetRFQSession) UpdateSwapExpiry(_nonceAndMeta *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.UpdateSwapExpiry(&_MainnetRFQ.TransactOpts, _nonceAndMeta)
}

// UpdateSwapExpiry is a paid mutator transaction binding the contract method 0x009310ba.
//
// Solidity: function updateSwapExpiry(uint256 _nonceAndMeta) returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) UpdateSwapExpiry(_nonceAndMeta *big.Int) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.UpdateSwapExpiry(&_MainnetRFQ.TransactOpts, _nonceAndMeta)
}

// XChainSwap is a paid mutator transaction binding the contract method 0x46cbecac.
//
// Solidity: function xChainSwap((bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint256,uint96,uint32,uint32,uint8) _order, bytes _signature) payable returns()
func (_MainnetRFQ *MainnetRFQTransactor) XChainSwap(opts *bind.TransactOpts, _order MainnetRFQXChainSwap, _signature []byte) (*types.Transaction, error) {
	return _MainnetRFQ.contract.Transact(opts, "xChainSwap", _order, _signature)
}

// XChainSwap is a paid mutator transaction binding the contract method 0x46cbecac.
//
// Solidity: function xChainSwap((bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint256,uint96,uint32,uint32,uint8) _order, bytes _signature) payable returns()
func (_MainnetRFQ *MainnetRFQSession) XChainSwap(_order MainnetRFQXChainSwap, _signature []byte) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.XChainSwap(&_MainnetRFQ.TransactOpts, _order, _signature)
}

// XChainSwap is a paid mutator transaction binding the contract method 0x46cbecac.
//
// Solidity: function xChainSwap((bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint256,uint96,uint32,uint32,uint8) _order, bytes _signature) payable returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) XChainSwap(_order MainnetRFQXChainSwap, _signature []byte) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.XChainSwap(&_MainnetRFQ.TransactOpts, _order, _signature)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() returns()
func (_MainnetRFQ *MainnetRFQTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _MainnetRFQ.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() returns()
func (_MainnetRFQ *MainnetRFQSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Fallback(&_MainnetRFQ.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Fallback(&_MainnetRFQ.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_MainnetRFQ *MainnetRFQTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MainnetRFQ.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_MainnetRFQ *MainnetRFQSession) Receive() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Receive(&_MainnetRFQ.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_MainnetRFQ *MainnetRFQTransactorSession) Receive() (*types.Transaction, error) {
	return _MainnetRFQ.Contract.Receive(&_MainnetRFQ.TransactOpts)
}

// MainnetRFQAddressSetIterator is returned from FilterAddressSet and is used to iterate over the raw logs and unpacked data for AddressSet events raised by the MainnetRFQ contract.
type MainnetRFQAddressSetIterator struct {
	Event *MainnetRFQAddressSet // Event containing the contract specifics and raw log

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
func (it *MainnetRFQAddressSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQAddressSet)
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
		it.Event = new(MainnetRFQAddressSet)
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
func (it *MainnetRFQAddressSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQAddressSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQAddressSet represents a AddressSet event raised by the MainnetRFQ contract.
type MainnetRFQAddressSet struct {
	Name       common.Hash
	ActionName string
	NewAddress common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAddressSet is a free log retrieval operation binding the contract event 0x93686d04af71e21294b8a187e22a1eaba038a0ebbcefbb2b8f50546b57dd4c95.
//
// Solidity: event AddressSet(string indexed name, string actionName, address newAddress)
func (_MainnetRFQ *MainnetRFQFilterer) FilterAddressSet(opts *bind.FilterOpts, name []string) (*MainnetRFQAddressSetIterator, error) {

	var nameRule []interface{}
	for _, nameItem := range name {
		nameRule = append(nameRule, nameItem)
	}

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "AddressSet", nameRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQAddressSetIterator{contract: _MainnetRFQ.contract, event: "AddressSet", logs: logs, sub: sub}, nil
}

// WatchAddressSet is a free log subscription operation binding the contract event 0x93686d04af71e21294b8a187e22a1eaba038a0ebbcefbb2b8f50546b57dd4c95.
//
// Solidity: event AddressSet(string indexed name, string actionName, address newAddress)
func (_MainnetRFQ *MainnetRFQFilterer) WatchAddressSet(opts *bind.WatchOpts, sink chan<- *MainnetRFQAddressSet, name []string) (event.Subscription, error) {

	var nameRule []interface{}
	for _, nameItem := range name {
		nameRule = append(nameRule, nameItem)
	}

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "AddressSet", nameRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQAddressSet)
				if err := _MainnetRFQ.contract.UnpackLog(event, "AddressSet", log); err != nil {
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

// ParseAddressSet is a log parse operation binding the contract event 0x93686d04af71e21294b8a187e22a1eaba038a0ebbcefbb2b8f50546b57dd4c95.
//
// Solidity: event AddressSet(string indexed name, string actionName, address newAddress)
func (_MainnetRFQ *MainnetRFQFilterer) ParseAddressSet(log types.Log) (*MainnetRFQAddressSet, error) {
	event := new(MainnetRFQAddressSet)
	if err := _MainnetRFQ.contract.UnpackLog(event, "AddressSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the MainnetRFQ contract.
type MainnetRFQInitializedIterator struct {
	Event *MainnetRFQInitialized // Event containing the contract specifics and raw log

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
func (it *MainnetRFQInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQInitialized)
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
		it.Event = new(MainnetRFQInitialized)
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
func (it *MainnetRFQInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQInitialized represents a Initialized event raised by the MainnetRFQ contract.
type MainnetRFQInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MainnetRFQ *MainnetRFQFilterer) FilterInitialized(opts *bind.FilterOpts) (*MainnetRFQInitializedIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQInitializedIterator{contract: _MainnetRFQ.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MainnetRFQ *MainnetRFQFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *MainnetRFQInitialized) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQInitialized)
				if err := _MainnetRFQ.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_MainnetRFQ *MainnetRFQFilterer) ParseInitialized(log types.Log) (*MainnetRFQInitialized, error) {
	event := new(MainnetRFQInitialized)
	if err := _MainnetRFQ.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the MainnetRFQ contract.
type MainnetRFQPausedIterator struct {
	Event *MainnetRFQPaused // Event containing the contract specifics and raw log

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
func (it *MainnetRFQPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQPaused)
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
		it.Event = new(MainnetRFQPaused)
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
func (it *MainnetRFQPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQPaused represents a Paused event raised by the MainnetRFQ contract.
type MainnetRFQPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_MainnetRFQ *MainnetRFQFilterer) FilterPaused(opts *bind.FilterOpts) (*MainnetRFQPausedIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQPausedIterator{contract: _MainnetRFQ.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_MainnetRFQ *MainnetRFQFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *MainnetRFQPaused) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQPaused)
				if err := _MainnetRFQ.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_MainnetRFQ *MainnetRFQFilterer) ParsePaused(log types.Log) (*MainnetRFQPaused, error) {
	event := new(MainnetRFQPaused)
	if err := _MainnetRFQ.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQRebalancerWithdrawIterator is returned from FilterRebalancerWithdraw and is used to iterate over the raw logs and unpacked data for RebalancerWithdraw events raised by the MainnetRFQ contract.
type MainnetRFQRebalancerWithdrawIterator struct {
	Event *MainnetRFQRebalancerWithdraw // Event containing the contract specifics and raw log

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
func (it *MainnetRFQRebalancerWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQRebalancerWithdraw)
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
		it.Event = new(MainnetRFQRebalancerWithdraw)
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
func (it *MainnetRFQRebalancerWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQRebalancerWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQRebalancerWithdraw represents a RebalancerWithdraw event raised by the MainnetRFQ contract.
type MainnetRFQRebalancerWithdraw struct {
	Asset  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRebalancerWithdraw is a free log retrieval operation binding the contract event 0xa3e40bab7c3da0937e283e65aacdd378a146806f8ac5b873ce32c1f13f45376d.
//
// Solidity: event RebalancerWithdraw(address asset, uint256 amount)
func (_MainnetRFQ *MainnetRFQFilterer) FilterRebalancerWithdraw(opts *bind.FilterOpts) (*MainnetRFQRebalancerWithdrawIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "RebalancerWithdraw")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQRebalancerWithdrawIterator{contract: _MainnetRFQ.contract, event: "RebalancerWithdraw", logs: logs, sub: sub}, nil
}

// WatchRebalancerWithdraw is a free log subscription operation binding the contract event 0xa3e40bab7c3da0937e283e65aacdd378a146806f8ac5b873ce32c1f13f45376d.
//
// Solidity: event RebalancerWithdraw(address asset, uint256 amount)
func (_MainnetRFQ *MainnetRFQFilterer) WatchRebalancerWithdraw(opts *bind.WatchOpts, sink chan<- *MainnetRFQRebalancerWithdraw) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "RebalancerWithdraw")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQRebalancerWithdraw)
				if err := _MainnetRFQ.contract.UnpackLog(event, "RebalancerWithdraw", log); err != nil {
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

// ParseRebalancerWithdraw is a log parse operation binding the contract event 0xa3e40bab7c3da0937e283e65aacdd378a146806f8ac5b873ce32c1f13f45376d.
//
// Solidity: event RebalancerWithdraw(address asset, uint256 amount)
func (_MainnetRFQ *MainnetRFQFilterer) ParseRebalancerWithdraw(log types.Log) (*MainnetRFQRebalancerWithdraw, error) {
	event := new(MainnetRFQRebalancerWithdraw)
	if err := _MainnetRFQ.contract.UnpackLog(event, "RebalancerWithdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the MainnetRFQ contract.
type MainnetRFQRoleAdminChangedIterator struct {
	Event *MainnetRFQRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *MainnetRFQRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQRoleAdminChanged)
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
		it.Event = new(MainnetRFQRoleAdminChanged)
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
func (it *MainnetRFQRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQRoleAdminChanged represents a RoleAdminChanged event raised by the MainnetRFQ contract.
type MainnetRFQRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_MainnetRFQ *MainnetRFQFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*MainnetRFQRoleAdminChangedIterator, error) {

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

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQRoleAdminChangedIterator{contract: _MainnetRFQ.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_MainnetRFQ *MainnetRFQFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *MainnetRFQRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQRoleAdminChanged)
				if err := _MainnetRFQ.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_MainnetRFQ *MainnetRFQFilterer) ParseRoleAdminChanged(log types.Log) (*MainnetRFQRoleAdminChanged, error) {
	event := new(MainnetRFQRoleAdminChanged)
	if err := _MainnetRFQ.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the MainnetRFQ contract.
type MainnetRFQRoleGrantedIterator struct {
	Event *MainnetRFQRoleGranted // Event containing the contract specifics and raw log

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
func (it *MainnetRFQRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQRoleGranted)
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
		it.Event = new(MainnetRFQRoleGranted)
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
func (it *MainnetRFQRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQRoleGranted represents a RoleGranted event raised by the MainnetRFQ contract.
type MainnetRFQRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_MainnetRFQ *MainnetRFQFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*MainnetRFQRoleGrantedIterator, error) {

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

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQRoleGrantedIterator{contract: _MainnetRFQ.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_MainnetRFQ *MainnetRFQFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *MainnetRFQRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQRoleGranted)
				if err := _MainnetRFQ.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_MainnetRFQ *MainnetRFQFilterer) ParseRoleGranted(log types.Log) (*MainnetRFQRoleGranted, error) {
	event := new(MainnetRFQRoleGranted)
	if err := _MainnetRFQ.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the MainnetRFQ contract.
type MainnetRFQRoleRevokedIterator struct {
	Event *MainnetRFQRoleRevoked // Event containing the contract specifics and raw log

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
func (it *MainnetRFQRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQRoleRevoked)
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
		it.Event = new(MainnetRFQRoleRevoked)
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
func (it *MainnetRFQRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQRoleRevoked represents a RoleRevoked event raised by the MainnetRFQ contract.
type MainnetRFQRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_MainnetRFQ *MainnetRFQFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*MainnetRFQRoleRevokedIterator, error) {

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

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQRoleRevokedIterator{contract: _MainnetRFQ.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_MainnetRFQ *MainnetRFQFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *MainnetRFQRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQRoleRevoked)
				if err := _MainnetRFQ.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_MainnetRFQ *MainnetRFQFilterer) ParseRoleRevoked(log types.Log) (*MainnetRFQRoleRevoked, error) {
	event := new(MainnetRFQRoleRevoked)
	if err := _MainnetRFQ.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQRoleUpdatedIterator is returned from FilterRoleUpdated and is used to iterate over the raw logs and unpacked data for RoleUpdated events raised by the MainnetRFQ contract.
type MainnetRFQRoleUpdatedIterator struct {
	Event *MainnetRFQRoleUpdated // Event containing the contract specifics and raw log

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
func (it *MainnetRFQRoleUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQRoleUpdated)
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
		it.Event = new(MainnetRFQRoleUpdated)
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
func (it *MainnetRFQRoleUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQRoleUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQRoleUpdated represents a RoleUpdated event raised by the MainnetRFQ contract.
type MainnetRFQRoleUpdated struct {
	Name           common.Hash
	ActionName     string
	UpdatedRole    [32]byte
	UpdatedAddress common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterRoleUpdated is a free log retrieval operation binding the contract event 0xbafee6bdc2193912cf2754d0840b53e34485a4341b4071fb7da8d091ffef67bf.
//
// Solidity: event RoleUpdated(string indexed name, string actionName, bytes32 updatedRole, address updatedAddress)
func (_MainnetRFQ *MainnetRFQFilterer) FilterRoleUpdated(opts *bind.FilterOpts, name []string) (*MainnetRFQRoleUpdatedIterator, error) {

	var nameRule []interface{}
	for _, nameItem := range name {
		nameRule = append(nameRule, nameItem)
	}

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "RoleUpdated", nameRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQRoleUpdatedIterator{contract: _MainnetRFQ.contract, event: "RoleUpdated", logs: logs, sub: sub}, nil
}

// WatchRoleUpdated is a free log subscription operation binding the contract event 0xbafee6bdc2193912cf2754d0840b53e34485a4341b4071fb7da8d091ffef67bf.
//
// Solidity: event RoleUpdated(string indexed name, string actionName, bytes32 updatedRole, address updatedAddress)
func (_MainnetRFQ *MainnetRFQFilterer) WatchRoleUpdated(opts *bind.WatchOpts, sink chan<- *MainnetRFQRoleUpdated, name []string) (event.Subscription, error) {

	var nameRule []interface{}
	for _, nameItem := range name {
		nameRule = append(nameRule, nameItem)
	}

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "RoleUpdated", nameRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQRoleUpdated)
				if err := _MainnetRFQ.contract.UnpackLog(event, "RoleUpdated", log); err != nil {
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

// ParseRoleUpdated is a log parse operation binding the contract event 0xbafee6bdc2193912cf2754d0840b53e34485a4341b4071fb7da8d091ffef67bf.
//
// Solidity: event RoleUpdated(string indexed name, string actionName, bytes32 updatedRole, address updatedAddress)
func (_MainnetRFQ *MainnetRFQFilterer) ParseRoleUpdated(log types.Log) (*MainnetRFQRoleUpdated, error) {
	event := new(MainnetRFQRoleUpdated)
	if err := _MainnetRFQ.contract.UnpackLog(event, "RoleUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQSwapExecutedIterator is returned from FilterSwapExecuted and is used to iterate over the raw logs and unpacked data for SwapExecuted events raised by the MainnetRFQ contract.
type MainnetRFQSwapExecutedIterator struct {
	Event *MainnetRFQSwapExecuted // Event containing the contract specifics and raw log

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
func (it *MainnetRFQSwapExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQSwapExecuted)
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
		it.Event = new(MainnetRFQSwapExecuted)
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
func (it *MainnetRFQSwapExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQSwapExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQSwapExecuted represents a SwapExecuted event raised by the MainnetRFQ contract.
type MainnetRFQSwapExecuted struct {
	NonceAndMeta *big.Int
	Taker        common.Address
	DestTrader   [32]byte
	DestChainId  uint32
	SrcAsset     common.Address
	DestAsset    [32]byte
	SrcAmount    *big.Int
	DestAmount   *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSwapExecuted is a free log retrieval operation binding the contract event 0xfeb087be954e9eb692f863466081925668f8f5214f5c1d1a28438df811cbf042.
//
// Solidity: event SwapExecuted(uint256 indexed nonceAndMeta, address taker, bytes32 destTrader, uint32 destChainId, address srcAsset, bytes32 destAsset, uint256 srcAmount, uint256 destAmount)
func (_MainnetRFQ *MainnetRFQFilterer) FilterSwapExecuted(opts *bind.FilterOpts, nonceAndMeta []*big.Int) (*MainnetRFQSwapExecutedIterator, error) {

	var nonceAndMetaRule []interface{}
	for _, nonceAndMetaItem := range nonceAndMeta {
		nonceAndMetaRule = append(nonceAndMetaRule, nonceAndMetaItem)
	}

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "SwapExecuted", nonceAndMetaRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQSwapExecutedIterator{contract: _MainnetRFQ.contract, event: "SwapExecuted", logs: logs, sub: sub}, nil
}

// WatchSwapExecuted is a free log subscription operation binding the contract event 0xfeb087be954e9eb692f863466081925668f8f5214f5c1d1a28438df811cbf042.
//
// Solidity: event SwapExecuted(uint256 indexed nonceAndMeta, address taker, bytes32 destTrader, uint32 destChainId, address srcAsset, bytes32 destAsset, uint256 srcAmount, uint256 destAmount)
func (_MainnetRFQ *MainnetRFQFilterer) WatchSwapExecuted(opts *bind.WatchOpts, sink chan<- *MainnetRFQSwapExecuted, nonceAndMeta []*big.Int) (event.Subscription, error) {

	var nonceAndMetaRule []interface{}
	for _, nonceAndMetaItem := range nonceAndMeta {
		nonceAndMetaRule = append(nonceAndMetaRule, nonceAndMetaItem)
	}

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "SwapExecuted", nonceAndMetaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQSwapExecuted)
				if err := _MainnetRFQ.contract.UnpackLog(event, "SwapExecuted", log); err != nil {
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

// ParseSwapExecuted is a log parse operation binding the contract event 0xfeb087be954e9eb692f863466081925668f8f5214f5c1d1a28438df811cbf042.
//
// Solidity: event SwapExecuted(uint256 indexed nonceAndMeta, address taker, bytes32 destTrader, uint32 destChainId, address srcAsset, bytes32 destAsset, uint256 srcAmount, uint256 destAmount)
func (_MainnetRFQ *MainnetRFQFilterer) ParseSwapExecuted(log types.Log) (*MainnetRFQSwapExecuted, error) {
	event := new(MainnetRFQSwapExecuted)
	if err := _MainnetRFQ.contract.UnpackLog(event, "SwapExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQSwapExpiredIterator is returned from FilterSwapExpired and is used to iterate over the raw logs and unpacked data for SwapExpired events raised by the MainnetRFQ contract.
type MainnetRFQSwapExpiredIterator struct {
	Event *MainnetRFQSwapExpired // Event containing the contract specifics and raw log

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
func (it *MainnetRFQSwapExpiredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQSwapExpired)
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
		it.Event = new(MainnetRFQSwapExpired)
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
func (it *MainnetRFQSwapExpiredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQSwapExpiredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQSwapExpired represents a SwapExpired event raised by the MainnetRFQ contract.
type MainnetRFQSwapExpired struct {
	NonceAndMeta *big.Int
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSwapExpired is a free log retrieval operation binding the contract event 0x4e26543a3310528c7ccde0f2a250a579a7eb3192762bd6ae53d14c811f8b1209.
//
// Solidity: event SwapExpired(uint256 nonceAndMeta, uint256 timestamp)
func (_MainnetRFQ *MainnetRFQFilterer) FilterSwapExpired(opts *bind.FilterOpts) (*MainnetRFQSwapExpiredIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "SwapExpired")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQSwapExpiredIterator{contract: _MainnetRFQ.contract, event: "SwapExpired", logs: logs, sub: sub}, nil
}

// WatchSwapExpired is a free log subscription operation binding the contract event 0x4e26543a3310528c7ccde0f2a250a579a7eb3192762bd6ae53d14c811f8b1209.
//
// Solidity: event SwapExpired(uint256 nonceAndMeta, uint256 timestamp)
func (_MainnetRFQ *MainnetRFQFilterer) WatchSwapExpired(opts *bind.WatchOpts, sink chan<- *MainnetRFQSwapExpired) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "SwapExpired")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQSwapExpired)
				if err := _MainnetRFQ.contract.UnpackLog(event, "SwapExpired", log); err != nil {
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

// ParseSwapExpired is a log parse operation binding the contract event 0x4e26543a3310528c7ccde0f2a250a579a7eb3192762bd6ae53d14c811f8b1209.
//
// Solidity: event SwapExpired(uint256 nonceAndMeta, uint256 timestamp)
func (_MainnetRFQ *MainnetRFQFilterer) ParseSwapExpired(log types.Log) (*MainnetRFQSwapExpired, error) {
	event := new(MainnetRFQSwapExpired)
	if err := _MainnetRFQ.contract.UnpackLog(event, "SwapExpired", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQSwapQueueIterator is returned from FilterSwapQueue and is used to iterate over the raw logs and unpacked data for SwapQueue events raised by the MainnetRFQ contract.
type MainnetRFQSwapQueueIterator struct {
	Event *MainnetRFQSwapQueue // Event containing the contract specifics and raw log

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
func (it *MainnetRFQSwapQueueIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQSwapQueue)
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
		it.Event = new(MainnetRFQSwapQueue)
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
func (it *MainnetRFQSwapQueueIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQSwapQueueIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQSwapQueue represents a SwapQueue event raised by the MainnetRFQ contract.
type MainnetRFQSwapQueue struct {
	Action       string
	NonceAndMeta *big.Int
	PendingSwap  MainnetRFQPendingSwap
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSwapQueue is a free log retrieval operation binding the contract event 0x1652f7987eef685f1a8a54f925f71692e461356fdfcf8c61b43b456b834669f7.
//
// Solidity: event SwapQueue(string action, uint256 nonceAndMeta, (address,uint256,bytes32) pendingSwap)
func (_MainnetRFQ *MainnetRFQFilterer) FilterSwapQueue(opts *bind.FilterOpts) (*MainnetRFQSwapQueueIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "SwapQueue")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQSwapQueueIterator{contract: _MainnetRFQ.contract, event: "SwapQueue", logs: logs, sub: sub}, nil
}

// WatchSwapQueue is a free log subscription operation binding the contract event 0x1652f7987eef685f1a8a54f925f71692e461356fdfcf8c61b43b456b834669f7.
//
// Solidity: event SwapQueue(string action, uint256 nonceAndMeta, (address,uint256,bytes32) pendingSwap)
func (_MainnetRFQ *MainnetRFQFilterer) WatchSwapQueue(opts *bind.WatchOpts, sink chan<- *MainnetRFQSwapQueue) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "SwapQueue")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQSwapQueue)
				if err := _MainnetRFQ.contract.UnpackLog(event, "SwapQueue", log); err != nil {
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

// ParseSwapQueue is a log parse operation binding the contract event 0x1652f7987eef685f1a8a54f925f71692e461356fdfcf8c61b43b456b834669f7.
//
// Solidity: event SwapQueue(string action, uint256 nonceAndMeta, (address,uint256,bytes32) pendingSwap)
func (_MainnetRFQ *MainnetRFQFilterer) ParseSwapQueue(log types.Log) (*MainnetRFQSwapQueue, error) {
	event := new(MainnetRFQSwapQueue)
	if err := _MainnetRFQ.contract.UnpackLog(event, "SwapQueue", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQSwapSignerUpdatedIterator is returned from FilterSwapSignerUpdated and is used to iterate over the raw logs and unpacked data for SwapSignerUpdated events raised by the MainnetRFQ contract.
type MainnetRFQSwapSignerUpdatedIterator struct {
	Event *MainnetRFQSwapSignerUpdated // Event containing the contract specifics and raw log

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
func (it *MainnetRFQSwapSignerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQSwapSignerUpdated)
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
		it.Event = new(MainnetRFQSwapSignerUpdated)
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
func (it *MainnetRFQSwapSignerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQSwapSignerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQSwapSignerUpdated represents a SwapSignerUpdated event raised by the MainnetRFQ contract.
type MainnetRFQSwapSignerUpdated struct {
	NewSwapSigner common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSwapSignerUpdated is a free log retrieval operation binding the contract event 0xe6243347c190ae7a28aef8cfd36bcecf9459bbe5d32fb1ee1bf7358dac0b4b40.
//
// Solidity: event SwapSignerUpdated(address newSwapSigner)
func (_MainnetRFQ *MainnetRFQFilterer) FilterSwapSignerUpdated(opts *bind.FilterOpts) (*MainnetRFQSwapSignerUpdatedIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "SwapSignerUpdated")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQSwapSignerUpdatedIterator{contract: _MainnetRFQ.contract, event: "SwapSignerUpdated", logs: logs, sub: sub}, nil
}

// WatchSwapSignerUpdated is a free log subscription operation binding the contract event 0xe6243347c190ae7a28aef8cfd36bcecf9459bbe5d32fb1ee1bf7358dac0b4b40.
//
// Solidity: event SwapSignerUpdated(address newSwapSigner)
func (_MainnetRFQ *MainnetRFQFilterer) WatchSwapSignerUpdated(opts *bind.WatchOpts, sink chan<- *MainnetRFQSwapSignerUpdated) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "SwapSignerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQSwapSignerUpdated)
				if err := _MainnetRFQ.contract.UnpackLog(event, "SwapSignerUpdated", log); err != nil {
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

// ParseSwapSignerUpdated is a log parse operation binding the contract event 0xe6243347c190ae7a28aef8cfd36bcecf9459bbe5d32fb1ee1bf7358dac0b4b40.
//
// Solidity: event SwapSignerUpdated(address newSwapSigner)
func (_MainnetRFQ *MainnetRFQFilterer) ParseSwapSignerUpdated(log types.Log) (*MainnetRFQSwapSignerUpdated, error) {
	event := new(MainnetRFQSwapSignerUpdated)
	if err := _MainnetRFQ.contract.UnpackLog(event, "SwapSignerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the MainnetRFQ contract.
type MainnetRFQUnpausedIterator struct {
	Event *MainnetRFQUnpaused // Event containing the contract specifics and raw log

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
func (it *MainnetRFQUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQUnpaused)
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
		it.Event = new(MainnetRFQUnpaused)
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
func (it *MainnetRFQUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQUnpaused represents a Unpaused event raised by the MainnetRFQ contract.
type MainnetRFQUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_MainnetRFQ *MainnetRFQFilterer) FilterUnpaused(opts *bind.FilterOpts) (*MainnetRFQUnpausedIterator, error) {

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &MainnetRFQUnpausedIterator{contract: _MainnetRFQ.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_MainnetRFQ *MainnetRFQFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *MainnetRFQUnpaused) (event.Subscription, error) {

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQUnpaused)
				if err := _MainnetRFQ.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_MainnetRFQ *MainnetRFQFilterer) ParseUnpaused(log types.Log) (*MainnetRFQUnpaused, error) {
	event := new(MainnetRFQUnpaused)
	if err := _MainnetRFQ.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainnetRFQXChainFinalizedIterator is returned from FilterXChainFinalized and is used to iterate over the raw logs and unpacked data for XChainFinalized events raised by the MainnetRFQ contract.
type MainnetRFQXChainFinalizedIterator struct {
	Event *MainnetRFQXChainFinalized // Event containing the contract specifics and raw log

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
func (it *MainnetRFQXChainFinalizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainnetRFQXChainFinalized)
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
		it.Event = new(MainnetRFQXChainFinalized)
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
func (it *MainnetRFQXChainFinalizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainnetRFQXChainFinalizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainnetRFQXChainFinalized represents a XChainFinalized event raised by the MainnetRFQ contract.
type MainnetRFQXChainFinalized struct {
	NonceAndMeta *big.Int
	Trader       common.Address
	Symbol       [32]byte
	Amount       *big.Int
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterXChainFinalized is a free log retrieval operation binding the contract event 0x3be4d3de41424d30c5694b594d44a508e9279c13a5e0033630919ce46b87ae15.
//
// Solidity: event XChainFinalized(uint256 indexed nonceAndMeta, address trader, bytes32 symbol, uint256 amount, uint256 timestamp)
func (_MainnetRFQ *MainnetRFQFilterer) FilterXChainFinalized(opts *bind.FilterOpts, nonceAndMeta []*big.Int) (*MainnetRFQXChainFinalizedIterator, error) {

	var nonceAndMetaRule []interface{}
	for _, nonceAndMetaItem := range nonceAndMeta {
		nonceAndMetaRule = append(nonceAndMetaRule, nonceAndMetaItem)
	}

	logs, sub, err := _MainnetRFQ.contract.FilterLogs(opts, "XChainFinalized", nonceAndMetaRule)
	if err != nil {
		return nil, err
	}
	return &MainnetRFQXChainFinalizedIterator{contract: _MainnetRFQ.contract, event: "XChainFinalized", logs: logs, sub: sub}, nil
}

// WatchXChainFinalized is a free log subscription operation binding the contract event 0x3be4d3de41424d30c5694b594d44a508e9279c13a5e0033630919ce46b87ae15.
//
// Solidity: event XChainFinalized(uint256 indexed nonceAndMeta, address trader, bytes32 symbol, uint256 amount, uint256 timestamp)
func (_MainnetRFQ *MainnetRFQFilterer) WatchXChainFinalized(opts *bind.WatchOpts, sink chan<- *MainnetRFQXChainFinalized, nonceAndMeta []*big.Int) (event.Subscription, error) {

	var nonceAndMetaRule []interface{}
	for _, nonceAndMetaItem := range nonceAndMeta {
		nonceAndMetaRule = append(nonceAndMetaRule, nonceAndMetaItem)
	}

	logs, sub, err := _MainnetRFQ.contract.WatchLogs(opts, "XChainFinalized", nonceAndMetaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainnetRFQXChainFinalized)
				if err := _MainnetRFQ.contract.UnpackLog(event, "XChainFinalized", log); err != nil {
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

// ParseXChainFinalized is a log parse operation binding the contract event 0x3be4d3de41424d30c5694b594d44a508e9279c13a5e0033630919ce46b87ae15.
//
// Solidity: event XChainFinalized(uint256 indexed nonceAndMeta, address trader, bytes32 symbol, uint256 amount, uint256 timestamp)
func (_MainnetRFQ *MainnetRFQFilterer) ParseXChainFinalized(log types.Log) (*MainnetRFQXChainFinalized, error) {
	event := new(MainnetRFQXChainFinalized)
	if err := _MainnetRFQ.contract.UnpackLog(event, "XChainFinalized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
