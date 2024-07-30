// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package syncswap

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

// IPoolV2TokenAmount is an auto generated low-level Go binding around an user-defined struct.
type IPoolV2TokenAmount struct {
	Token  common.Address
	Amount *big.Int
}

// SyncSwapV2PoolMetaData contains all meta data concerning the SyncSwapV2Pool contract.
var SyncSwapV2PoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ETHTransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Expired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidityMinted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Overflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferFailed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"name\":\"Fee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"}],\"name\":\"FlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"}],\"name\":\"MintProtocolFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"burn\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIPoolV2.TokenAmount[]\",\"name\":\"_amounts\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"burnSingle\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIPoolV2.TokenAmount\",\"name\":\"_tokenAmount\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"flashFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC3156FlashBorrower\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getA\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"getAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAssets\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"assets\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_reserve1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenOut\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getSwapFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"invariantLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"master\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"maxFlashLoan\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"_v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"_r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"}],\"name\":\"permit2\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolParams\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"initialA\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"futureA\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"initialTime\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"futureTime\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolType\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolVersion\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_futureA\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_futureTime\",\"type\":\"uint64\"}],\"name\":\"rampA\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reentrantStatus\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserve0\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve0\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserve1\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_status\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stopRampA\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceID\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIPoolV2.TokenAmount\",\"name\":\"_tokenAmount\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0PrecisionMultiplier\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1PrecisionMultiplier\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// SyncSwapV2PoolABI is the input ABI used to generate the binding from.
// Deprecated: Use SyncSwapV2PoolMetaData.ABI instead.
var SyncSwapV2PoolABI = SyncSwapV2PoolMetaData.ABI

// SyncSwapV2Pool is an auto generated Go binding around an Ethereum contract.
type SyncSwapV2Pool struct {
	SyncSwapV2PoolCaller     // Read-only binding to the contract
	SyncSwapV2PoolTransactor // Write-only binding to the contract
	SyncSwapV2PoolFilterer   // Log filterer for contract events
}

// SyncSwapV2PoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type SyncSwapV2PoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapV2PoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SyncSwapV2PoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapV2PoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SyncSwapV2PoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapV2PoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SyncSwapV2PoolSession struct {
	Contract     *SyncSwapV2Pool   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SyncSwapV2PoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SyncSwapV2PoolCallerSession struct {
	Contract *SyncSwapV2PoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// SyncSwapV2PoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SyncSwapV2PoolTransactorSession struct {
	Contract     *SyncSwapV2PoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// SyncSwapV2PoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type SyncSwapV2PoolRaw struct {
	Contract *SyncSwapV2Pool // Generic contract binding to access the raw methods on
}

// SyncSwapV2PoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SyncSwapV2PoolCallerRaw struct {
	Contract *SyncSwapV2PoolCaller // Generic read-only contract binding to access the raw methods on
}

// SyncSwapV2PoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SyncSwapV2PoolTransactorRaw struct {
	Contract *SyncSwapV2PoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSyncSwapV2Pool creates a new instance of SyncSwapV2Pool, bound to a specific deployed contract.
func NewSyncSwapV2Pool(address common.Address, backend bind.ContractBackend) (*SyncSwapV2Pool, error) {
	contract, err := bindSyncSwapV2Pool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2Pool{SyncSwapV2PoolCaller: SyncSwapV2PoolCaller{contract: contract}, SyncSwapV2PoolTransactor: SyncSwapV2PoolTransactor{contract: contract}, SyncSwapV2PoolFilterer: SyncSwapV2PoolFilterer{contract: contract}}, nil
}

// NewSyncSwapV2PoolCaller creates a new read-only instance of SyncSwapV2Pool, bound to a specific deployed contract.
func NewSyncSwapV2PoolCaller(address common.Address, caller bind.ContractCaller) (*SyncSwapV2PoolCaller, error) {
	contract, err := bindSyncSwapV2Pool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolCaller{contract: contract}, nil
}

// NewSyncSwapV2PoolTransactor creates a new write-only instance of SyncSwapV2Pool, bound to a specific deployed contract.
func NewSyncSwapV2PoolTransactor(address common.Address, transactor bind.ContractTransactor) (*SyncSwapV2PoolTransactor, error) {
	contract, err := bindSyncSwapV2Pool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolTransactor{contract: contract}, nil
}

// NewSyncSwapV2PoolFilterer creates a new log filterer instance of SyncSwapV2Pool, bound to a specific deployed contract.
func NewSyncSwapV2PoolFilterer(address common.Address, filterer bind.ContractFilterer) (*SyncSwapV2PoolFilterer, error) {
	contract, err := bindSyncSwapV2Pool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolFilterer{contract: contract}, nil
}

// bindSyncSwapV2Pool binds a generic wrapper to an already deployed contract.
func bindSyncSwapV2Pool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SyncSwapV2PoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SyncSwapV2Pool *SyncSwapV2PoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SyncSwapV2Pool.Contract.SyncSwapV2PoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SyncSwapV2Pool *SyncSwapV2PoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.SyncSwapV2PoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SyncSwapV2Pool *SyncSwapV2PoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.SyncSwapV2PoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SyncSwapV2Pool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _SyncSwapV2Pool.Contract.DOMAINSEPARATOR(&_SyncSwapV2Pool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _SyncSwapV2Pool.Contract.DOMAINSEPARATOR(&_SyncSwapV2Pool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Allowance(&_SyncSwapV2Pool.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Allowance(&_SyncSwapV2Pool.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.BalanceOf(&_SyncSwapV2Pool.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.BalanceOf(&_SyncSwapV2Pool.CallOpts, arg0)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Decimals() (uint8, error) {
	return _SyncSwapV2Pool.Contract.Decimals(&_SyncSwapV2Pool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Decimals() (uint8, error) {
	return _SyncSwapV2Pool.Contract.Decimals(&_SyncSwapV2Pool.CallOpts)
}

// FlashFee is a free data retrieval call binding the contract method 0xd9d98ce4.
//
// Solidity: function flashFee(address , uint256 amount) pure returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) FlashFee(opts *bind.CallOpts, arg0 common.Address, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "flashFee", arg0, amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FlashFee is a free data retrieval call binding the contract method 0xd9d98ce4.
//
// Solidity: function flashFee(address , uint256 amount) pure returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) FlashFee(arg0 common.Address, amount *big.Int) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.FlashFee(&_SyncSwapV2Pool.CallOpts, arg0, amount)
}

// FlashFee is a free data retrieval call binding the contract method 0xd9d98ce4.
//
// Solidity: function flashFee(address , uint256 amount) pure returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) FlashFee(arg0 common.Address, amount *big.Int) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.FlashFee(&_SyncSwapV2Pool.CallOpts, arg0, amount)
}

// GetA is a free data retrieval call binding the contract method 0xd46300fd.
//
// Solidity: function getA() view returns(uint64)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetA(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getA")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetA is a free data retrieval call binding the contract method 0xd46300fd.
//
// Solidity: function getA() view returns(uint64)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetA() (uint64, error) {
	return _SyncSwapV2Pool.Contract.GetA(&_SyncSwapV2Pool.CallOpts)
}

// GetA is a free data retrieval call binding the contract method 0xd46300fd.
//
// Solidity: function getA() view returns(uint64)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetA() (uint64, error) {
	return _SyncSwapV2Pool.Contract.GetA(&_SyncSwapV2Pool.CallOpts)
}

// GetAmountIn is a free data retrieval call binding the contract method 0xa287c795.
//
// Solidity: function getAmountIn(address , uint256 , address ) pure returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetAmountIn(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int, arg2 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getAmountIn", arg0, arg1, arg2)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0xa287c795.
//
// Solidity: function getAmountIn(address , uint256 , address ) pure returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetAmountIn(arg0 common.Address, arg1 *big.Int, arg2 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetAmountIn(&_SyncSwapV2Pool.CallOpts, arg0, arg1, arg2)
}

// GetAmountIn is a free data retrieval call binding the contract method 0xa287c795.
//
// Solidity: function getAmountIn(address , uint256 , address ) pure returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetAmountIn(arg0 common.Address, arg1 *big.Int, arg2 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetAmountIn(&_SyncSwapV2Pool.CallOpts, arg0, arg1, arg2)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xff9c8ac6.
//
// Solidity: function getAmountOut(address _tokenIn, uint256 _amountIn, address _sender) view returns(uint256 _amountOut)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetAmountOut(opts *bind.CallOpts, _tokenIn common.Address, _amountIn *big.Int, _sender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getAmountOut", _tokenIn, _amountIn, _sender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0xff9c8ac6.
//
// Solidity: function getAmountOut(address _tokenIn, uint256 _amountIn, address _sender) view returns(uint256 _amountOut)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetAmountOut(_tokenIn common.Address, _amountIn *big.Int, _sender common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetAmountOut(&_SyncSwapV2Pool.CallOpts, _tokenIn, _amountIn, _sender)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xff9c8ac6.
//
// Solidity: function getAmountOut(address _tokenIn, uint256 _amountIn, address _sender) view returns(uint256 _amountOut)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetAmountOut(_tokenIn common.Address, _amountIn *big.Int, _sender common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetAmountOut(&_SyncSwapV2Pool.CallOpts, _tokenIn, _amountIn, _sender)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetAssets(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getAssets")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetAssets() ([]common.Address, error) {
	return _SyncSwapV2Pool.Contract.GetAssets(&_SyncSwapV2Pool.CallOpts)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetAssets() ([]common.Address, error) {
	return _SyncSwapV2Pool.Contract.GetAssets(&_SyncSwapV2Pool.CallOpts)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(uint24)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetProtocolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getProtocolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(uint24)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetProtocolFee() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetProtocolFee(&_SyncSwapV2Pool.CallOpts)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(uint24)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetProtocolFee() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetProtocolFee(&_SyncSwapV2Pool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getReserves")

	outstruct := new(struct {
		Reserve0 *big.Int
		Reserve1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _SyncSwapV2Pool.Contract.GetReserves(&_SyncSwapV2Pool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _SyncSwapV2Pool.Contract.GetReserves(&_SyncSwapV2Pool.CallOpts)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x8b4c5470.
//
// Solidity: function getSwapFee(address _sender, address _tokenIn, address _tokenOut, bytes data) view returns(uint24)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) GetSwapFee(opts *bind.CallOpts, _sender common.Address, _tokenIn common.Address, _tokenOut common.Address, data []byte) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "getSwapFee", _sender, _tokenIn, _tokenOut, data)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFee is a free data retrieval call binding the contract method 0x8b4c5470.
//
// Solidity: function getSwapFee(address _sender, address _tokenIn, address _tokenOut, bytes data) view returns(uint24)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) GetSwapFee(_sender common.Address, _tokenIn common.Address, _tokenOut common.Address, data []byte) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetSwapFee(&_SyncSwapV2Pool.CallOpts, _sender, _tokenIn, _tokenOut, data)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x8b4c5470.
//
// Solidity: function getSwapFee(address _sender, address _tokenIn, address _tokenOut, bytes data) view returns(uint24)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) GetSwapFee(_sender common.Address, _tokenIn common.Address, _tokenOut common.Address, data []byte) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.GetSwapFee(&_SyncSwapV2Pool.CallOpts, _sender, _tokenIn, _tokenOut, data)
}

// InvariantLast is a free data retrieval call binding the contract method 0x07f293f7.
//
// Solidity: function invariantLast() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) InvariantLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "invariantLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InvariantLast is a free data retrieval call binding the contract method 0x07f293f7.
//
// Solidity: function invariantLast() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) InvariantLast() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.InvariantLast(&_SyncSwapV2Pool.CallOpts)
}

// InvariantLast is a free data retrieval call binding the contract method 0x07f293f7.
//
// Solidity: function invariantLast() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) InvariantLast() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.InvariantLast(&_SyncSwapV2Pool.CallOpts)
}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Master(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "master")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Master() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Master(&_SyncSwapV2Pool.CallOpts)
}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Master() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Master(&_SyncSwapV2Pool.CallOpts)
}

// MaxFlashLoan is a free data retrieval call binding the contract method 0x613255ab.
//
// Solidity: function maxFlashLoan(address token) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) MaxFlashLoan(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "maxFlashLoan", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxFlashLoan is a free data retrieval call binding the contract method 0x613255ab.
//
// Solidity: function maxFlashLoan(address token) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) MaxFlashLoan(token common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.MaxFlashLoan(&_SyncSwapV2Pool.CallOpts, token)
}

// MaxFlashLoan is a free data retrieval call binding the contract method 0x613255ab.
//
// Solidity: function maxFlashLoan(address token) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) MaxFlashLoan(token common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.MaxFlashLoan(&_SyncSwapV2Pool.CallOpts, token)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Name() (string, error) {
	return _SyncSwapV2Pool.Contract.Name(&_SyncSwapV2Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Name() (string, error) {
	return _SyncSwapV2Pool.Contract.Name(&_SyncSwapV2Pool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Nonces(&_SyncSwapV2Pool.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Nonces(&_SyncSwapV2Pool.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Owner() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Owner(&_SyncSwapV2Pool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Owner() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Owner(&_SyncSwapV2Pool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Paused() (bool, error) {
	return _SyncSwapV2Pool.Contract.Paused(&_SyncSwapV2Pool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Paused() (bool, error) {
	return _SyncSwapV2Pool.Contract.Paused(&_SyncSwapV2Pool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(uint64 initialA, uint64 futureA, uint64 initialTime, uint64 futureTime)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) PoolParams(opts *bind.CallOpts) (struct {
	InitialA    uint64
	FutureA     uint64
	InitialTime uint64
	FutureTime  uint64
}, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "poolParams")

	outstruct := new(struct {
		InitialA    uint64
		FutureA     uint64
		InitialTime uint64
		FutureTime  uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.InitialA = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.FutureA = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.InitialTime = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.FutureTime = *abi.ConvertType(out[3], new(uint64)).(*uint64)

	return *outstruct, err

}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(uint64 initialA, uint64 futureA, uint64 initialTime, uint64 futureTime)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) PoolParams() (struct {
	InitialA    uint64
	FutureA     uint64
	InitialTime uint64
	FutureTime  uint64
}, error) {
	return _SyncSwapV2Pool.Contract.PoolParams(&_SyncSwapV2Pool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(uint64 initialA, uint64 futureA, uint64 initialTime, uint64 futureTime)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) PoolParams() (struct {
	InitialA    uint64
	FutureA     uint64
	InitialTime uint64
	FutureTime  uint64
}, error) {
	return _SyncSwapV2Pool.Contract.PoolParams(&_SyncSwapV2Pool.CallOpts)
}

// PoolType is a free data retrieval call binding the contract method 0xb1dd61b6.
//
// Solidity: function poolType() view returns(uint16)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) PoolType(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "poolType")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// PoolType is a free data retrieval call binding the contract method 0xb1dd61b6.
//
// Solidity: function poolType() view returns(uint16)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) PoolType() (uint16, error) {
	return _SyncSwapV2Pool.Contract.PoolType(&_SyncSwapV2Pool.CallOpts)
}

// PoolType is a free data retrieval call binding the contract method 0xb1dd61b6.
//
// Solidity: function poolType() view returns(uint16)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) PoolType() (uint16, error) {
	return _SyncSwapV2Pool.Contract.PoolType(&_SyncSwapV2Pool.CallOpts)
}

// PoolVersion is a free data retrieval call binding the contract method 0xda815731.
//
// Solidity: function poolVersion() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) PoolVersion(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "poolVersion")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolVersion is a free data retrieval call binding the contract method 0xda815731.
//
// Solidity: function poolVersion() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) PoolVersion() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.PoolVersion(&_SyncSwapV2Pool.CallOpts)
}

// PoolVersion is a free data retrieval call binding the contract method 0xda815731.
//
// Solidity: function poolVersion() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) PoolVersion() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.PoolVersion(&_SyncSwapV2Pool.CallOpts)
}

// ReentrantStatus is a free data retrieval call binding the contract method 0xd6ea073d.
//
// Solidity: function reentrantStatus() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) ReentrantStatus(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "reentrantStatus")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReentrantStatus is a free data retrieval call binding the contract method 0xd6ea073d.
//
// Solidity: function reentrantStatus() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) ReentrantStatus() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.ReentrantStatus(&_SyncSwapV2Pool.CallOpts)
}

// ReentrantStatus is a free data retrieval call binding the contract method 0xd6ea073d.
//
// Solidity: function reentrantStatus() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) ReentrantStatus() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.ReentrantStatus(&_SyncSwapV2Pool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256 _reserve0)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Reserve0(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "reserve0")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256 _reserve0)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Reserve0() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Reserve0(&_SyncSwapV2Pool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256 _reserve0)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Reserve0() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Reserve0(&_SyncSwapV2Pool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256 _reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Reserve1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "reserve1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256 _reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Reserve1() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Reserve1(&_SyncSwapV2Pool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256 _reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Reserve1() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Reserve1(&_SyncSwapV2Pool.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) pure returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) SupportsInterface(opts *bind.CallOpts, interfaceID [4]byte) (bool, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "supportsInterface", interfaceID)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) pure returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) SupportsInterface(interfaceID [4]byte) (bool, error) {
	return _SyncSwapV2Pool.Contract.SupportsInterface(&_SyncSwapV2Pool.CallOpts, interfaceID)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) pure returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) SupportsInterface(interfaceID [4]byte) (bool, error) {
	return _SyncSwapV2Pool.Contract.SupportsInterface(&_SyncSwapV2Pool.CallOpts, interfaceID)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Symbol() (string, error) {
	return _SyncSwapV2Pool.Contract.Symbol(&_SyncSwapV2Pool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Symbol() (string, error) {
	return _SyncSwapV2Pool.Contract.Symbol(&_SyncSwapV2Pool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Token0() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Token0(&_SyncSwapV2Pool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Token0() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Token0(&_SyncSwapV2Pool.CallOpts)
}

// Token0PrecisionMultiplier is a free data retrieval call binding the contract method 0xbaa8c7cb.
//
// Solidity: function token0PrecisionMultiplier() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Token0PrecisionMultiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "token0PrecisionMultiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Token0PrecisionMultiplier is a free data retrieval call binding the contract method 0xbaa8c7cb.
//
// Solidity: function token0PrecisionMultiplier() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Token0PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Token0PrecisionMultiplier(&_SyncSwapV2Pool.CallOpts)
}

// Token0PrecisionMultiplier is a free data retrieval call binding the contract method 0xbaa8c7cb.
//
// Solidity: function token0PrecisionMultiplier() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Token0PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Token0PrecisionMultiplier(&_SyncSwapV2Pool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Token1() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Token1(&_SyncSwapV2Pool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Token1() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Token1(&_SyncSwapV2Pool.CallOpts)
}

// Token1PrecisionMultiplier is a free data retrieval call binding the contract method 0x4e25dc47.
//
// Solidity: function token1PrecisionMultiplier() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Token1PrecisionMultiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "token1PrecisionMultiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Token1PrecisionMultiplier is a free data retrieval call binding the contract method 0x4e25dc47.
//
// Solidity: function token1PrecisionMultiplier() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Token1PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Token1PrecisionMultiplier(&_SyncSwapV2Pool.CallOpts)
}

// Token1PrecisionMultiplier is a free data retrieval call binding the contract method 0x4e25dc47.
//
// Solidity: function token1PrecisionMultiplier() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Token1PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.Token1PrecisionMultiplier(&_SyncSwapV2Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) TotalSupply() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.TotalSupply(&_SyncSwapV2Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) TotalSupply() (*big.Int, error) {
	return _SyncSwapV2Pool.Contract.TotalSupply(&_SyncSwapV2Pool.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapV2Pool.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Vault() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Vault(&_SyncSwapV2Pool.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SyncSwapV2Pool *SyncSwapV2PoolCallerSession) Vault() (common.Address, error) {
	return _SyncSwapV2Pool.Contract.Vault(&_SyncSwapV2Pool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Approve(opts *bind.TransactOpts, _spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "approve", _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Approve(&_SyncSwapV2Pool.TransactOpts, _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Approve(&_SyncSwapV2Pool.TransactOpts, _spender, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0xf66eab5b.
//
// Solidity: function burn(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256)[] _amounts)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Burn(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "burn", _data, _sender, _callback, _callbackData)
}

// Burn is a paid mutator transaction binding the contract method 0xf66eab5b.
//
// Solidity: function burn(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256)[] _amounts)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Burn(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Burn(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Burn is a paid mutator transaction binding the contract method 0xf66eab5b.
//
// Solidity: function burn(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256)[] _amounts)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Burn(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Burn(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// BurnSingle is a paid mutator transaction binding the contract method 0x27b0bcea.
//
// Solidity: function burnSingle(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) BurnSingle(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "burnSingle", _data, _sender, _callback, _callbackData)
}

// BurnSingle is a paid mutator transaction binding the contract method 0x27b0bcea.
//
// Solidity: function burnSingle(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) BurnSingle(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.BurnSingle(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// BurnSingle is a paid mutator transaction binding the contract method 0x27b0bcea.
//
// Solidity: function burnSingle(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) BurnSingle(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.BurnSingle(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address receiver, address token, uint256 amount, bytes userData) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) FlashLoan(opts *bind.TransactOpts, receiver common.Address, token common.Address, amount *big.Int, userData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "flashLoan", receiver, token, amount, userData)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address receiver, address token, uint256 amount, bytes userData) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) FlashLoan(receiver common.Address, token common.Address, amount *big.Int, userData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.FlashLoan(&_SyncSwapV2Pool.TransactOpts, receiver, token, amount, userData)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address receiver, address token, uint256 amount, bytes userData) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) FlashLoan(receiver common.Address, token common.Address, amount *big.Int, userData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.FlashLoan(&_SyncSwapV2Pool.TransactOpts, receiver, token, amount, userData)
}

// Mint is a paid mutator transaction binding the contract method 0x03e7286a.
//
// Solidity: function mint(bytes _data, address _sender, address _callback, bytes _callbackData) returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Mint(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "mint", _data, _sender, _callback, _callbackData)
}

// Mint is a paid mutator transaction binding the contract method 0x03e7286a.
//
// Solidity: function mint(bytes _data, address _sender, address _callback, bytes _callbackData) returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Mint(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Mint(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Mint is a paid mutator transaction binding the contract method 0x03e7286a.
//
// Solidity: function mint(bytes _data, address _sender, address _callback, bytes _callbackData) returns(uint256)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Mint(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Mint(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address _owner, address _spender, uint256 _amount, uint256 _deadline, uint8 _v, bytes32 _r, bytes32 _s) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Permit(opts *bind.TransactOpts, _owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _v uint8, _r [32]byte, _s [32]byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "permit", _owner, _spender, _amount, _deadline, _v, _r, _s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address _owner, address _spender, uint256 _amount, uint256 _deadline, uint8 _v, bytes32 _r, bytes32 _s) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Permit(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _v uint8, _r [32]byte, _s [32]byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Permit(&_SyncSwapV2Pool.TransactOpts, _owner, _spender, _amount, _deadline, _v, _r, _s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address _owner, address _spender, uint256 _amount, uint256 _deadline, uint8 _v, bytes32 _r, bytes32 _s) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Permit(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _v uint8, _r [32]byte, _s [32]byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Permit(&_SyncSwapV2Pool.TransactOpts, _owner, _spender, _amount, _deadline, _v, _r, _s)
}

// Permit2 is a paid mutator transaction binding the contract method 0x2c0198cc.
//
// Solidity: function permit2(address _owner, address _spender, uint256 _amount, uint256 _deadline, bytes _signature) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Permit2(opts *bind.TransactOpts, _owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _signature []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "permit2", _owner, _spender, _amount, _deadline, _signature)
}

// Permit2 is a paid mutator transaction binding the contract method 0x2c0198cc.
//
// Solidity: function permit2(address _owner, address _spender, uint256 _amount, uint256 _deadline, bytes _signature) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Permit2(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _signature []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Permit2(&_SyncSwapV2Pool.TransactOpts, _owner, _spender, _amount, _deadline, _signature)
}

// Permit2 is a paid mutator transaction binding the contract method 0x2c0198cc.
//
// Solidity: function permit2(address _owner, address _spender, uint256 _amount, uint256 _deadline, bytes _signature) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Permit2(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _signature []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Permit2(&_SyncSwapV2Pool.TransactOpts, _owner, _spender, _amount, _deadline, _signature)
}

// RampA is a paid mutator transaction binding the contract method 0x44915136.
//
// Solidity: function rampA(uint64 _futureA, uint64 _futureTime) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) RampA(opts *bind.TransactOpts, _futureA uint64, _futureTime uint64) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "rampA", _futureA, _futureTime)
}

// RampA is a paid mutator transaction binding the contract method 0x44915136.
//
// Solidity: function rampA(uint64 _futureA, uint64 _futureTime) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) RampA(_futureA uint64, _futureTime uint64) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.RampA(&_SyncSwapV2Pool.TransactOpts, _futureA, _futureTime)
}

// RampA is a paid mutator transaction binding the contract method 0x44915136.
//
// Solidity: function rampA(uint64 _futureA, uint64 _futureTime) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) RampA(_futureA uint64, _futureTime uint64) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.RampA(&_SyncSwapV2Pool.TransactOpts, _futureA, _futureTime)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.RenounceOwnership(&_SyncSwapV2Pool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.RenounceOwnership(&_SyncSwapV2Pool.TransactOpts)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _status) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) SetPaused(opts *bind.TransactOpts, _status bool) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "setPaused", _status)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _status) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) SetPaused(_status bool) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.SetPaused(&_SyncSwapV2Pool.TransactOpts, _status)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _status) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) SetPaused(_status bool) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.SetPaused(&_SyncSwapV2Pool.TransactOpts, _status)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Skim(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "skim", to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Skim(to common.Address) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Skim(&_SyncSwapV2Pool.TransactOpts, to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Skim(to common.Address) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Skim(&_SyncSwapV2Pool.TransactOpts, to)
}

// StopRampA is a paid mutator transaction binding the contract method 0xc4db7fa0.
//
// Solidity: function stopRampA() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) StopRampA(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "stopRampA")
}

// StopRampA is a paid mutator transaction binding the contract method 0xc4db7fa0.
//
// Solidity: function stopRampA() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) StopRampA() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.StopRampA(&_SyncSwapV2Pool.TransactOpts)
}

// StopRampA is a paid mutator transaction binding the contract method 0xc4db7fa0.
//
// Solidity: function stopRampA() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) StopRampA() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.StopRampA(&_SyncSwapV2Pool.TransactOpts)
}

// Swap is a paid mutator transaction binding the contract method 0x7132bb7f.
//
// Solidity: function swap(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Swap(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "swap", _data, _sender, _callback, _callbackData)
}

// Swap is a paid mutator transaction binding the contract method 0x7132bb7f.
//
// Solidity: function swap(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Swap(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Swap(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Swap is a paid mutator transaction binding the contract method 0x7132bb7f.
//
// Solidity: function swap(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Swap(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Swap(&_SyncSwapV2Pool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Sync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "sync")
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Sync() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Sync(&_SyncSwapV2Pool.TransactOpts)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Sync() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Sync(&_SyncSwapV2Pool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Transfer(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "transfer", _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Transfer(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Transfer(&_SyncSwapV2Pool.TransactOpts, _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Transfer(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Transfer(&_SyncSwapV2Pool.TransactOpts, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) TransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "transferFrom", _from, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) TransferFrom(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.TransferFrom(&_SyncSwapV2Pool.TransactOpts, _from, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) TransferFrom(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.TransferFrom(&_SyncSwapV2Pool.TransactOpts, _from, _to, _amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.TransferOwnership(&_SyncSwapV2Pool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.TransferOwnership(&_SyncSwapV2Pool.TransactOpts, newOwner)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapV2Pool.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolSession) Receive() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Receive(&_SyncSwapV2Pool.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SyncSwapV2Pool *SyncSwapV2PoolTransactorSession) Receive() (*types.Transaction, error) {
	return _SyncSwapV2Pool.Contract.Receive(&_SyncSwapV2Pool.TransactOpts)
}

// SyncSwapV2PoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolApprovalIterator struct {
	Event *SyncSwapV2PoolApproval // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolApproval)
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
		it.Event = new(SyncSwapV2PoolApproval)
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
func (it *SyncSwapV2PoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolApproval represents a Approval event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*SyncSwapV2PoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolApprovalIterator{contract: _SyncSwapV2Pool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolApproval)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseApproval(log types.Log) (*SyncSwapV2PoolApproval, error) {
	event := new(SyncSwapV2PoolApproval)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolBurnIterator struct {
	Event *SyncSwapV2PoolBurn // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolBurn)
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
		it.Event = new(SyncSwapV2PoolBurn)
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
func (it *SyncSwapV2PoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolBurn represents a Burn event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolBurn struct {
	Sender    common.Address
	Amount0   *big.Int
	Amount1   *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SyncSwapV2PoolBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolBurnIterator{contract: _SyncSwapV2Pool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolBurn)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseBurn(log types.Log) (*SyncSwapV2PoolBurn, error) {
	event := new(SyncSwapV2PoolBurn)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolFeeIterator is returned from FilterFee and is used to iterate over the raw logs and unpacked data for Fee events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolFeeIterator struct {
	Event *SyncSwapV2PoolFee // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolFee)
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
		it.Event = new(SyncSwapV2PoolFee)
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
func (it *SyncSwapV2PoolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolFee represents a Fee event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolFee struct {
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFee is a free log retrieval operation binding the contract event 0xa6205f24a082c01e6c705e20c1a026c246eedf9800b87b84440f05e8271aaf27.
//
// Solidity: event Fee(uint256 amount0, uint256 amount1)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterFee(opts *bind.FilterOpts) (*SyncSwapV2PoolFeeIterator, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Fee")
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolFeeIterator{contract: _SyncSwapV2Pool.contract, event: "Fee", logs: logs, sub: sub}, nil
}

// WatchFee is a free log subscription operation binding the contract event 0xa6205f24a082c01e6c705e20c1a026c246eedf9800b87b84440f05e8271aaf27.
//
// Solidity: event Fee(uint256 amount0, uint256 amount1)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchFee(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolFee) (event.Subscription, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Fee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolFee)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Fee", log); err != nil {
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

// ParseFee is a log parse operation binding the contract event 0xa6205f24a082c01e6c705e20c1a026c246eedf9800b87b84440f05e8271aaf27.
//
// Solidity: event Fee(uint256 amount0, uint256 amount1)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseFee(log types.Log) (*SyncSwapV2PoolFee, error) {
	event := new(SyncSwapV2PoolFee)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Fee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolFlashLoanIterator struct {
	Event *SyncSwapV2PoolFlashLoan // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolFlashLoan)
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
		it.Event = new(SyncSwapV2PoolFlashLoan)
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
func (it *SyncSwapV2PoolFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolFlashLoan represents a FlashLoan event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolFlashLoan struct {
	Recipient common.Address
	Token     common.Address
	Amount    *big.Int
	FeeAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address indexed recipient, address indexed token, uint256 amount, uint256 feeAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterFlashLoan(opts *bind.FilterOpts, recipient []common.Address, token []common.Address) (*SyncSwapV2PoolFlashLoanIterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "FlashLoan", recipientRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolFlashLoanIterator{contract: _SyncSwapV2Pool.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address indexed recipient, address indexed token, uint256 amount, uint256 feeAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolFlashLoan, recipient []common.Address, token []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "FlashLoan", recipientRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolFlashLoan)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "FlashLoan", log); err != nil {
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

// ParseFlashLoan is a log parse operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address indexed recipient, address indexed token, uint256 amount, uint256 feeAmount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseFlashLoan(log types.Log) (*SyncSwapV2PoolFlashLoan, error) {
	event := new(SyncSwapV2PoolFlashLoan)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolMintIterator struct {
	Event *SyncSwapV2PoolMint // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolMint)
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
		it.Event = new(SyncSwapV2PoolMint)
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
func (it *SyncSwapV2PoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolMint represents a Mint event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolMint struct {
	Sender    common.Address
	Amount0   *big.Int
	Amount1   *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SyncSwapV2PoolMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolMintIterator{contract: _SyncSwapV2Pool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolMint, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolMint)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseMint(log types.Log) (*SyncSwapV2PoolMint, error) {
	event := new(SyncSwapV2PoolMint)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolMintProtocolFeeIterator is returned from FilterMintProtocolFee and is used to iterate over the raw logs and unpacked data for MintProtocolFee events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolMintProtocolFeeIterator struct {
	Event *SyncSwapV2PoolMintProtocolFee // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolMintProtocolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolMintProtocolFee)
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
		it.Event = new(SyncSwapV2PoolMintProtocolFee)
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
func (it *SyncSwapV2PoolMintProtocolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolMintProtocolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolMintProtocolFee represents a MintProtocolFee event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolMintProtocolFee struct {
	FeeRecipient common.Address
	ProtocolFee  *big.Int
	Liquidity    *big.Int
	TotalSupply  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterMintProtocolFee is a free log retrieval operation binding the contract event 0x422815a3c1bfb8dd07ed3e682f42d4d640425d52f0b08da06718c8a2932e2802.
//
// Solidity: event MintProtocolFee(address indexed feeRecipient, uint24 protocolFee, uint256 liquidity, uint256 totalSupply)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterMintProtocolFee(opts *bind.FilterOpts, feeRecipient []common.Address) (*SyncSwapV2PoolMintProtocolFeeIterator, error) {

	var feeRecipientRule []interface{}
	for _, feeRecipientItem := range feeRecipient {
		feeRecipientRule = append(feeRecipientRule, feeRecipientItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "MintProtocolFee", feeRecipientRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolMintProtocolFeeIterator{contract: _SyncSwapV2Pool.contract, event: "MintProtocolFee", logs: logs, sub: sub}, nil
}

// WatchMintProtocolFee is a free log subscription operation binding the contract event 0x422815a3c1bfb8dd07ed3e682f42d4d640425d52f0b08da06718c8a2932e2802.
//
// Solidity: event MintProtocolFee(address indexed feeRecipient, uint24 protocolFee, uint256 liquidity, uint256 totalSupply)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchMintProtocolFee(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolMintProtocolFee, feeRecipient []common.Address) (event.Subscription, error) {

	var feeRecipientRule []interface{}
	for _, feeRecipientItem := range feeRecipient {
		feeRecipientRule = append(feeRecipientRule, feeRecipientItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "MintProtocolFee", feeRecipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolMintProtocolFee)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "MintProtocolFee", log); err != nil {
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

// ParseMintProtocolFee is a log parse operation binding the contract event 0x422815a3c1bfb8dd07ed3e682f42d4d640425d52f0b08da06718c8a2932e2802.
//
// Solidity: event MintProtocolFee(address indexed feeRecipient, uint24 protocolFee, uint256 liquidity, uint256 totalSupply)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseMintProtocolFee(log types.Log) (*SyncSwapV2PoolMintProtocolFee, error) {
	event := new(SyncSwapV2PoolMintProtocolFee)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "MintProtocolFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolOwnershipTransferredIterator struct {
	Event *SyncSwapV2PoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolOwnershipTransferred)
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
		it.Event = new(SyncSwapV2PoolOwnershipTransferred)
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
func (it *SyncSwapV2PoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolOwnershipTransferred represents a OwnershipTransferred event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SyncSwapV2PoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolOwnershipTransferredIterator{contract: _SyncSwapV2Pool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolOwnershipTransferred)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseOwnershipTransferred(log types.Log) (*SyncSwapV2PoolOwnershipTransferred, error) {
	event := new(SyncSwapV2PoolOwnershipTransferred)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolPausedIterator struct {
	Event *SyncSwapV2PoolPaused // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolPaused)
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
		it.Event = new(SyncSwapV2PoolPaused)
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
func (it *SyncSwapV2PoolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolPaused represents a Paused event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterPaused(opts *bind.FilterOpts) (*SyncSwapV2PoolPausedIterator, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolPausedIterator{contract: _SyncSwapV2Pool.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolPaused) (event.Subscription, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolPaused)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParsePaused(log types.Log) (*SyncSwapV2PoolPaused, error) {
	event := new(SyncSwapV2PoolPaused)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolSwapIterator struct {
	Event *SyncSwapV2PoolSwap // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolSwap)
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
		it.Event = new(SyncSwapV2PoolSwap)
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
func (it *SyncSwapV2PoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolSwap represents a Swap event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolSwap struct {
	Sender     common.Address
	Amount0In  *big.Int
	Amount1In  *big.Int
	Amount0Out *big.Int
	Amount1Out *big.Int
	To         common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SyncSwapV2PoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolSwapIterator{contract: _SyncSwapV2Pool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolSwap)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseSwap(log types.Log) (*SyncSwapV2PoolSwap, error) {
	event := new(SyncSwapV2PoolSwap)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolSwappedIterator is returned from FilterSwapped and is used to iterate over the raw logs and unpacked data for Swapped events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolSwappedIterator struct {
	Event *SyncSwapV2PoolSwapped // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolSwapped)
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
		it.Event = new(SyncSwapV2PoolSwapped)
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
func (it *SyncSwapV2PoolSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolSwapped represents a Swapped event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolSwapped struct {
	Sender    common.Address
	User      common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	SwapFee   *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapped is a free log retrieval operation binding the contract event 0xaa077b6dc26efdfd606d4340c04a5a222ff968ec199f0b184f4c0f7a5c8e8d71.
//
// Solidity: event Swapped(address indexed sender, address indexed user, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint24 swapFee, address to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterSwapped(opts *bind.FilterOpts, sender []common.Address, user []common.Address, tokenOut []common.Address) (*SyncSwapV2PoolSwappedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Swapped", senderRule, userRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolSwappedIterator{contract: _SyncSwapV2Pool.contract, event: "Swapped", logs: logs, sub: sub}, nil
}

// WatchSwapped is a free log subscription operation binding the contract event 0xaa077b6dc26efdfd606d4340c04a5a222ff968ec199f0b184f4c0f7a5c8e8d71.
//
// Solidity: event Swapped(address indexed sender, address indexed user, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint24 swapFee, address to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchSwapped(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolSwapped, sender []common.Address, user []common.Address, tokenOut []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Swapped", senderRule, userRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolSwapped)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Swapped", log); err != nil {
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

// ParseSwapped is a log parse operation binding the contract event 0xaa077b6dc26efdfd606d4340c04a5a222ff968ec199f0b184f4c0f7a5c8e8d71.
//
// Solidity: event Swapped(address indexed sender, address indexed user, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint24 swapFee, address to)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseSwapped(log types.Log) (*SyncSwapV2PoolSwapped, error) {
	event := new(SyncSwapV2PoolSwapped)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Swapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolSyncIterator struct {
	Event *SyncSwapV2PoolSync // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolSync)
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
		it.Event = new(SyncSwapV2PoolSync)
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
func (it *SyncSwapV2PoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolSync represents a Sync event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolSync struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterSync(opts *bind.FilterOpts) (*SyncSwapV2PoolSyncIterator, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolSyncIterator{contract: _SyncSwapV2Pool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolSync) (event.Subscription, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolSync)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseSync(log types.Log) (*SyncSwapV2PoolSync, error) {
	event := new(SyncSwapV2PoolSync)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolTransferIterator struct {
	Event *SyncSwapV2PoolTransfer // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolTransfer)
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
		it.Event = new(SyncSwapV2PoolTransfer)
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
func (it *SyncSwapV2PoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolTransfer represents a Transfer event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*SyncSwapV2PoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolTransferIterator{contract: _SyncSwapV2Pool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolTransfer)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseTransfer(log types.Log) (*SyncSwapV2PoolTransfer, error) {
	event := new(SyncSwapV2PoolTransfer)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapV2PoolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolUnpausedIterator struct {
	Event *SyncSwapV2PoolUnpaused // Event containing the contract specifics and raw log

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
func (it *SyncSwapV2PoolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapV2PoolUnpaused)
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
		it.Event = new(SyncSwapV2PoolUnpaused)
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
func (it *SyncSwapV2PoolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapV2PoolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapV2PoolUnpaused represents a Unpaused event raised by the SyncSwapV2Pool contract.
type SyncSwapV2PoolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*SyncSwapV2PoolUnpausedIterator, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &SyncSwapV2PoolUnpausedIterator{contract: _SyncSwapV2Pool.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *SyncSwapV2PoolUnpaused) (event.Subscription, error) {

	logs, sub, err := _SyncSwapV2Pool.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapV2PoolUnpaused)
				if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_SyncSwapV2Pool *SyncSwapV2PoolFilterer) ParseUnpaused(log types.Log) (*SyncSwapV2PoolUnpaused, error) {
	event := new(SyncSwapV2PoolUnpaused)
	if err := _SyncSwapV2Pool.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
