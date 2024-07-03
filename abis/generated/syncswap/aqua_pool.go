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

// IAquaPoolTokenAmount is an auto generated low-level Go binding around an user-defined struct.
type IAquaPoolTokenAmount struct {
	Token  common.Address
	Amount *big.Int
}

// SyncSwapAquaPoolMetaData contains all meta data concerning the SyncSwapAquaPool contract.
var SyncSwapAquaPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ETHTransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Expired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidityMinted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Loss\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Overflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferFailed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"name\":\"Fee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"}],\"name\":\"FlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"}],\"name\":\"MintProtocolFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentA\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"futureA\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentGamma\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"futureGamma\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"futureTime\",\"type\":\"uint256\"}],\"name\":\"RampParams\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"allowedExtraProfit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"adjustmentStep\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maTime\",\"type\":\"uint256\"}],\"name\":\"SetRebalancingParams\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentA\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentGamma\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stopTime\",\"type\":\"uint256\"}],\"name\":\"StopRampParams\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newInvariant\",\"type\":\"uint256\"}],\"name\":\"UpdateInvariant\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"xcpProfit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"virtualPrice\",\"type\":\"uint256\"}],\"name\":\"UpdatePoolProfit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newPriceScale\",\"type\":\"uint256\"}],\"name\":\"UpdatePriceScale\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MATH\",\"outputs\":[{\"internalType\":\"contractICryptoMath\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"burn\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIAquaPool.TokenAmount[]\",\"name\":\"_amounts\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"burnSingle\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIAquaPool.TokenAmount\",\"name\":\"_tokenAmount\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cachedPriceOracle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"a\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gamma\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isToken0Out\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"updateInvariant\",\"type\":\"bool\"}],\"name\":\"calculateSingleWithdrawAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"contractICryptoPoolFactory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"flashFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC3156FlashBorrower\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"getAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAssets\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"assets\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getParams\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"a\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gamma\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"futureTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPriceOracle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_reserve1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenOut\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getSwapFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"_swapFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVirtualPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"invariantLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastPrices\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastPricesTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"master\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"maxFlashLoan\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"_v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"_r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"}],\"name\":\"permit2\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolParams\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"initialA\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"futureA\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"initialGamma\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"futureGamma\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"initialTime\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"futureTime\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolType\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolVersion\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceScale\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_futureA\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_futureGamma\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"_futureTime\",\"type\":\"uint32\"}],\"name\":\"rampParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebalancingParams\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"allowedExtraProfit\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"adjustmentStep\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"maTime\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reentrantStatus\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserve0\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve0\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserve1\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_status\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_allowedExtraProfit\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_adjustmentStep\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"_maTime\",\"type\":\"uint32\"}],\"name\":\"setRebalancingParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stopRampParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceID\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_callback\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_callbackData\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIAquaPool.TokenAmount\",\"name\":\"_tokenAmount\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0PrecisionMultiplier\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1PrecisionMultiplier\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"updateCryptoMath\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"virtualPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"xcpProfit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"xcpProfitLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// SyncSwapAquaPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use SyncSwapAquaPoolMetaData.ABI instead.
var SyncSwapAquaPoolABI = SyncSwapAquaPoolMetaData.ABI

// SyncSwapAquaPool is an auto generated Go binding around an Ethereum contract.
type SyncSwapAquaPool struct {
	SyncSwapAquaPoolCaller     // Read-only binding to the contract
	SyncSwapAquaPoolTransactor // Write-only binding to the contract
	SyncSwapAquaPoolFilterer   // Log filterer for contract events
}

// SyncSwapAquaPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type SyncSwapAquaPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapAquaPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SyncSwapAquaPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapAquaPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SyncSwapAquaPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapAquaPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SyncSwapAquaPoolSession struct {
	Contract     *SyncSwapAquaPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SyncSwapAquaPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SyncSwapAquaPoolCallerSession struct {
	Contract *SyncSwapAquaPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// SyncSwapAquaPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SyncSwapAquaPoolTransactorSession struct {
	Contract     *SyncSwapAquaPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// SyncSwapAquaPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type SyncSwapAquaPoolRaw struct {
	Contract *SyncSwapAquaPool // Generic contract binding to access the raw methods on
}

// SyncSwapAquaPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SyncSwapAquaPoolCallerRaw struct {
	Contract *SyncSwapAquaPoolCaller // Generic read-only contract binding to access the raw methods on
}

// SyncSwapAquaPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SyncSwapAquaPoolTransactorRaw struct {
	Contract *SyncSwapAquaPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSyncSwapAquaPool creates a new instance of SyncSwapAquaPool, bound to a specific deployed contract.
func NewSyncSwapAquaPool(address common.Address, backend bind.ContractBackend) (*SyncSwapAquaPool, error) {
	contract, err := bindSyncSwapAquaPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPool{SyncSwapAquaPoolCaller: SyncSwapAquaPoolCaller{contract: contract}, SyncSwapAquaPoolTransactor: SyncSwapAquaPoolTransactor{contract: contract}, SyncSwapAquaPoolFilterer: SyncSwapAquaPoolFilterer{contract: contract}}, nil
}

// NewSyncSwapAquaPoolCaller creates a new read-only instance of SyncSwapAquaPool, bound to a specific deployed contract.
func NewSyncSwapAquaPoolCaller(address common.Address, caller bind.ContractCaller) (*SyncSwapAquaPoolCaller, error) {
	contract, err := bindSyncSwapAquaPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolCaller{contract: contract}, nil
}

// NewSyncSwapAquaPoolTransactor creates a new write-only instance of SyncSwapAquaPool, bound to a specific deployed contract.
func NewSyncSwapAquaPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*SyncSwapAquaPoolTransactor, error) {
	contract, err := bindSyncSwapAquaPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolTransactor{contract: contract}, nil
}

// NewSyncSwapAquaPoolFilterer creates a new log filterer instance of SyncSwapAquaPool, bound to a specific deployed contract.
func NewSyncSwapAquaPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*SyncSwapAquaPoolFilterer, error) {
	contract, err := bindSyncSwapAquaPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolFilterer{contract: contract}, nil
}

// bindSyncSwapAquaPool binds a generic wrapper to an already deployed contract.
func bindSyncSwapAquaPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SyncSwapAquaPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SyncSwapAquaPool *SyncSwapAquaPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SyncSwapAquaPool.Contract.SyncSwapAquaPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SyncSwapAquaPool *SyncSwapAquaPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.SyncSwapAquaPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SyncSwapAquaPool *SyncSwapAquaPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.SyncSwapAquaPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SyncSwapAquaPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _SyncSwapAquaPool.Contract.DOMAINSEPARATOR(&_SyncSwapAquaPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _SyncSwapAquaPool.Contract.DOMAINSEPARATOR(&_SyncSwapAquaPool.CallOpts)
}

// MATH is a free data retrieval call binding the contract method 0xed6c1546.
//
// Solidity: function MATH() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) MATH(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "MATH")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MATH is a free data retrieval call binding the contract method 0xed6c1546.
//
// Solidity: function MATH() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) MATH() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.MATH(&_SyncSwapAquaPool.CallOpts)
}

// MATH is a free data retrieval call binding the contract method 0xed6c1546.
//
// Solidity: function MATH() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) MATH() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.MATH(&_SyncSwapAquaPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Allowance(&_SyncSwapAquaPool.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Allowance(&_SyncSwapAquaPool.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.BalanceOf(&_SyncSwapAquaPool.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.BalanceOf(&_SyncSwapAquaPool.CallOpts, arg0)
}

// CachedPriceOracle is a free data retrieval call binding the contract method 0xe7231d24.
//
// Solidity: function cachedPriceOracle() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) CachedPriceOracle(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "cachedPriceOracle")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CachedPriceOracle is a free data retrieval call binding the contract method 0xe7231d24.
//
// Solidity: function cachedPriceOracle() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) CachedPriceOracle() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.CachedPriceOracle(&_SyncSwapAquaPool.CallOpts)
}

// CachedPriceOracle is a free data retrieval call binding the contract method 0xe7231d24.
//
// Solidity: function cachedPriceOracle() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) CachedPriceOracle() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.CachedPriceOracle(&_SyncSwapAquaPool.CallOpts)
}

// CalculateSingleWithdrawAmount is a free data retrieval call binding the contract method 0x3e5e465e.
//
// Solidity: function calculateSingleWithdrawAmount(address _sender, uint256 a, uint256 gamma, uint256 liquidity, bool isToken0Out, bool updateInvariant) view returns(uint256, uint256, uint256, uint256, uint24)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) CalculateSingleWithdrawAmount(opts *bind.CallOpts, _sender common.Address, a *big.Int, gamma *big.Int, liquidity *big.Int, isToken0Out bool, updateInvariant bool) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "calculateSingleWithdrawAmount", _sender, a, gamma, liquidity, isToken0Out, updateInvariant)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	out4 := *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, out4, err

}

// CalculateSingleWithdrawAmount is a free data retrieval call binding the contract method 0x3e5e465e.
//
// Solidity: function calculateSingleWithdrawAmount(address _sender, uint256 a, uint256 gamma, uint256 liquidity, bool isToken0Out, bool updateInvariant) view returns(uint256, uint256, uint256, uint256, uint24)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) CalculateSingleWithdrawAmount(_sender common.Address, a *big.Int, gamma *big.Int, liquidity *big.Int, isToken0Out bool, updateInvariant bool) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _SyncSwapAquaPool.Contract.CalculateSingleWithdrawAmount(&_SyncSwapAquaPool.CallOpts, _sender, a, gamma, liquidity, isToken0Out, updateInvariant)
}

// CalculateSingleWithdrawAmount is a free data retrieval call binding the contract method 0x3e5e465e.
//
// Solidity: function calculateSingleWithdrawAmount(address _sender, uint256 a, uint256 gamma, uint256 liquidity, bool isToken0Out, bool updateInvariant) view returns(uint256, uint256, uint256, uint256, uint24)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) CalculateSingleWithdrawAmount(_sender common.Address, a *big.Int, gamma *big.Int, liquidity *big.Int, isToken0Out bool, updateInvariant bool) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _SyncSwapAquaPool.Contract.CalculateSingleWithdrawAmount(&_SyncSwapAquaPool.CallOpts, _sender, a, gamma, liquidity, isToken0Out, updateInvariant)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Decimals() (uint8, error) {
	return _SyncSwapAquaPool.Contract.Decimals(&_SyncSwapAquaPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Decimals() (uint8, error) {
	return _SyncSwapAquaPool.Contract.Decimals(&_SyncSwapAquaPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Factory() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Factory(&_SyncSwapAquaPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Factory() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Factory(&_SyncSwapAquaPool.CallOpts)
}

// FlashFee is a free data retrieval call binding the contract method 0xd9d98ce4.
//
// Solidity: function flashFee(address , uint256 amount) pure returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) FlashFee(opts *bind.CallOpts, arg0 common.Address, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "flashFee", arg0, amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FlashFee is a free data retrieval call binding the contract method 0xd9d98ce4.
//
// Solidity: function flashFee(address , uint256 amount) pure returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) FlashFee(arg0 common.Address, amount *big.Int) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.FlashFee(&_SyncSwapAquaPool.CallOpts, arg0, amount)
}

// FlashFee is a free data retrieval call binding the contract method 0xd9d98ce4.
//
// Solidity: function flashFee(address , uint256 amount) pure returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) FlashFee(arg0 common.Address, amount *big.Int) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.FlashFee(&_SyncSwapAquaPool.CallOpts, arg0, amount)
}

// GetAmountIn is a free data retrieval call binding the contract method 0xa287c795.
//
// Solidity: function getAmountIn(address , uint256 , address ) pure returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetAmountIn(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int, arg2 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getAmountIn", arg0, arg1, arg2)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0xa287c795.
//
// Solidity: function getAmountIn(address , uint256 , address ) pure returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetAmountIn(arg0 common.Address, arg1 *big.Int, arg2 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetAmountIn(&_SyncSwapAquaPool.CallOpts, arg0, arg1, arg2)
}

// GetAmountIn is a free data retrieval call binding the contract method 0xa287c795.
//
// Solidity: function getAmountIn(address , uint256 , address ) pure returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetAmountIn(arg0 common.Address, arg1 *big.Int, arg2 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetAmountIn(&_SyncSwapAquaPool.CallOpts, arg0, arg1, arg2)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xff9c8ac6.
//
// Solidity: function getAmountOut(address tokenIn, uint256 amountIn, address sender) view returns(uint256 amountOut)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetAmountOut(opts *bind.CallOpts, tokenIn common.Address, amountIn *big.Int, sender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getAmountOut", tokenIn, amountIn, sender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0xff9c8ac6.
//
// Solidity: function getAmountOut(address tokenIn, uint256 amountIn, address sender) view returns(uint256 amountOut)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetAmountOut(tokenIn common.Address, amountIn *big.Int, sender common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetAmountOut(&_SyncSwapAquaPool.CallOpts, tokenIn, amountIn, sender)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xff9c8ac6.
//
// Solidity: function getAmountOut(address tokenIn, uint256 amountIn, address sender) view returns(uint256 amountOut)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetAmountOut(tokenIn common.Address, amountIn *big.Int, sender common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetAmountOut(&_SyncSwapAquaPool.CallOpts, tokenIn, amountIn, sender)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetAssets(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getAssets")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetAssets() ([]common.Address, error) {
	return _SyncSwapAquaPool.Contract.GetAssets(&_SyncSwapAquaPool.CallOpts)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetAssets() ([]common.Address, error) {
	return _SyncSwapAquaPool.Contract.GetAssets(&_SyncSwapAquaPool.CallOpts)
}

// GetParams is a free data retrieval call binding the contract method 0x5e615a6b.
//
// Solidity: function getParams() view returns(uint256 a, uint256 gamma, uint256 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetParams(opts *bind.CallOpts) (struct {
	A          *big.Int
	Gamma      *big.Int
	FutureTime *big.Int
}, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getParams")

	outstruct := new(struct {
		A          *big.Int
		Gamma      *big.Int
		FutureTime *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.A = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Gamma = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FutureTime = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetParams is a free data retrieval call binding the contract method 0x5e615a6b.
//
// Solidity: function getParams() view returns(uint256 a, uint256 gamma, uint256 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetParams() (struct {
	A          *big.Int
	Gamma      *big.Int
	FutureTime *big.Int
}, error) {
	return _SyncSwapAquaPool.Contract.GetParams(&_SyncSwapAquaPool.CallOpts)
}

// GetParams is a free data retrieval call binding the contract method 0x5e615a6b.
//
// Solidity: function getParams() view returns(uint256 a, uint256 gamma, uint256 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetParams() (struct {
	A          *big.Int
	Gamma      *big.Int
	FutureTime *big.Int
}, error) {
	return _SyncSwapAquaPool.Contract.GetParams(&_SyncSwapAquaPool.CallOpts)
}

// GetPriceOracle is a free data retrieval call binding the contract method 0xfca513a8.
//
// Solidity: function getPriceOracle() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetPriceOracle(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getPriceOracle")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPriceOracle is a free data retrieval call binding the contract method 0xfca513a8.
//
// Solidity: function getPriceOracle() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetPriceOracle() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetPriceOracle(&_SyncSwapAquaPool.CallOpts)
}

// GetPriceOracle is a free data retrieval call binding the contract method 0xfca513a8.
//
// Solidity: function getPriceOracle() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetPriceOracle() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetPriceOracle(&_SyncSwapAquaPool.CallOpts)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(uint24)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetProtocolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getProtocolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(uint24)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetProtocolFee() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetProtocolFee(&_SyncSwapAquaPool.CallOpts)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(uint24)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetProtocolFee() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetProtocolFee(&_SyncSwapAquaPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getReserves")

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
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _SyncSwapAquaPool.Contract.GetReserves(&_SyncSwapAquaPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _SyncSwapAquaPool.Contract.GetReserves(&_SyncSwapAquaPool.CallOpts)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x8b4c5470.
//
// Solidity: function getSwapFee(address _sender, address _tokenIn, address _tokenOut, bytes data) view returns(uint24 _swapFee)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetSwapFee(opts *bind.CallOpts, _sender common.Address, _tokenIn common.Address, _tokenOut common.Address, data []byte) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getSwapFee", _sender, _tokenIn, _tokenOut, data)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFee is a free data retrieval call binding the contract method 0x8b4c5470.
//
// Solidity: function getSwapFee(address _sender, address _tokenIn, address _tokenOut, bytes data) view returns(uint24 _swapFee)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetSwapFee(_sender common.Address, _tokenIn common.Address, _tokenOut common.Address, data []byte) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetSwapFee(&_SyncSwapAquaPool.CallOpts, _sender, _tokenIn, _tokenOut, data)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x8b4c5470.
//
// Solidity: function getSwapFee(address _sender, address _tokenIn, address _tokenOut, bytes data) view returns(uint24 _swapFee)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetSwapFee(_sender common.Address, _tokenIn common.Address, _tokenOut common.Address, data []byte) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetSwapFee(&_SyncSwapAquaPool.CallOpts, _sender, _tokenIn, _tokenOut, data)
}

// GetVirtualPrice is a free data retrieval call binding the contract method 0xe25aa5fa.
//
// Solidity: function getVirtualPrice() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) GetVirtualPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "getVirtualPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVirtualPrice is a free data retrieval call binding the contract method 0xe25aa5fa.
//
// Solidity: function getVirtualPrice() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) GetVirtualPrice() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetVirtualPrice(&_SyncSwapAquaPool.CallOpts)
}

// GetVirtualPrice is a free data retrieval call binding the contract method 0xe25aa5fa.
//
// Solidity: function getVirtualPrice() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) GetVirtualPrice() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.GetVirtualPrice(&_SyncSwapAquaPool.CallOpts)
}

// InvariantLast is a free data retrieval call binding the contract method 0x07f293f7.
//
// Solidity: function invariantLast() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) InvariantLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "invariantLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InvariantLast is a free data retrieval call binding the contract method 0x07f293f7.
//
// Solidity: function invariantLast() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) InvariantLast() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.InvariantLast(&_SyncSwapAquaPool.CallOpts)
}

// InvariantLast is a free data retrieval call binding the contract method 0x07f293f7.
//
// Solidity: function invariantLast() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) InvariantLast() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.InvariantLast(&_SyncSwapAquaPool.CallOpts)
}

// LastPrices is a free data retrieval call binding the contract method 0xe3bba716.
//
// Solidity: function lastPrices() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) LastPrices(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "lastPrices")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastPrices is a free data retrieval call binding the contract method 0xe3bba716.
//
// Solidity: function lastPrices() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) LastPrices() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.LastPrices(&_SyncSwapAquaPool.CallOpts)
}

// LastPrices is a free data retrieval call binding the contract method 0xe3bba716.
//
// Solidity: function lastPrices() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) LastPrices() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.LastPrices(&_SyncSwapAquaPool.CallOpts)
}

// LastPricesTimestamp is a free data retrieval call binding the contract method 0x91e4bb34.
//
// Solidity: function lastPricesTimestamp() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) LastPricesTimestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "lastPricesTimestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastPricesTimestamp is a free data retrieval call binding the contract method 0x91e4bb34.
//
// Solidity: function lastPricesTimestamp() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) LastPricesTimestamp() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.LastPricesTimestamp(&_SyncSwapAquaPool.CallOpts)
}

// LastPricesTimestamp is a free data retrieval call binding the contract method 0x91e4bb34.
//
// Solidity: function lastPricesTimestamp() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) LastPricesTimestamp() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.LastPricesTimestamp(&_SyncSwapAquaPool.CallOpts)
}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Master(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "master")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Master() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Master(&_SyncSwapAquaPool.CallOpts)
}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Master() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Master(&_SyncSwapAquaPool.CallOpts)
}

// MaxFlashLoan is a free data retrieval call binding the contract method 0x613255ab.
//
// Solidity: function maxFlashLoan(address token) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) MaxFlashLoan(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "maxFlashLoan", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxFlashLoan is a free data retrieval call binding the contract method 0x613255ab.
//
// Solidity: function maxFlashLoan(address token) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) MaxFlashLoan(token common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.MaxFlashLoan(&_SyncSwapAquaPool.CallOpts, token)
}

// MaxFlashLoan is a free data retrieval call binding the contract method 0x613255ab.
//
// Solidity: function maxFlashLoan(address token) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) MaxFlashLoan(token common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.MaxFlashLoan(&_SyncSwapAquaPool.CallOpts, token)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Name() (string, error) {
	return _SyncSwapAquaPool.Contract.Name(&_SyncSwapAquaPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Name() (string, error) {
	return _SyncSwapAquaPool.Contract.Name(&_SyncSwapAquaPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Nonces(&_SyncSwapAquaPool.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Nonces(&_SyncSwapAquaPool.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Owner() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Owner(&_SyncSwapAquaPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Owner() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Owner(&_SyncSwapAquaPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Paused() (bool, error) {
	return _SyncSwapAquaPool.Contract.Paused(&_SyncSwapAquaPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Paused() (bool, error) {
	return _SyncSwapAquaPool.Contract.Paused(&_SyncSwapAquaPool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(uint32 initialA, uint32 futureA, uint64 initialGamma, uint64 futureGamma, uint32 initialTime, uint32 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) PoolParams(opts *bind.CallOpts) (struct {
	InitialA     uint32
	FutureA      uint32
	InitialGamma uint64
	FutureGamma  uint64
	InitialTime  uint32
	FutureTime   uint32
}, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "poolParams")

	outstruct := new(struct {
		InitialA     uint32
		FutureA      uint32
		InitialGamma uint64
		FutureGamma  uint64
		InitialTime  uint32
		FutureTime   uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.InitialA = *abi.ConvertType(out[0], new(uint32)).(*uint32)
	outstruct.FutureA = *abi.ConvertType(out[1], new(uint32)).(*uint32)
	outstruct.InitialGamma = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.FutureGamma = *abi.ConvertType(out[3], new(uint64)).(*uint64)
	outstruct.InitialTime = *abi.ConvertType(out[4], new(uint32)).(*uint32)
	outstruct.FutureTime = *abi.ConvertType(out[5], new(uint32)).(*uint32)

	return *outstruct, err

}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(uint32 initialA, uint32 futureA, uint64 initialGamma, uint64 futureGamma, uint32 initialTime, uint32 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) PoolParams() (struct {
	InitialA     uint32
	FutureA      uint32
	InitialGamma uint64
	FutureGamma  uint64
	InitialTime  uint32
	FutureTime   uint32
}, error) {
	return _SyncSwapAquaPool.Contract.PoolParams(&_SyncSwapAquaPool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(uint32 initialA, uint32 futureA, uint64 initialGamma, uint64 futureGamma, uint32 initialTime, uint32 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) PoolParams() (struct {
	InitialA     uint32
	FutureA      uint32
	InitialGamma uint64
	FutureGamma  uint64
	InitialTime  uint32
	FutureTime   uint32
}, error) {
	return _SyncSwapAquaPool.Contract.PoolParams(&_SyncSwapAquaPool.CallOpts)
}

// PoolType is a free data retrieval call binding the contract method 0xb1dd61b6.
//
// Solidity: function poolType() view returns(uint16)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) PoolType(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "poolType")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// PoolType is a free data retrieval call binding the contract method 0xb1dd61b6.
//
// Solidity: function poolType() view returns(uint16)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) PoolType() (uint16, error) {
	return _SyncSwapAquaPool.Contract.PoolType(&_SyncSwapAquaPool.CallOpts)
}

// PoolType is a free data retrieval call binding the contract method 0xb1dd61b6.
//
// Solidity: function poolType() view returns(uint16)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) PoolType() (uint16, error) {
	return _SyncSwapAquaPool.Contract.PoolType(&_SyncSwapAquaPool.CallOpts)
}

// PoolVersion is a free data retrieval call binding the contract method 0xda815731.
//
// Solidity: function poolVersion() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) PoolVersion(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "poolVersion")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolVersion is a free data retrieval call binding the contract method 0xda815731.
//
// Solidity: function poolVersion() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) PoolVersion() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.PoolVersion(&_SyncSwapAquaPool.CallOpts)
}

// PoolVersion is a free data retrieval call binding the contract method 0xda815731.
//
// Solidity: function poolVersion() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) PoolVersion() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.PoolVersion(&_SyncSwapAquaPool.CallOpts)
}

// PriceScale is a free data retrieval call binding the contract method 0xa0fbddaf.
//
// Solidity: function priceScale() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) PriceScale(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "priceScale")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PriceScale is a free data retrieval call binding the contract method 0xa0fbddaf.
//
// Solidity: function priceScale() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) PriceScale() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.PriceScale(&_SyncSwapAquaPool.CallOpts)
}

// PriceScale is a free data retrieval call binding the contract method 0xa0fbddaf.
//
// Solidity: function priceScale() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) PriceScale() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.PriceScale(&_SyncSwapAquaPool.CallOpts)
}

// RebalancingParams is a free data retrieval call binding the contract method 0xbc4041db.
//
// Solidity: function rebalancingParams() view returns(uint64 allowedExtraProfit, uint64 adjustmentStep, uint32 maTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) RebalancingParams(opts *bind.CallOpts) (struct {
	AllowedExtraProfit uint64
	AdjustmentStep     uint64
	MaTime             uint32
}, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "rebalancingParams")

	outstruct := new(struct {
		AllowedExtraProfit uint64
		AdjustmentStep     uint64
		MaTime             uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AllowedExtraProfit = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.AdjustmentStep = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.MaTime = *abi.ConvertType(out[2], new(uint32)).(*uint32)

	return *outstruct, err

}

// RebalancingParams is a free data retrieval call binding the contract method 0xbc4041db.
//
// Solidity: function rebalancingParams() view returns(uint64 allowedExtraProfit, uint64 adjustmentStep, uint32 maTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) RebalancingParams() (struct {
	AllowedExtraProfit uint64
	AdjustmentStep     uint64
	MaTime             uint32
}, error) {
	return _SyncSwapAquaPool.Contract.RebalancingParams(&_SyncSwapAquaPool.CallOpts)
}

// RebalancingParams is a free data retrieval call binding the contract method 0xbc4041db.
//
// Solidity: function rebalancingParams() view returns(uint64 allowedExtraProfit, uint64 adjustmentStep, uint32 maTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) RebalancingParams() (struct {
	AllowedExtraProfit uint64
	AdjustmentStep     uint64
	MaTime             uint32
}, error) {
	return _SyncSwapAquaPool.Contract.RebalancingParams(&_SyncSwapAquaPool.CallOpts)
}

// ReentrantStatus is a free data retrieval call binding the contract method 0xd6ea073d.
//
// Solidity: function reentrantStatus() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) ReentrantStatus(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "reentrantStatus")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReentrantStatus is a free data retrieval call binding the contract method 0xd6ea073d.
//
// Solidity: function reentrantStatus() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) ReentrantStatus() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.ReentrantStatus(&_SyncSwapAquaPool.CallOpts)
}

// ReentrantStatus is a free data retrieval call binding the contract method 0xd6ea073d.
//
// Solidity: function reentrantStatus() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) ReentrantStatus() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.ReentrantStatus(&_SyncSwapAquaPool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256 _reserve0)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Reserve0(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "reserve0")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256 _reserve0)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Reserve0() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Reserve0(&_SyncSwapAquaPool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256 _reserve0)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Reserve0() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Reserve0(&_SyncSwapAquaPool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256 _reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Reserve1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "reserve1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256 _reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Reserve1() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Reserve1(&_SyncSwapAquaPool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256 _reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Reserve1() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Reserve1(&_SyncSwapAquaPool.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) pure returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) SupportsInterface(opts *bind.CallOpts, interfaceID [4]byte) (bool, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "supportsInterface", interfaceID)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) pure returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) SupportsInterface(interfaceID [4]byte) (bool, error) {
	return _SyncSwapAquaPool.Contract.SupportsInterface(&_SyncSwapAquaPool.CallOpts, interfaceID)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) pure returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) SupportsInterface(interfaceID [4]byte) (bool, error) {
	return _SyncSwapAquaPool.Contract.SupportsInterface(&_SyncSwapAquaPool.CallOpts, interfaceID)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Symbol() (string, error) {
	return _SyncSwapAquaPool.Contract.Symbol(&_SyncSwapAquaPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Symbol() (string, error) {
	return _SyncSwapAquaPool.Contract.Symbol(&_SyncSwapAquaPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Token0() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Token0(&_SyncSwapAquaPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Token0() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Token0(&_SyncSwapAquaPool.CallOpts)
}

// Token0PrecisionMultiplier is a free data retrieval call binding the contract method 0xbaa8c7cb.
//
// Solidity: function token0PrecisionMultiplier() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Token0PrecisionMultiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "token0PrecisionMultiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Token0PrecisionMultiplier is a free data retrieval call binding the contract method 0xbaa8c7cb.
//
// Solidity: function token0PrecisionMultiplier() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Token0PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Token0PrecisionMultiplier(&_SyncSwapAquaPool.CallOpts)
}

// Token0PrecisionMultiplier is a free data retrieval call binding the contract method 0xbaa8c7cb.
//
// Solidity: function token0PrecisionMultiplier() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Token0PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Token0PrecisionMultiplier(&_SyncSwapAquaPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Token1() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Token1(&_SyncSwapAquaPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Token1() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Token1(&_SyncSwapAquaPool.CallOpts)
}

// Token1PrecisionMultiplier is a free data retrieval call binding the contract method 0x4e25dc47.
//
// Solidity: function token1PrecisionMultiplier() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Token1PrecisionMultiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "token1PrecisionMultiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Token1PrecisionMultiplier is a free data retrieval call binding the contract method 0x4e25dc47.
//
// Solidity: function token1PrecisionMultiplier() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Token1PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Token1PrecisionMultiplier(&_SyncSwapAquaPool.CallOpts)
}

// Token1PrecisionMultiplier is a free data retrieval call binding the contract method 0x4e25dc47.
//
// Solidity: function token1PrecisionMultiplier() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Token1PrecisionMultiplier() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.Token1PrecisionMultiplier(&_SyncSwapAquaPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) TotalSupply() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.TotalSupply(&_SyncSwapAquaPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.TotalSupply(&_SyncSwapAquaPool.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Vault() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Vault(&_SyncSwapAquaPool.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) Vault() (common.Address, error) {
	return _SyncSwapAquaPool.Contract.Vault(&_SyncSwapAquaPool.CallOpts)
}

// VirtualPrice is a free data retrieval call binding the contract method 0x8ea875f3.
//
// Solidity: function virtualPrice() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) VirtualPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "virtualPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VirtualPrice is a free data retrieval call binding the contract method 0x8ea875f3.
//
// Solidity: function virtualPrice() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) VirtualPrice() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.VirtualPrice(&_SyncSwapAquaPool.CallOpts)
}

// VirtualPrice is a free data retrieval call binding the contract method 0x8ea875f3.
//
// Solidity: function virtualPrice() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) VirtualPrice() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.VirtualPrice(&_SyncSwapAquaPool.CallOpts)
}

// XcpProfit is a free data retrieval call binding the contract method 0x370a4867.
//
// Solidity: function xcpProfit() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) XcpProfit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "xcpProfit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// XcpProfit is a free data retrieval call binding the contract method 0x370a4867.
//
// Solidity: function xcpProfit() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) XcpProfit() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.XcpProfit(&_SyncSwapAquaPool.CallOpts)
}

// XcpProfit is a free data retrieval call binding the contract method 0x370a4867.
//
// Solidity: function xcpProfit() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) XcpProfit() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.XcpProfit(&_SyncSwapAquaPool.CallOpts)
}

// XcpProfitLast is a free data retrieval call binding the contract method 0x96e591a6.
//
// Solidity: function xcpProfitLast() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCaller) XcpProfitLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapAquaPool.contract.Call(opts, &out, "xcpProfitLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// XcpProfitLast is a free data retrieval call binding the contract method 0x96e591a6.
//
// Solidity: function xcpProfitLast() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) XcpProfitLast() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.XcpProfitLast(&_SyncSwapAquaPool.CallOpts)
}

// XcpProfitLast is a free data retrieval call binding the contract method 0x96e591a6.
//
// Solidity: function xcpProfitLast() view returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolCallerSession) XcpProfitLast() (*big.Int, error) {
	return _SyncSwapAquaPool.Contract.XcpProfitLast(&_SyncSwapAquaPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Approve(opts *bind.TransactOpts, _spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "approve", _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Approve(&_SyncSwapAquaPool.TransactOpts, _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Approve(&_SyncSwapAquaPool.TransactOpts, _spender, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0xf66eab5b.
//
// Solidity: function burn(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256)[] _amounts)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Burn(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "burn", _data, _sender, _callback, _callbackData)
}

// Burn is a paid mutator transaction binding the contract method 0xf66eab5b.
//
// Solidity: function burn(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256)[] _amounts)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Burn(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Burn(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Burn is a paid mutator transaction binding the contract method 0xf66eab5b.
//
// Solidity: function burn(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256)[] _amounts)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Burn(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Burn(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// BurnSingle is a paid mutator transaction binding the contract method 0x27b0bcea.
//
// Solidity: function burnSingle(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) BurnSingle(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "burnSingle", _data, _sender, _callback, _callbackData)
}

// BurnSingle is a paid mutator transaction binding the contract method 0x27b0bcea.
//
// Solidity: function burnSingle(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) BurnSingle(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.BurnSingle(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// BurnSingle is a paid mutator transaction binding the contract method 0x27b0bcea.
//
// Solidity: function burnSingle(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) BurnSingle(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.BurnSingle(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// ClaimProtocolFee is a paid mutator transaction binding the contract method 0xaaf4a966.
//
// Solidity: function claimProtocolFee() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) ClaimProtocolFee(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "claimProtocolFee")
}

// ClaimProtocolFee is a paid mutator transaction binding the contract method 0xaaf4a966.
//
// Solidity: function claimProtocolFee() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) ClaimProtocolFee() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.ClaimProtocolFee(&_SyncSwapAquaPool.TransactOpts)
}

// ClaimProtocolFee is a paid mutator transaction binding the contract method 0xaaf4a966.
//
// Solidity: function claimProtocolFee() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) ClaimProtocolFee() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.ClaimProtocolFee(&_SyncSwapAquaPool.TransactOpts)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address receiver, address token, uint256 amount, bytes userData) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) FlashLoan(opts *bind.TransactOpts, receiver common.Address, token common.Address, amount *big.Int, userData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "flashLoan", receiver, token, amount, userData)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address receiver, address token, uint256 amount, bytes userData) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) FlashLoan(receiver common.Address, token common.Address, amount *big.Int, userData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.FlashLoan(&_SyncSwapAquaPool.TransactOpts, receiver, token, amount, userData)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address receiver, address token, uint256 amount, bytes userData) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) FlashLoan(receiver common.Address, token common.Address, amount *big.Int, userData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.FlashLoan(&_SyncSwapAquaPool.TransactOpts, receiver, token, amount, userData)
}

// Mint is a paid mutator transaction binding the contract method 0x03e7286a.
//
// Solidity: function mint(bytes _data, address _sender, address _callback, bytes _callbackData) returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Mint(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "mint", _data, _sender, _callback, _callbackData)
}

// Mint is a paid mutator transaction binding the contract method 0x03e7286a.
//
// Solidity: function mint(bytes _data, address _sender, address _callback, bytes _callbackData) returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Mint(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Mint(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Mint is a paid mutator transaction binding the contract method 0x03e7286a.
//
// Solidity: function mint(bytes _data, address _sender, address _callback, bytes _callbackData) returns(uint256)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Mint(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Mint(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address _owner, address _spender, uint256 _amount, uint256 _deadline, uint8 _v, bytes32 _r, bytes32 _s) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Permit(opts *bind.TransactOpts, _owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _v uint8, _r [32]byte, _s [32]byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "permit", _owner, _spender, _amount, _deadline, _v, _r, _s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address _owner, address _spender, uint256 _amount, uint256 _deadline, uint8 _v, bytes32 _r, bytes32 _s) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Permit(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _v uint8, _r [32]byte, _s [32]byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Permit(&_SyncSwapAquaPool.TransactOpts, _owner, _spender, _amount, _deadline, _v, _r, _s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address _owner, address _spender, uint256 _amount, uint256 _deadline, uint8 _v, bytes32 _r, bytes32 _s) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Permit(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _v uint8, _r [32]byte, _s [32]byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Permit(&_SyncSwapAquaPool.TransactOpts, _owner, _spender, _amount, _deadline, _v, _r, _s)
}

// Permit2 is a paid mutator transaction binding the contract method 0x2c0198cc.
//
// Solidity: function permit2(address _owner, address _spender, uint256 _amount, uint256 _deadline, bytes _signature) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Permit2(opts *bind.TransactOpts, _owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _signature []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "permit2", _owner, _spender, _amount, _deadline, _signature)
}

// Permit2 is a paid mutator transaction binding the contract method 0x2c0198cc.
//
// Solidity: function permit2(address _owner, address _spender, uint256 _amount, uint256 _deadline, bytes _signature) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Permit2(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _signature []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Permit2(&_SyncSwapAquaPool.TransactOpts, _owner, _spender, _amount, _deadline, _signature)
}

// Permit2 is a paid mutator transaction binding the contract method 0x2c0198cc.
//
// Solidity: function permit2(address _owner, address _spender, uint256 _amount, uint256 _deadline, bytes _signature) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Permit2(_owner common.Address, _spender common.Address, _amount *big.Int, _deadline *big.Int, _signature []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Permit2(&_SyncSwapAquaPool.TransactOpts, _owner, _spender, _amount, _deadline, _signature)
}

// RampParams is a paid mutator transaction binding the contract method 0x34b9058c.
//
// Solidity: function rampParams(uint32 _futureA, uint64 _futureGamma, uint32 _futureTime) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) RampParams(opts *bind.TransactOpts, _futureA uint32, _futureGamma uint64, _futureTime uint32) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "rampParams", _futureA, _futureGamma, _futureTime)
}

// RampParams is a paid mutator transaction binding the contract method 0x34b9058c.
//
// Solidity: function rampParams(uint32 _futureA, uint64 _futureGamma, uint32 _futureTime) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) RampParams(_futureA uint32, _futureGamma uint64, _futureTime uint32) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.RampParams(&_SyncSwapAquaPool.TransactOpts, _futureA, _futureGamma, _futureTime)
}

// RampParams is a paid mutator transaction binding the contract method 0x34b9058c.
//
// Solidity: function rampParams(uint32 _futureA, uint64 _futureGamma, uint32 _futureTime) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) RampParams(_futureA uint32, _futureGamma uint64, _futureTime uint32) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.RampParams(&_SyncSwapAquaPool.TransactOpts, _futureA, _futureGamma, _futureTime)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.RenounceOwnership(&_SyncSwapAquaPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.RenounceOwnership(&_SyncSwapAquaPool.TransactOpts)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _status) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) SetPaused(opts *bind.TransactOpts, _status bool) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "setPaused", _status)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _status) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) SetPaused(_status bool) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.SetPaused(&_SyncSwapAquaPool.TransactOpts, _status)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _status) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) SetPaused(_status bool) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.SetPaused(&_SyncSwapAquaPool.TransactOpts, _status)
}

// SetRebalancingParams is a paid mutator transaction binding the contract method 0xca28e6fb.
//
// Solidity: function setRebalancingParams(uint64 _allowedExtraProfit, uint64 _adjustmentStep, uint32 _maTime) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) SetRebalancingParams(opts *bind.TransactOpts, _allowedExtraProfit uint64, _adjustmentStep uint64, _maTime uint32) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "setRebalancingParams", _allowedExtraProfit, _adjustmentStep, _maTime)
}

// SetRebalancingParams is a paid mutator transaction binding the contract method 0xca28e6fb.
//
// Solidity: function setRebalancingParams(uint64 _allowedExtraProfit, uint64 _adjustmentStep, uint32 _maTime) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) SetRebalancingParams(_allowedExtraProfit uint64, _adjustmentStep uint64, _maTime uint32) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.SetRebalancingParams(&_SyncSwapAquaPool.TransactOpts, _allowedExtraProfit, _adjustmentStep, _maTime)
}

// SetRebalancingParams is a paid mutator transaction binding the contract method 0xca28e6fb.
//
// Solidity: function setRebalancingParams(uint64 _allowedExtraProfit, uint64 _adjustmentStep, uint32 _maTime) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) SetRebalancingParams(_allowedExtraProfit uint64, _adjustmentStep uint64, _maTime uint32) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.SetRebalancingParams(&_SyncSwapAquaPool.TransactOpts, _allowedExtraProfit, _adjustmentStep, _maTime)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Skim(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "skim", to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Skim(to common.Address) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Skim(&_SyncSwapAquaPool.TransactOpts, to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Skim(to common.Address) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Skim(&_SyncSwapAquaPool.TransactOpts, to)
}

// StopRampParams is a paid mutator transaction binding the contract method 0x4f4b3af2.
//
// Solidity: function stopRampParams() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) StopRampParams(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "stopRampParams")
}

// StopRampParams is a paid mutator transaction binding the contract method 0x4f4b3af2.
//
// Solidity: function stopRampParams() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) StopRampParams() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.StopRampParams(&_SyncSwapAquaPool.TransactOpts)
}

// StopRampParams is a paid mutator transaction binding the contract method 0x4f4b3af2.
//
// Solidity: function stopRampParams() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) StopRampParams() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.StopRampParams(&_SyncSwapAquaPool.TransactOpts)
}

// Swap is a paid mutator transaction binding the contract method 0x7132bb7f.
//
// Solidity: function swap(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Swap(opts *bind.TransactOpts, _data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "swap", _data, _sender, _callback, _callbackData)
}

// Swap is a paid mutator transaction binding the contract method 0x7132bb7f.
//
// Solidity: function swap(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Swap(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Swap(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Swap is a paid mutator transaction binding the contract method 0x7132bb7f.
//
// Solidity: function swap(bytes _data, address _sender, address _callback, bytes _callbackData) returns((address,uint256) _tokenAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Swap(_data []byte, _sender common.Address, _callback common.Address, _callbackData []byte) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Swap(&_SyncSwapAquaPool.TransactOpts, _data, _sender, _callback, _callbackData)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Sync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "sync")
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Sync() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Sync(&_SyncSwapAquaPool.TransactOpts)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Sync() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Sync(&_SyncSwapAquaPool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Transfer(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "transfer", _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Transfer(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Transfer(&_SyncSwapAquaPool.TransactOpts, _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Transfer(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Transfer(&_SyncSwapAquaPool.TransactOpts, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) TransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "transferFrom", _from, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) TransferFrom(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.TransferFrom(&_SyncSwapAquaPool.TransactOpts, _from, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) TransferFrom(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.TransferFrom(&_SyncSwapAquaPool.TransactOpts, _from, _to, _amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.TransferOwnership(&_SyncSwapAquaPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.TransferOwnership(&_SyncSwapAquaPool.TransactOpts, newOwner)
}

// UpdateCryptoMath is a paid mutator transaction binding the contract method 0x270c3e0f.
//
// Solidity: function updateCryptoMath() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) UpdateCryptoMath(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.Transact(opts, "updateCryptoMath")
}

// UpdateCryptoMath is a paid mutator transaction binding the contract method 0x270c3e0f.
//
// Solidity: function updateCryptoMath() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) UpdateCryptoMath() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.UpdateCryptoMath(&_SyncSwapAquaPool.TransactOpts)
}

// UpdateCryptoMath is a paid mutator transaction binding the contract method 0x270c3e0f.
//
// Solidity: function updateCryptoMath() returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) UpdateCryptoMath() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.UpdateCryptoMath(&_SyncSwapAquaPool.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapAquaPool.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolSession) Receive() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Receive(&_SyncSwapAquaPool.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SyncSwapAquaPool *SyncSwapAquaPoolTransactorSession) Receive() (*types.Transaction, error) {
	return _SyncSwapAquaPool.Contract.Receive(&_SyncSwapAquaPool.TransactOpts)
}

// SyncSwapAquaPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolApprovalIterator struct {
	Event *SyncSwapAquaPoolApproval // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolApproval)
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
		it.Event = new(SyncSwapAquaPoolApproval)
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
func (it *SyncSwapAquaPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolApproval represents a Approval event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*SyncSwapAquaPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolApprovalIterator{contract: _SyncSwapAquaPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolApproval)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseApproval(log types.Log) (*SyncSwapAquaPoolApproval, error) {
	event := new(SyncSwapAquaPoolApproval)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolBurnIterator struct {
	Event *SyncSwapAquaPoolBurn // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolBurn)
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
		it.Event = new(SyncSwapAquaPoolBurn)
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
func (it *SyncSwapAquaPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolBurn represents a Burn event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolBurn struct {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SyncSwapAquaPoolBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolBurnIterator{contract: _SyncSwapAquaPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolBurn)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Burn", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseBurn(log types.Log) (*SyncSwapAquaPoolBurn, error) {
	event := new(SyncSwapAquaPoolBurn)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolFeeIterator is returned from FilterFee and is used to iterate over the raw logs and unpacked data for Fee events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolFeeIterator struct {
	Event *SyncSwapAquaPoolFee // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolFee)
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
		it.Event = new(SyncSwapAquaPoolFee)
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
func (it *SyncSwapAquaPoolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolFee represents a Fee event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolFee struct {
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFee is a free log retrieval operation binding the contract event 0xa6205f24a082c01e6c705e20c1a026c246eedf9800b87b84440f05e8271aaf27.
//
// Solidity: event Fee(uint256 amount0, uint256 amount1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterFee(opts *bind.FilterOpts) (*SyncSwapAquaPoolFeeIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Fee")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolFeeIterator{contract: _SyncSwapAquaPool.contract, event: "Fee", logs: logs, sub: sub}, nil
}

// WatchFee is a free log subscription operation binding the contract event 0xa6205f24a082c01e6c705e20c1a026c246eedf9800b87b84440f05e8271aaf27.
//
// Solidity: event Fee(uint256 amount0, uint256 amount1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchFee(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolFee) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Fee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolFee)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Fee", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseFee(log types.Log) (*SyncSwapAquaPoolFee, error) {
	event := new(SyncSwapAquaPoolFee)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Fee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolFlashLoanIterator struct {
	Event *SyncSwapAquaPoolFlashLoan // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolFlashLoan)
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
		it.Event = new(SyncSwapAquaPoolFlashLoan)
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
func (it *SyncSwapAquaPoolFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolFlashLoan represents a FlashLoan event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolFlashLoan struct {
	Recipient common.Address
	Token     common.Address
	Amount    *big.Int
	FeeAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address indexed recipient, address indexed token, uint256 amount, uint256 feeAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterFlashLoan(opts *bind.FilterOpts, recipient []common.Address, token []common.Address) (*SyncSwapAquaPoolFlashLoanIterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "FlashLoan", recipientRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolFlashLoanIterator{contract: _SyncSwapAquaPool.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address indexed recipient, address indexed token, uint256 amount, uint256 feeAmount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolFlashLoan, recipient []common.Address, token []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "FlashLoan", recipientRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolFlashLoan)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "FlashLoan", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseFlashLoan(log types.Log) (*SyncSwapAquaPoolFlashLoan, error) {
	event := new(SyncSwapAquaPoolFlashLoan)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolMintIterator struct {
	Event *SyncSwapAquaPoolMint // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolMint)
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
		it.Event = new(SyncSwapAquaPoolMint)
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
func (it *SyncSwapAquaPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolMint represents a Mint event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolMint struct {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SyncSwapAquaPoolMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolMintIterator{contract: _SyncSwapAquaPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolMint, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolMint)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Mint", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseMint(log types.Log) (*SyncSwapAquaPoolMint, error) {
	event := new(SyncSwapAquaPoolMint)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolMintProtocolFeeIterator is returned from FilterMintProtocolFee and is used to iterate over the raw logs and unpacked data for MintProtocolFee events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolMintProtocolFeeIterator struct {
	Event *SyncSwapAquaPoolMintProtocolFee // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolMintProtocolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolMintProtocolFee)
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
		it.Event = new(SyncSwapAquaPoolMintProtocolFee)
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
func (it *SyncSwapAquaPoolMintProtocolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolMintProtocolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolMintProtocolFee represents a MintProtocolFee event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolMintProtocolFee struct {
	FeeRecipient common.Address
	ProtocolFee  *big.Int
	Liquidity    *big.Int
	TotalSupply  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterMintProtocolFee is a free log retrieval operation binding the contract event 0x422815a3c1bfb8dd07ed3e682f42d4d640425d52f0b08da06718c8a2932e2802.
//
// Solidity: event MintProtocolFee(address indexed feeRecipient, uint24 protocolFee, uint256 liquidity, uint256 totalSupply)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterMintProtocolFee(opts *bind.FilterOpts, feeRecipient []common.Address) (*SyncSwapAquaPoolMintProtocolFeeIterator, error) {

	var feeRecipientRule []interface{}
	for _, feeRecipientItem := range feeRecipient {
		feeRecipientRule = append(feeRecipientRule, feeRecipientItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "MintProtocolFee", feeRecipientRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolMintProtocolFeeIterator{contract: _SyncSwapAquaPool.contract, event: "MintProtocolFee", logs: logs, sub: sub}, nil
}

// WatchMintProtocolFee is a free log subscription operation binding the contract event 0x422815a3c1bfb8dd07ed3e682f42d4d640425d52f0b08da06718c8a2932e2802.
//
// Solidity: event MintProtocolFee(address indexed feeRecipient, uint24 protocolFee, uint256 liquidity, uint256 totalSupply)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchMintProtocolFee(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolMintProtocolFee, feeRecipient []common.Address) (event.Subscription, error) {

	var feeRecipientRule []interface{}
	for _, feeRecipientItem := range feeRecipient {
		feeRecipientRule = append(feeRecipientRule, feeRecipientItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "MintProtocolFee", feeRecipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolMintProtocolFee)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "MintProtocolFee", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseMintProtocolFee(log types.Log) (*SyncSwapAquaPoolMintProtocolFee, error) {
	event := new(SyncSwapAquaPoolMintProtocolFee)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "MintProtocolFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolOwnershipTransferredIterator struct {
	Event *SyncSwapAquaPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolOwnershipTransferred)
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
		it.Event = new(SyncSwapAquaPoolOwnershipTransferred)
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
func (it *SyncSwapAquaPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolOwnershipTransferred represents a OwnershipTransferred event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SyncSwapAquaPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolOwnershipTransferredIterator{contract: _SyncSwapAquaPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolOwnershipTransferred)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseOwnershipTransferred(log types.Log) (*SyncSwapAquaPoolOwnershipTransferred, error) {
	event := new(SyncSwapAquaPoolOwnershipTransferred)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolPausedIterator struct {
	Event *SyncSwapAquaPoolPaused // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolPaused)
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
		it.Event = new(SyncSwapAquaPoolPaused)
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
func (it *SyncSwapAquaPoolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolPaused represents a Paused event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterPaused(opts *bind.FilterOpts) (*SyncSwapAquaPoolPausedIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolPausedIterator{contract: _SyncSwapAquaPool.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolPaused) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolPaused)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParsePaused(log types.Log) (*SyncSwapAquaPoolPaused, error) {
	event := new(SyncSwapAquaPoolPaused)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolRampParamsIterator is returned from FilterRampParams and is used to iterate over the raw logs and unpacked data for RampParams events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolRampParamsIterator struct {
	Event *SyncSwapAquaPoolRampParams // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolRampParamsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolRampParams)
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
		it.Event = new(SyncSwapAquaPoolRampParams)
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
func (it *SyncSwapAquaPoolRampParamsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolRampParamsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolRampParams represents a RampParams event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolRampParams struct {
	CurrentA     *big.Int
	FutureA      *big.Int
	CurrentGamma *big.Int
	FutureGamma  *big.Int
	CurrentTime  *big.Int
	FutureTime   *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRampParams is a free log retrieval operation binding the contract event 0x19b5f5de294308519ebae54f3ba8c604d86741c8408290a6438893f0ee4e6c2d.
//
// Solidity: event RampParams(uint256 currentA, uint256 futureA, uint256 currentGamma, uint256 futureGamma, uint256 currentTime, uint256 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterRampParams(opts *bind.FilterOpts) (*SyncSwapAquaPoolRampParamsIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "RampParams")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolRampParamsIterator{contract: _SyncSwapAquaPool.contract, event: "RampParams", logs: logs, sub: sub}, nil
}

// WatchRampParams is a free log subscription operation binding the contract event 0x19b5f5de294308519ebae54f3ba8c604d86741c8408290a6438893f0ee4e6c2d.
//
// Solidity: event RampParams(uint256 currentA, uint256 futureA, uint256 currentGamma, uint256 futureGamma, uint256 currentTime, uint256 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchRampParams(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolRampParams) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "RampParams")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolRampParams)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "RampParams", log); err != nil {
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

// ParseRampParams is a log parse operation binding the contract event 0x19b5f5de294308519ebae54f3ba8c604d86741c8408290a6438893f0ee4e6c2d.
//
// Solidity: event RampParams(uint256 currentA, uint256 futureA, uint256 currentGamma, uint256 futureGamma, uint256 currentTime, uint256 futureTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseRampParams(log types.Log) (*SyncSwapAquaPoolRampParams, error) {
	event := new(SyncSwapAquaPoolRampParams)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "RampParams", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolSetRebalancingParamsIterator is returned from FilterSetRebalancingParams and is used to iterate over the raw logs and unpacked data for SetRebalancingParams events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSetRebalancingParamsIterator struct {
	Event *SyncSwapAquaPoolSetRebalancingParams // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolSetRebalancingParamsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolSetRebalancingParams)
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
		it.Event = new(SyncSwapAquaPoolSetRebalancingParams)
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
func (it *SyncSwapAquaPoolSetRebalancingParamsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolSetRebalancingParamsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolSetRebalancingParams represents a SetRebalancingParams event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSetRebalancingParams struct {
	AllowedExtraProfit *big.Int
	AdjustmentStep     *big.Int
	MaTime             *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterSetRebalancingParams is a free log retrieval operation binding the contract event 0xf4e6eada66628f5dbd7f728b7ec8b89bb344378881b3707d9ceb78d53cd5fa67.
//
// Solidity: event SetRebalancingParams(uint256 allowedExtraProfit, uint256 adjustmentStep, uint256 maTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterSetRebalancingParams(opts *bind.FilterOpts) (*SyncSwapAquaPoolSetRebalancingParamsIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "SetRebalancingParams")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolSetRebalancingParamsIterator{contract: _SyncSwapAquaPool.contract, event: "SetRebalancingParams", logs: logs, sub: sub}, nil
}

// WatchSetRebalancingParams is a free log subscription operation binding the contract event 0xf4e6eada66628f5dbd7f728b7ec8b89bb344378881b3707d9ceb78d53cd5fa67.
//
// Solidity: event SetRebalancingParams(uint256 allowedExtraProfit, uint256 adjustmentStep, uint256 maTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchSetRebalancingParams(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolSetRebalancingParams) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "SetRebalancingParams")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolSetRebalancingParams)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "SetRebalancingParams", log); err != nil {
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

// ParseSetRebalancingParams is a log parse operation binding the contract event 0xf4e6eada66628f5dbd7f728b7ec8b89bb344378881b3707d9ceb78d53cd5fa67.
//
// Solidity: event SetRebalancingParams(uint256 allowedExtraProfit, uint256 adjustmentStep, uint256 maTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseSetRebalancingParams(log types.Log) (*SyncSwapAquaPoolSetRebalancingParams, error) {
	event := new(SyncSwapAquaPoolSetRebalancingParams)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "SetRebalancingParams", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolStopRampParamsIterator is returned from FilterStopRampParams and is used to iterate over the raw logs and unpacked data for StopRampParams events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolStopRampParamsIterator struct {
	Event *SyncSwapAquaPoolStopRampParams // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolStopRampParamsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolStopRampParams)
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
		it.Event = new(SyncSwapAquaPoolStopRampParams)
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
func (it *SyncSwapAquaPoolStopRampParamsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolStopRampParamsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolStopRampParams represents a StopRampParams event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolStopRampParams struct {
	CurrentA     *big.Int
	CurrentGamma *big.Int
	StopTime     *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStopRampParams is a free log retrieval operation binding the contract event 0xb2003e6b59141cffaa89ecfdfe8267ce99ced068032c93bccd63503e68943ebc.
//
// Solidity: event StopRampParams(uint256 currentA, uint256 currentGamma, uint256 stopTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterStopRampParams(opts *bind.FilterOpts) (*SyncSwapAquaPoolStopRampParamsIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "StopRampParams")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolStopRampParamsIterator{contract: _SyncSwapAquaPool.contract, event: "StopRampParams", logs: logs, sub: sub}, nil
}

// WatchStopRampParams is a free log subscription operation binding the contract event 0xb2003e6b59141cffaa89ecfdfe8267ce99ced068032c93bccd63503e68943ebc.
//
// Solidity: event StopRampParams(uint256 currentA, uint256 currentGamma, uint256 stopTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchStopRampParams(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolStopRampParams) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "StopRampParams")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolStopRampParams)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "StopRampParams", log); err != nil {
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

// ParseStopRampParams is a log parse operation binding the contract event 0xb2003e6b59141cffaa89ecfdfe8267ce99ced068032c93bccd63503e68943ebc.
//
// Solidity: event StopRampParams(uint256 currentA, uint256 currentGamma, uint256 stopTime)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseStopRampParams(log types.Log) (*SyncSwapAquaPoolStopRampParams, error) {
	event := new(SyncSwapAquaPoolStopRampParams)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "StopRampParams", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSwapIterator struct {
	Event *SyncSwapAquaPoolSwap // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolSwap)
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
		it.Event = new(SyncSwapAquaPoolSwap)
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
func (it *SyncSwapAquaPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolSwap represents a Swap event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSwap struct {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SyncSwapAquaPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolSwapIterator{contract: _SyncSwapAquaPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolSwap)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Swap", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseSwap(log types.Log) (*SyncSwapAquaPoolSwap, error) {
	event := new(SyncSwapAquaPoolSwap)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolSwappedIterator is returned from FilterSwapped and is used to iterate over the raw logs and unpacked data for Swapped events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSwappedIterator struct {
	Event *SyncSwapAquaPoolSwapped // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolSwapped)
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
		it.Event = new(SyncSwapAquaPoolSwapped)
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
func (it *SyncSwapAquaPoolSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolSwapped represents a Swapped event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSwapped struct {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterSwapped(opts *bind.FilterOpts, sender []common.Address, user []common.Address, tokenOut []common.Address) (*SyncSwapAquaPoolSwappedIterator, error) {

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

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Swapped", senderRule, userRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolSwappedIterator{contract: _SyncSwapAquaPool.contract, event: "Swapped", logs: logs, sub: sub}, nil
}

// WatchSwapped is a free log subscription operation binding the contract event 0xaa077b6dc26efdfd606d4340c04a5a222ff968ec199f0b184f4c0f7a5c8e8d71.
//
// Solidity: event Swapped(address indexed sender, address indexed user, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint24 swapFee, address to)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchSwapped(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolSwapped, sender []common.Address, user []common.Address, tokenOut []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Swapped", senderRule, userRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolSwapped)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Swapped", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseSwapped(log types.Log) (*SyncSwapAquaPoolSwapped, error) {
	event := new(SyncSwapAquaPoolSwapped)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Swapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSyncIterator struct {
	Event *SyncSwapAquaPoolSync // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolSync)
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
		it.Event = new(SyncSwapAquaPoolSync)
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
func (it *SyncSwapAquaPoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolSync represents a Sync event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolSync struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterSync(opts *bind.FilterOpts) (*SyncSwapAquaPoolSyncIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolSyncIterator{contract: _SyncSwapAquaPool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolSync) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolSync)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Sync", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseSync(log types.Log) (*SyncSwapAquaPoolSync, error) {
	event := new(SyncSwapAquaPoolSync)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolTransferIterator struct {
	Event *SyncSwapAquaPoolTransfer // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolTransfer)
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
		it.Event = new(SyncSwapAquaPoolTransfer)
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
func (it *SyncSwapAquaPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolTransfer represents a Transfer event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*SyncSwapAquaPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolTransferIterator{contract: _SyncSwapAquaPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolTransfer)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseTransfer(log types.Log) (*SyncSwapAquaPoolTransfer, error) {
	event := new(SyncSwapAquaPoolTransfer)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUnpausedIterator struct {
	Event *SyncSwapAquaPoolUnpaused // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolUnpaused)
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
		it.Event = new(SyncSwapAquaPoolUnpaused)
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
func (it *SyncSwapAquaPoolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolUnpaused represents a Unpaused event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*SyncSwapAquaPoolUnpausedIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolUnpausedIterator{contract: _SyncSwapAquaPool.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolUnpaused) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolUnpaused)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseUnpaused(log types.Log) (*SyncSwapAquaPoolUnpaused, error) {
	event := new(SyncSwapAquaPoolUnpaused)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolUpdateInvariantIterator is returned from FilterUpdateInvariant and is used to iterate over the raw logs and unpacked data for UpdateInvariant events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUpdateInvariantIterator struct {
	Event *SyncSwapAquaPoolUpdateInvariant // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolUpdateInvariantIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolUpdateInvariant)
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
		it.Event = new(SyncSwapAquaPoolUpdateInvariant)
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
func (it *SyncSwapAquaPoolUpdateInvariantIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolUpdateInvariantIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolUpdateInvariant represents a UpdateInvariant event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUpdateInvariant struct {
	NewInvariant *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUpdateInvariant is a free log retrieval operation binding the contract event 0x9e4e1b03f35e9c0cd24e1dfac3528faaaf88b254e1530b0090ce33f9d7597033.
//
// Solidity: event UpdateInvariant(uint256 newInvariant)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterUpdateInvariant(opts *bind.FilterOpts) (*SyncSwapAquaPoolUpdateInvariantIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "UpdateInvariant")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolUpdateInvariantIterator{contract: _SyncSwapAquaPool.contract, event: "UpdateInvariant", logs: logs, sub: sub}, nil
}

// WatchUpdateInvariant is a free log subscription operation binding the contract event 0x9e4e1b03f35e9c0cd24e1dfac3528faaaf88b254e1530b0090ce33f9d7597033.
//
// Solidity: event UpdateInvariant(uint256 newInvariant)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchUpdateInvariant(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolUpdateInvariant) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "UpdateInvariant")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolUpdateInvariant)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "UpdateInvariant", log); err != nil {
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

// ParseUpdateInvariant is a log parse operation binding the contract event 0x9e4e1b03f35e9c0cd24e1dfac3528faaaf88b254e1530b0090ce33f9d7597033.
//
// Solidity: event UpdateInvariant(uint256 newInvariant)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseUpdateInvariant(log types.Log) (*SyncSwapAquaPoolUpdateInvariant, error) {
	event := new(SyncSwapAquaPoolUpdateInvariant)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "UpdateInvariant", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolUpdatePoolProfitIterator is returned from FilterUpdatePoolProfit and is used to iterate over the raw logs and unpacked data for UpdatePoolProfit events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUpdatePoolProfitIterator struct {
	Event *SyncSwapAquaPoolUpdatePoolProfit // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolUpdatePoolProfitIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolUpdatePoolProfit)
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
		it.Event = new(SyncSwapAquaPoolUpdatePoolProfit)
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
func (it *SyncSwapAquaPoolUpdatePoolProfitIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolUpdatePoolProfitIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolUpdatePoolProfit represents a UpdatePoolProfit event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUpdatePoolProfit struct {
	XcpProfit    *big.Int
	VirtualPrice *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUpdatePoolProfit is a free log retrieval operation binding the contract event 0x4d2cbcbcdaca7676a354e7297481cf51e67a13c8c07ad1c42928605c8ea522d0.
//
// Solidity: event UpdatePoolProfit(uint256 xcpProfit, uint256 virtualPrice)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterUpdatePoolProfit(opts *bind.FilterOpts) (*SyncSwapAquaPoolUpdatePoolProfitIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "UpdatePoolProfit")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolUpdatePoolProfitIterator{contract: _SyncSwapAquaPool.contract, event: "UpdatePoolProfit", logs: logs, sub: sub}, nil
}

// WatchUpdatePoolProfit is a free log subscription operation binding the contract event 0x4d2cbcbcdaca7676a354e7297481cf51e67a13c8c07ad1c42928605c8ea522d0.
//
// Solidity: event UpdatePoolProfit(uint256 xcpProfit, uint256 virtualPrice)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchUpdatePoolProfit(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolUpdatePoolProfit) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "UpdatePoolProfit")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolUpdatePoolProfit)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "UpdatePoolProfit", log); err != nil {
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

// ParseUpdatePoolProfit is a log parse operation binding the contract event 0x4d2cbcbcdaca7676a354e7297481cf51e67a13c8c07ad1c42928605c8ea522d0.
//
// Solidity: event UpdatePoolProfit(uint256 xcpProfit, uint256 virtualPrice)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseUpdatePoolProfit(log types.Log) (*SyncSwapAquaPoolUpdatePoolProfit, error) {
	event := new(SyncSwapAquaPoolUpdatePoolProfit)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "UpdatePoolProfit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SyncSwapAquaPoolUpdatePriceScaleIterator is returned from FilterUpdatePriceScale and is used to iterate over the raw logs and unpacked data for UpdatePriceScale events raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUpdatePriceScaleIterator struct {
	Event *SyncSwapAquaPoolUpdatePriceScale // Event containing the contract specifics and raw log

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
func (it *SyncSwapAquaPoolUpdatePriceScaleIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapAquaPoolUpdatePriceScale)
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
		it.Event = new(SyncSwapAquaPoolUpdatePriceScale)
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
func (it *SyncSwapAquaPoolUpdatePriceScaleIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapAquaPoolUpdatePriceScaleIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapAquaPoolUpdatePriceScale represents a UpdatePriceScale event raised by the SyncSwapAquaPool contract.
type SyncSwapAquaPoolUpdatePriceScale struct {
	NewPriceScale *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterUpdatePriceScale is a free log retrieval operation binding the contract event 0xcb12ab4101e9e15b90a22516ca404e94b85586dbdcf7d0792ab8da11206e61b6.
//
// Solidity: event UpdatePriceScale(uint256 newPriceScale)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) FilterUpdatePriceScale(opts *bind.FilterOpts) (*SyncSwapAquaPoolUpdatePriceScaleIterator, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.FilterLogs(opts, "UpdatePriceScale")
	if err != nil {
		return nil, err
	}
	return &SyncSwapAquaPoolUpdatePriceScaleIterator{contract: _SyncSwapAquaPool.contract, event: "UpdatePriceScale", logs: logs, sub: sub}, nil
}

// WatchUpdatePriceScale is a free log subscription operation binding the contract event 0xcb12ab4101e9e15b90a22516ca404e94b85586dbdcf7d0792ab8da11206e61b6.
//
// Solidity: event UpdatePriceScale(uint256 newPriceScale)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) WatchUpdatePriceScale(opts *bind.WatchOpts, sink chan<- *SyncSwapAquaPoolUpdatePriceScale) (event.Subscription, error) {

	logs, sub, err := _SyncSwapAquaPool.contract.WatchLogs(opts, "UpdatePriceScale")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapAquaPoolUpdatePriceScale)
				if err := _SyncSwapAquaPool.contract.UnpackLog(event, "UpdatePriceScale", log); err != nil {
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

// ParseUpdatePriceScale is a log parse operation binding the contract event 0xcb12ab4101e9e15b90a22516ca404e94b85586dbdcf7d0792ab8da11206e61b6.
//
// Solidity: event UpdatePriceScale(uint256 newPriceScale)
func (_SyncSwapAquaPool *SyncSwapAquaPoolFilterer) ParseUpdatePriceScale(log types.Log) (*SyncSwapAquaPoolUpdatePriceScale, error) {
	event := new(SyncSwapAquaPoolUpdatePriceScale)
	if err := _SyncSwapAquaPool.contract.UnpackLog(event, "UpdatePriceScale", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
