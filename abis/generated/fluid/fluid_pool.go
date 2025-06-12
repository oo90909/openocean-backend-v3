// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package fluid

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

// StructsCollateralReserves is an auto generated low-level Go binding around an user-defined struct.
type StructsCollateralReserves struct {
	Token0RealReserves      *big.Int
	Token1RealReserves      *big.Int
	Token0ImaginaryReserves *big.Int
	Token1ImaginaryReserves *big.Int
}

// StructsConstantViews is an auto generated low-level Go binding around an user-defined struct.
type StructsConstantViews struct {
	DexId                   *big.Int
	Liquidity               common.Address
	Factory                 common.Address
	Implementations         StructsImplementations
	DeployerContract        common.Address
	Token0                  common.Address
	Token1                  common.Address
	SupplyToken0Slot        [32]byte
	BorrowToken0Slot        [32]byte
	SupplyToken1Slot        [32]byte
	BorrowToken1Slot        [32]byte
	ExchangePriceToken0Slot [32]byte
	ExchangePriceToken1Slot [32]byte
	OracleMapping           *big.Int
}

// StructsConstantViews2 is an auto generated low-level Go binding around an user-defined struct.
type StructsConstantViews2 struct {
	Token0NumeratorPrecision   *big.Int
	Token0DenominatorPrecision *big.Int
	Token1NumeratorPrecision   *big.Int
	Token1DenominatorPrecision *big.Int
}

// StructsDebtReserves is an auto generated low-level Go binding around an user-defined struct.
type StructsDebtReserves struct {
	Token0Debt              *big.Int
	Token1Debt              *big.Int
	Token0RealReserves      *big.Int
	Token1RealReserves      *big.Int
	Token0ImaginaryReserves *big.Int
	Token1ImaginaryReserves *big.Int
}

// StructsImplementations is an auto generated low-level Go binding around an user-defined struct.
type StructsImplementations struct {
	Shift                       common.Address
	Admin                       common.Address
	ColOperations               common.Address
	DebtOperations              common.Address
	PerfectOperationsAndSwapOut common.Address
}

// StructsOracle is an auto generated low-level Go binding around an user-defined struct.
type StructsOracle struct {
	Twap1by0         *big.Int
	LowestPrice1by0  *big.Int
	HighestPrice1by0 *big.Int
	Twap0by1         *big.Int
	LowestPrice0by1  *big.Int
	HighestPrice0by1 *big.Int
}

// FluidPoolMetaData contains all meta data concerning the FluidPool contract.
var FluidPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"dexId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"liquidity\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"shift\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"colOperations\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"debtOperations\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"perfectOperationsAndSwapOut\",\"type\":\"address\"}],\"internalType\":\"structStructs.Implementations\",\"name\":\"implementations\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"deployerContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"supplyToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"borrowToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"supplyToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"borrowToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"exchangePriceToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"exchangePriceToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"oracleMapping\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.ConstantViews\",\"name\":\"constantViews_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"errorId_\",\"type\":\"uint256\"}],\"name\":\"FluidDexError\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"errorId\",\"type\":\"uint256\"}],\"name\":\"FluidDexFactoryError\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"}],\"name\":\"FluidDexLiquidityOutput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"FluidDexPerfectLiquidityOutput\",\"type\":\"error\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"lastStoredPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"upperRange\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lowerRange\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"geometricMean\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"supplyToken0ExchangePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"borrowToken0ExchangePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"supplyToken1ExchangePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"borrowToken1ExchangePrice\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.PricesAndExchangePrice\",\"name\":\"pex_\",\"type\":\"tuple\"}],\"name\":\"FluidDexPricesAndExchangeRates\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmt\",\"type\":\"uint256\"}],\"name\":\"FluidDexSingleTokenOutput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"FluidDexSwapResult\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"errorId_\",\"type\":\"uint256\"}],\"name\":\"FluidLiquidityCalcsError\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"errorId_\",\"type\":\"uint256\"}],\"name\":\"FluidSafeTransferError\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"routing\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amtOut\",\"type\":\"uint256\"}],\"name\":\"LogArbitrage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"LogBorrowDebtLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"LogBorrowPerfectDebtLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"LogDepositColLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"LogDepositPerfectColLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"LogPaybackDebtInOneToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"LogPaybackDebtLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"LogPaybackPerfectDebtLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"LogWithdrawColInOneToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"LogWithdrawColLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token0Amt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"token1Amt\",\"type\":\"uint256\"}],\"name\":\"LogWithdrawPerfectColLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"swap0to1\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"DEX_ID\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxSharesAmt_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"borrow\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToken0Borrow_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToken1Borrow_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"borrowPerfect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"constantsView\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"dexId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"liquidity\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"shift\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"colOperations\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"debtOperations\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"perfectOperationsAndSwapOut\",\"type\":\"address\"}],\"internalType\":\"structStructs.Implementations\",\"name\":\"implementations\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"deployerContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"supplyToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"borrowToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"supplyToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"borrowToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"exchangePriceToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"exchangePriceToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"oracleMapping\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.ConstantViews\",\"name\":\"constantsView_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"constantsView2\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0NumeratorPrecision\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0DenominatorPrecision\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1NumeratorPrecision\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1DenominatorPrecision\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.ConstantViews2\",\"name\":\"constantsView2_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minSharesAmt_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"estimate_\",\"type\":\"bool\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxToken0Deposit_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxToken1Deposit_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"estimate_\",\"type\":\"bool\"}],\"name\":\"depositPerfect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"geometricMean_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"upperRange_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lowerRange_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0SupplyExchangePrice_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1SupplyExchangePrice_\",\"type\":\"uint256\"}],\"name\":\"getCollateralReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.CollateralReserves\",\"name\":\"c_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"geometricMean_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"upperRange_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lowerRange_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0BorrowExchangePrice_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1BorrowExchangePrice_\",\"type\":\"uint256\"}],\"name\":\"getDebtReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.DebtReserves\",\"name\":\"d_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPricesAndExchangePrices\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data_\",\"type\":\"bytes\"}],\"name\":\"liquidityCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"secondsAgos_\",\"type\":\"uint256[]\"}],\"name\":\"oraclePrice\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"twap1by0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lowestPrice1by0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"highestPrice1by0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"twap0by1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lowestPrice0by1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"highestPrice0by1\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.Oracle[]\",\"name\":\"twaps_\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"currentPrice_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minSharesAmt_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"estimate_\",\"type\":\"bool\"}],\"name\":\"payback\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxToken0Payback_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxToken1Payback_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"estimate_\",\"type\":\"bool\"}],\"name\":\"paybackPerfect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxToken0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxToken1_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"estimate_\",\"type\":\"bool\"}],\"name\":\"paybackPerfectInOneToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"paybackAmt_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot_\",\"type\":\"bytes32\"}],\"name\":\"readFromStorage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"swap0to1_\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountIn_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"swapIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"swap0to1_\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountIn_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"swapInWithCallback\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"swap0to1_\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountOut_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMax_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"swapOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"swap0to1_\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountOut_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMax_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"swapOutWithCallback\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxSharesAmt_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToken0Withdraw_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToken1Withdraw_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"withdrawPerfect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"token0Amt_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Amt_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToken0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToken1_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"}],\"name\":\"withdrawPerfectInOneToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"withdrawAmt_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// FluidPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use FluidPoolMetaData.ABI instead.
var FluidPoolABI = FluidPoolMetaData.ABI

// FluidPool is an auto generated Go binding around an Ethereum contract.
type FluidPool struct {
	FluidPoolCaller     // Read-only binding to the contract
	FluidPoolTransactor // Write-only binding to the contract
	FluidPoolFilterer   // Log filterer for contract events
}

// FluidPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type FluidPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FluidPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FluidPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FluidPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FluidPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FluidPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FluidPoolSession struct {
	Contract     *FluidPool        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FluidPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FluidPoolCallerSession struct {
	Contract *FluidPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// FluidPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FluidPoolTransactorSession struct {
	Contract     *FluidPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// FluidPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type FluidPoolRaw struct {
	Contract *FluidPool // Generic contract binding to access the raw methods on
}

// FluidPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FluidPoolCallerRaw struct {
	Contract *FluidPoolCaller // Generic read-only contract binding to access the raw methods on
}

// FluidPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FluidPoolTransactorRaw struct {
	Contract *FluidPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFluidPool creates a new instance of FluidPool, bound to a specific deployed contract.
func NewFluidPool(address common.Address, backend bind.ContractBackend) (*FluidPool, error) {
	contract, err := bindFluidPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FluidPool{FluidPoolCaller: FluidPoolCaller{contract: contract}, FluidPoolTransactor: FluidPoolTransactor{contract: contract}, FluidPoolFilterer: FluidPoolFilterer{contract: contract}}, nil
}

// NewFluidPoolCaller creates a new read-only instance of FluidPool, bound to a specific deployed contract.
func NewFluidPoolCaller(address common.Address, caller bind.ContractCaller) (*FluidPoolCaller, error) {
	contract, err := bindFluidPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FluidPoolCaller{contract: contract}, nil
}

// NewFluidPoolTransactor creates a new write-only instance of FluidPool, bound to a specific deployed contract.
func NewFluidPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*FluidPoolTransactor, error) {
	contract, err := bindFluidPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FluidPoolTransactor{contract: contract}, nil
}

// NewFluidPoolFilterer creates a new log filterer instance of FluidPool, bound to a specific deployed contract.
func NewFluidPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*FluidPoolFilterer, error) {
	contract, err := bindFluidPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FluidPoolFilterer{contract: contract}, nil
}

// bindFluidPool binds a generic wrapper to an already deployed contract.
func bindFluidPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FluidPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FluidPool *FluidPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FluidPool.Contract.FluidPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FluidPool *FluidPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidPool.Contract.FluidPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FluidPool *FluidPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FluidPool.Contract.FluidPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FluidPool *FluidPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FluidPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FluidPool *FluidPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FluidPool *FluidPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FluidPool.Contract.contract.Transact(opts, method, params...)
}

// DEXID is a free data retrieval call binding the contract method 0xf4b9a3fb.
//
// Solidity: function DEX_ID() view returns(uint256)
func (_FluidPool *FluidPoolCaller) DEXID(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "DEX_ID")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEXID is a free data retrieval call binding the contract method 0xf4b9a3fb.
//
// Solidity: function DEX_ID() view returns(uint256)
func (_FluidPool *FluidPoolSession) DEXID() (*big.Int, error) {
	return _FluidPool.Contract.DEXID(&_FluidPool.CallOpts)
}

// DEXID is a free data retrieval call binding the contract method 0xf4b9a3fb.
//
// Solidity: function DEX_ID() view returns(uint256)
func (_FluidPool *FluidPoolCallerSession) DEXID() (*big.Int, error) {
	return _FluidPool.Contract.DEXID(&_FluidPool.CallOpts)
}

// ConstantsView is a free data retrieval call binding the contract method 0xb7791bf2.
//
// Solidity: function constantsView() view returns((uint256,address,address,(address,address,address,address,address),address,address,address,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256) constantsView_)
func (_FluidPool *FluidPoolCaller) ConstantsView(opts *bind.CallOpts) (StructsConstantViews, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "constantsView")

	if err != nil {
		return *new(StructsConstantViews), err
	}

	out0 := *abi.ConvertType(out[0], new(StructsConstantViews)).(*StructsConstantViews)

	return out0, err

}

// ConstantsView is a free data retrieval call binding the contract method 0xb7791bf2.
//
// Solidity: function constantsView() view returns((uint256,address,address,(address,address,address,address,address),address,address,address,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256) constantsView_)
func (_FluidPool *FluidPoolSession) ConstantsView() (StructsConstantViews, error) {
	return _FluidPool.Contract.ConstantsView(&_FluidPool.CallOpts)
}

// ConstantsView is a free data retrieval call binding the contract method 0xb7791bf2.
//
// Solidity: function constantsView() view returns((uint256,address,address,(address,address,address,address,address),address,address,address,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256) constantsView_)
func (_FluidPool *FluidPoolCallerSession) ConstantsView() (StructsConstantViews, error) {
	return _FluidPool.Contract.ConstantsView(&_FluidPool.CallOpts)
}

// ConstantsView2 is a free data retrieval call binding the contract method 0x1595cbd3.
//
// Solidity: function constantsView2() view returns((uint256,uint256,uint256,uint256) constantsView2_)
func (_FluidPool *FluidPoolCaller) ConstantsView2(opts *bind.CallOpts) (StructsConstantViews2, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "constantsView2")

	if err != nil {
		return *new(StructsConstantViews2), err
	}

	out0 := *abi.ConvertType(out[0], new(StructsConstantViews2)).(*StructsConstantViews2)

	return out0, err

}

// ConstantsView2 is a free data retrieval call binding the contract method 0x1595cbd3.
//
// Solidity: function constantsView2() view returns((uint256,uint256,uint256,uint256) constantsView2_)
func (_FluidPool *FluidPoolSession) ConstantsView2() (StructsConstantViews2, error) {
	return _FluidPool.Contract.ConstantsView2(&_FluidPool.CallOpts)
}

// ConstantsView2 is a free data retrieval call binding the contract method 0x1595cbd3.
//
// Solidity: function constantsView2() view returns((uint256,uint256,uint256,uint256) constantsView2_)
func (_FluidPool *FluidPoolCallerSession) ConstantsView2() (StructsConstantViews2, error) {
	return _FluidPool.Contract.ConstantsView2(&_FluidPool.CallOpts)
}

// GetCollateralReserves is a free data retrieval call binding the contract method 0x6560abaa.
//
// Solidity: function getCollateralReserves(uint256 geometricMean_, uint256 upperRange_, uint256 lowerRange_, uint256 token0SupplyExchangePrice_, uint256 token1SupplyExchangePrice_) view returns((uint256,uint256,uint256,uint256) c_)
func (_FluidPool *FluidPoolCaller) GetCollateralReserves(opts *bind.CallOpts, geometricMean_ *big.Int, upperRange_ *big.Int, lowerRange_ *big.Int, token0SupplyExchangePrice_ *big.Int, token1SupplyExchangePrice_ *big.Int) (StructsCollateralReserves, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "getCollateralReserves", geometricMean_, upperRange_, lowerRange_, token0SupplyExchangePrice_, token1SupplyExchangePrice_)

	if err != nil {
		return *new(StructsCollateralReserves), err
	}

	out0 := *abi.ConvertType(out[0], new(StructsCollateralReserves)).(*StructsCollateralReserves)

	return out0, err

}

// GetCollateralReserves is a free data retrieval call binding the contract method 0x6560abaa.
//
// Solidity: function getCollateralReserves(uint256 geometricMean_, uint256 upperRange_, uint256 lowerRange_, uint256 token0SupplyExchangePrice_, uint256 token1SupplyExchangePrice_) view returns((uint256,uint256,uint256,uint256) c_)
func (_FluidPool *FluidPoolSession) GetCollateralReserves(geometricMean_ *big.Int, upperRange_ *big.Int, lowerRange_ *big.Int, token0SupplyExchangePrice_ *big.Int, token1SupplyExchangePrice_ *big.Int) (StructsCollateralReserves, error) {
	return _FluidPool.Contract.GetCollateralReserves(&_FluidPool.CallOpts, geometricMean_, upperRange_, lowerRange_, token0SupplyExchangePrice_, token1SupplyExchangePrice_)
}

// GetCollateralReserves is a free data retrieval call binding the contract method 0x6560abaa.
//
// Solidity: function getCollateralReserves(uint256 geometricMean_, uint256 upperRange_, uint256 lowerRange_, uint256 token0SupplyExchangePrice_, uint256 token1SupplyExchangePrice_) view returns((uint256,uint256,uint256,uint256) c_)
func (_FluidPool *FluidPoolCallerSession) GetCollateralReserves(geometricMean_ *big.Int, upperRange_ *big.Int, lowerRange_ *big.Int, token0SupplyExchangePrice_ *big.Int, token1SupplyExchangePrice_ *big.Int) (StructsCollateralReserves, error) {
	return _FluidPool.Contract.GetCollateralReserves(&_FluidPool.CallOpts, geometricMean_, upperRange_, lowerRange_, token0SupplyExchangePrice_, token1SupplyExchangePrice_)
}

// GetDebtReserves is a free data retrieval call binding the contract method 0x05d455a9.
//
// Solidity: function getDebtReserves(uint256 geometricMean_, uint256 upperRange_, uint256 lowerRange_, uint256 token0BorrowExchangePrice_, uint256 token1BorrowExchangePrice_) view returns((uint256,uint256,uint256,uint256,uint256,uint256) d_)
func (_FluidPool *FluidPoolCaller) GetDebtReserves(opts *bind.CallOpts, geometricMean_ *big.Int, upperRange_ *big.Int, lowerRange_ *big.Int, token0BorrowExchangePrice_ *big.Int, token1BorrowExchangePrice_ *big.Int) (StructsDebtReserves, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "getDebtReserves", geometricMean_, upperRange_, lowerRange_, token0BorrowExchangePrice_, token1BorrowExchangePrice_)

	if err != nil {
		return *new(StructsDebtReserves), err
	}

	out0 := *abi.ConvertType(out[0], new(StructsDebtReserves)).(*StructsDebtReserves)

	return out0, err

}

// GetDebtReserves is a free data retrieval call binding the contract method 0x05d455a9.
//
// Solidity: function getDebtReserves(uint256 geometricMean_, uint256 upperRange_, uint256 lowerRange_, uint256 token0BorrowExchangePrice_, uint256 token1BorrowExchangePrice_) view returns((uint256,uint256,uint256,uint256,uint256,uint256) d_)
func (_FluidPool *FluidPoolSession) GetDebtReserves(geometricMean_ *big.Int, upperRange_ *big.Int, lowerRange_ *big.Int, token0BorrowExchangePrice_ *big.Int, token1BorrowExchangePrice_ *big.Int) (StructsDebtReserves, error) {
	return _FluidPool.Contract.GetDebtReserves(&_FluidPool.CallOpts, geometricMean_, upperRange_, lowerRange_, token0BorrowExchangePrice_, token1BorrowExchangePrice_)
}

// GetDebtReserves is a free data retrieval call binding the contract method 0x05d455a9.
//
// Solidity: function getDebtReserves(uint256 geometricMean_, uint256 upperRange_, uint256 lowerRange_, uint256 token0BorrowExchangePrice_, uint256 token1BorrowExchangePrice_) view returns((uint256,uint256,uint256,uint256,uint256,uint256) d_)
func (_FluidPool *FluidPoolCallerSession) GetDebtReserves(geometricMean_ *big.Int, upperRange_ *big.Int, lowerRange_ *big.Int, token0BorrowExchangePrice_ *big.Int, token1BorrowExchangePrice_ *big.Int) (StructsDebtReserves, error) {
	return _FluidPool.Contract.GetDebtReserves(&_FluidPool.CallOpts, geometricMean_, upperRange_, lowerRange_, token0BorrowExchangePrice_, token1BorrowExchangePrice_)
}

// OraclePrice is a free data retrieval call binding the contract method 0xd811b2ce.
//
// Solidity: function oraclePrice(uint256[] secondsAgos_) view returns((uint256,uint256,uint256,uint256,uint256,uint256)[] twaps_, uint256 currentPrice_)
func (_FluidPool *FluidPoolCaller) OraclePrice(opts *bind.CallOpts, secondsAgos_ []*big.Int) (struct {
	Twaps        []StructsOracle
	CurrentPrice *big.Int
}, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "oraclePrice", secondsAgos_)

	outstruct := new(struct {
		Twaps        []StructsOracle
		CurrentPrice *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Twaps = *abi.ConvertType(out[0], new([]StructsOracle)).(*[]StructsOracle)
	outstruct.CurrentPrice = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// OraclePrice is a free data retrieval call binding the contract method 0xd811b2ce.
//
// Solidity: function oraclePrice(uint256[] secondsAgos_) view returns((uint256,uint256,uint256,uint256,uint256,uint256)[] twaps_, uint256 currentPrice_)
func (_FluidPool *FluidPoolSession) OraclePrice(secondsAgos_ []*big.Int) (struct {
	Twaps        []StructsOracle
	CurrentPrice *big.Int
}, error) {
	return _FluidPool.Contract.OraclePrice(&_FluidPool.CallOpts, secondsAgos_)
}

// OraclePrice is a free data retrieval call binding the contract method 0xd811b2ce.
//
// Solidity: function oraclePrice(uint256[] secondsAgos_) view returns((uint256,uint256,uint256,uint256,uint256,uint256)[] twaps_, uint256 currentPrice_)
func (_FluidPool *FluidPoolCallerSession) OraclePrice(secondsAgos_ []*big.Int) (struct {
	Twaps        []StructsOracle
	CurrentPrice *big.Int
}, error) {
	return _FluidPool.Contract.OraclePrice(&_FluidPool.CallOpts, secondsAgos_)
}

// ReadFromStorage is a free data retrieval call binding the contract method 0xb5c736e4.
//
// Solidity: function readFromStorage(bytes32 slot_) view returns(uint256 result_)
func (_FluidPool *FluidPoolCaller) ReadFromStorage(opts *bind.CallOpts, slot_ [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _FluidPool.contract.Call(opts, &out, "readFromStorage", slot_)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReadFromStorage is a free data retrieval call binding the contract method 0xb5c736e4.
//
// Solidity: function readFromStorage(bytes32 slot_) view returns(uint256 result_)
func (_FluidPool *FluidPoolSession) ReadFromStorage(slot_ [32]byte) (*big.Int, error) {
	return _FluidPool.Contract.ReadFromStorage(&_FluidPool.CallOpts, slot_)
}

// ReadFromStorage is a free data retrieval call binding the contract method 0xb5c736e4.
//
// Solidity: function readFromStorage(bytes32 slot_) view returns(uint256 result_)
func (_FluidPool *FluidPoolCallerSession) ReadFromStorage(slot_ [32]byte) (*big.Int, error) {
	return _FluidPool.Contract.ReadFromStorage(&_FluidPool.CallOpts, slot_)
}

// Borrow is a paid mutator transaction binding the contract method 0x242011d5.
//
// Solidity: function borrow(uint256 token0Amt_, uint256 token1Amt_, uint256 maxSharesAmt_, address to_) returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactor) Borrow(opts *bind.TransactOpts, token0Amt_ *big.Int, token1Amt_ *big.Int, maxSharesAmt_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "borrow", token0Amt_, token1Amt_, maxSharesAmt_, to_)
}

// Borrow is a paid mutator transaction binding the contract method 0x242011d5.
//
// Solidity: function borrow(uint256 token0Amt_, uint256 token1Amt_, uint256 maxSharesAmt_, address to_) returns(uint256 shares_)
func (_FluidPool *FluidPoolSession) Borrow(token0Amt_ *big.Int, token1Amt_ *big.Int, maxSharesAmt_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.Borrow(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, maxSharesAmt_, to_)
}

// Borrow is a paid mutator transaction binding the contract method 0x242011d5.
//
// Solidity: function borrow(uint256 token0Amt_, uint256 token1Amt_, uint256 maxSharesAmt_, address to_) returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactorSession) Borrow(token0Amt_ *big.Int, token1Amt_ *big.Int, maxSharesAmt_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.Borrow(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, maxSharesAmt_, to_)
}

// BorrowPerfect is a paid mutator transaction binding the contract method 0xe27203cd.
//
// Solidity: function borrowPerfect(uint256 shares_, uint256 minToken0Borrow_, uint256 minToken1Borrow_, address to_) returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactor) BorrowPerfect(opts *bind.TransactOpts, shares_ *big.Int, minToken0Borrow_ *big.Int, minToken1Borrow_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "borrowPerfect", shares_, minToken0Borrow_, minToken1Borrow_, to_)
}

// BorrowPerfect is a paid mutator transaction binding the contract method 0xe27203cd.
//
// Solidity: function borrowPerfect(uint256 shares_, uint256 minToken0Borrow_, uint256 minToken1Borrow_, address to_) returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolSession) BorrowPerfect(shares_ *big.Int, minToken0Borrow_ *big.Int, minToken1Borrow_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.BorrowPerfect(&_FluidPool.TransactOpts, shares_, minToken0Borrow_, minToken1Borrow_, to_)
}

// BorrowPerfect is a paid mutator transaction binding the contract method 0xe27203cd.
//
// Solidity: function borrowPerfect(uint256 shares_, uint256 minToken0Borrow_, uint256 minToken1Borrow_, address to_) returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactorSession) BorrowPerfect(shares_ *big.Int, minToken0Borrow_ *big.Int, minToken1Borrow_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.BorrowPerfect(&_FluidPool.TransactOpts, shares_, minToken0Borrow_, minToken1Borrow_, to_)
}

// Deposit is a paid mutator transaction binding the contract method 0xe980e1eb.
//
// Solidity: function deposit(uint256 token0Amt_, uint256 token1Amt_, uint256 minSharesAmt_, bool estimate_) payable returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactor) Deposit(opts *bind.TransactOpts, token0Amt_ *big.Int, token1Amt_ *big.Int, minSharesAmt_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "deposit", token0Amt_, token1Amt_, minSharesAmt_, estimate_)
}

// Deposit is a paid mutator transaction binding the contract method 0xe980e1eb.
//
// Solidity: function deposit(uint256 token0Amt_, uint256 token1Amt_, uint256 minSharesAmt_, bool estimate_) payable returns(uint256 shares_)
func (_FluidPool *FluidPoolSession) Deposit(token0Amt_ *big.Int, token1Amt_ *big.Int, minSharesAmt_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.Deposit(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, minSharesAmt_, estimate_)
}

// Deposit is a paid mutator transaction binding the contract method 0xe980e1eb.
//
// Solidity: function deposit(uint256 token0Amt_, uint256 token1Amt_, uint256 minSharesAmt_, bool estimate_) payable returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactorSession) Deposit(token0Amt_ *big.Int, token1Amt_ *big.Int, minSharesAmt_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.Deposit(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, minSharesAmt_, estimate_)
}

// DepositPerfect is a paid mutator transaction binding the contract method 0x4d9036de.
//
// Solidity: function depositPerfect(uint256 shares_, uint256 maxToken0Deposit_, uint256 maxToken1Deposit_, bool estimate_) payable returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactor) DepositPerfect(opts *bind.TransactOpts, shares_ *big.Int, maxToken0Deposit_ *big.Int, maxToken1Deposit_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "depositPerfect", shares_, maxToken0Deposit_, maxToken1Deposit_, estimate_)
}

// DepositPerfect is a paid mutator transaction binding the contract method 0x4d9036de.
//
// Solidity: function depositPerfect(uint256 shares_, uint256 maxToken0Deposit_, uint256 maxToken1Deposit_, bool estimate_) payable returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolSession) DepositPerfect(shares_ *big.Int, maxToken0Deposit_ *big.Int, maxToken1Deposit_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.DepositPerfect(&_FluidPool.TransactOpts, shares_, maxToken0Deposit_, maxToken1Deposit_, estimate_)
}

// DepositPerfect is a paid mutator transaction binding the contract method 0x4d9036de.
//
// Solidity: function depositPerfect(uint256 shares_, uint256 maxToken0Deposit_, uint256 maxToken1Deposit_, bool estimate_) payable returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactorSession) DepositPerfect(shares_ *big.Int, maxToken0Deposit_ *big.Int, maxToken1Deposit_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.DepositPerfect(&_FluidPool.TransactOpts, shares_, maxToken0Deposit_, maxToken1Deposit_, estimate_)
}

// GetPricesAndExchangePrices is a paid mutator transaction binding the contract method 0x916cef4e.
//
// Solidity: function getPricesAndExchangePrices() returns()
func (_FluidPool *FluidPoolTransactor) GetPricesAndExchangePrices(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "getPricesAndExchangePrices")
}

// GetPricesAndExchangePrices is a paid mutator transaction binding the contract method 0x916cef4e.
//
// Solidity: function getPricesAndExchangePrices() returns()
func (_FluidPool *FluidPoolSession) GetPricesAndExchangePrices() (*types.Transaction, error) {
	return _FluidPool.Contract.GetPricesAndExchangePrices(&_FluidPool.TransactOpts)
}

// GetPricesAndExchangePrices is a paid mutator transaction binding the contract method 0x916cef4e.
//
// Solidity: function getPricesAndExchangePrices() returns()
func (_FluidPool *FluidPoolTransactorSession) GetPricesAndExchangePrices() (*types.Transaction, error) {
	return _FluidPool.Contract.GetPricesAndExchangePrices(&_FluidPool.TransactOpts)
}

// LiquidityCallback is a paid mutator transaction binding the contract method 0xad207501.
//
// Solidity: function liquidityCallback(address token_, uint256 amount_, bytes data_) returns()
func (_FluidPool *FluidPoolTransactor) LiquidityCallback(opts *bind.TransactOpts, token_ common.Address, amount_ *big.Int, data_ []byte) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "liquidityCallback", token_, amount_, data_)
}

// LiquidityCallback is a paid mutator transaction binding the contract method 0xad207501.
//
// Solidity: function liquidityCallback(address token_, uint256 amount_, bytes data_) returns()
func (_FluidPool *FluidPoolSession) LiquidityCallback(token_ common.Address, amount_ *big.Int, data_ []byte) (*types.Transaction, error) {
	return _FluidPool.Contract.LiquidityCallback(&_FluidPool.TransactOpts, token_, amount_, data_)
}

// LiquidityCallback is a paid mutator transaction binding the contract method 0xad207501.
//
// Solidity: function liquidityCallback(address token_, uint256 amount_, bytes data_) returns()
func (_FluidPool *FluidPoolTransactorSession) LiquidityCallback(token_ common.Address, amount_ *big.Int, data_ []byte) (*types.Transaction, error) {
	return _FluidPool.Contract.LiquidityCallback(&_FluidPool.TransactOpts, token_, amount_, data_)
}

// Payback is a paid mutator transaction binding the contract method 0x68766981.
//
// Solidity: function payback(uint256 token0Amt_, uint256 token1Amt_, uint256 minSharesAmt_, bool estimate_) payable returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactor) Payback(opts *bind.TransactOpts, token0Amt_ *big.Int, token1Amt_ *big.Int, minSharesAmt_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "payback", token0Amt_, token1Amt_, minSharesAmt_, estimate_)
}

// Payback is a paid mutator transaction binding the contract method 0x68766981.
//
// Solidity: function payback(uint256 token0Amt_, uint256 token1Amt_, uint256 minSharesAmt_, bool estimate_) payable returns(uint256 shares_)
func (_FluidPool *FluidPoolSession) Payback(token0Amt_ *big.Int, token1Amt_ *big.Int, minSharesAmt_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.Payback(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, minSharesAmt_, estimate_)
}

// Payback is a paid mutator transaction binding the contract method 0x68766981.
//
// Solidity: function payback(uint256 token0Amt_, uint256 token1Amt_, uint256 minSharesAmt_, bool estimate_) payable returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactorSession) Payback(token0Amt_ *big.Int, token1Amt_ *big.Int, minSharesAmt_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.Payback(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, minSharesAmt_, estimate_)
}

// PaybackPerfect is a paid mutator transaction binding the contract method 0x5b3d38d7.
//
// Solidity: function paybackPerfect(uint256 shares_, uint256 maxToken0Payback_, uint256 maxToken1Payback_, bool estimate_) payable returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactor) PaybackPerfect(opts *bind.TransactOpts, shares_ *big.Int, maxToken0Payback_ *big.Int, maxToken1Payback_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "paybackPerfect", shares_, maxToken0Payback_, maxToken1Payback_, estimate_)
}

// PaybackPerfect is a paid mutator transaction binding the contract method 0x5b3d38d7.
//
// Solidity: function paybackPerfect(uint256 shares_, uint256 maxToken0Payback_, uint256 maxToken1Payback_, bool estimate_) payable returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolSession) PaybackPerfect(shares_ *big.Int, maxToken0Payback_ *big.Int, maxToken1Payback_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.PaybackPerfect(&_FluidPool.TransactOpts, shares_, maxToken0Payback_, maxToken1Payback_, estimate_)
}

// PaybackPerfect is a paid mutator transaction binding the contract method 0x5b3d38d7.
//
// Solidity: function paybackPerfect(uint256 shares_, uint256 maxToken0Payback_, uint256 maxToken1Payback_, bool estimate_) payable returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactorSession) PaybackPerfect(shares_ *big.Int, maxToken0Payback_ *big.Int, maxToken1Payback_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.PaybackPerfect(&_FluidPool.TransactOpts, shares_, maxToken0Payback_, maxToken1Payback_, estimate_)
}

// PaybackPerfectInOneToken is a paid mutator transaction binding the contract method 0x30acd6fd.
//
// Solidity: function paybackPerfectInOneToken(uint256 shares_, uint256 maxToken0_, uint256 maxToken1_, bool estimate_) payable returns(uint256 paybackAmt_)
func (_FluidPool *FluidPoolTransactor) PaybackPerfectInOneToken(opts *bind.TransactOpts, shares_ *big.Int, maxToken0_ *big.Int, maxToken1_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "paybackPerfectInOneToken", shares_, maxToken0_, maxToken1_, estimate_)
}

// PaybackPerfectInOneToken is a paid mutator transaction binding the contract method 0x30acd6fd.
//
// Solidity: function paybackPerfectInOneToken(uint256 shares_, uint256 maxToken0_, uint256 maxToken1_, bool estimate_) payable returns(uint256 paybackAmt_)
func (_FluidPool *FluidPoolSession) PaybackPerfectInOneToken(shares_ *big.Int, maxToken0_ *big.Int, maxToken1_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.PaybackPerfectInOneToken(&_FluidPool.TransactOpts, shares_, maxToken0_, maxToken1_, estimate_)
}

// PaybackPerfectInOneToken is a paid mutator transaction binding the contract method 0x30acd6fd.
//
// Solidity: function paybackPerfectInOneToken(uint256 shares_, uint256 maxToken0_, uint256 maxToken1_, bool estimate_) payable returns(uint256 paybackAmt_)
func (_FluidPool *FluidPoolTransactorSession) PaybackPerfectInOneToken(shares_ *big.Int, maxToken0_ *big.Int, maxToken1_ *big.Int, estimate_ bool) (*types.Transaction, error) {
	return _FluidPool.Contract.PaybackPerfectInOneToken(&_FluidPool.TransactOpts, shares_, maxToken0_, maxToken1_, estimate_)
}

// SwapIn is a paid mutator transaction binding the contract method 0x2668dfaa.
//
// Solidity: function swapIn(bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_, address to_) payable returns(uint256 amountOut_)
func (_FluidPool *FluidPoolTransactor) SwapIn(opts *bind.TransactOpts, swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "swapIn", swap0to1_, amountIn_, amountOutMin_, to_)
}

// SwapIn is a paid mutator transaction binding the contract method 0x2668dfaa.
//
// Solidity: function swapIn(bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_, address to_) payable returns(uint256 amountOut_)
func (_FluidPool *FluidPoolSession) SwapIn(swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapIn(&_FluidPool.TransactOpts, swap0to1_, amountIn_, amountOutMin_, to_)
}

// SwapIn is a paid mutator transaction binding the contract method 0x2668dfaa.
//
// Solidity: function swapIn(bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_, address to_) payable returns(uint256 amountOut_)
func (_FluidPool *FluidPoolTransactorSession) SwapIn(swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapIn(&_FluidPool.TransactOpts, swap0to1_, amountIn_, amountOutMin_, to_)
}

// SwapInWithCallback is a paid mutator transaction binding the contract method 0xbe17c79c.
//
// Solidity: function swapInWithCallback(bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_, address to_) payable returns(uint256 amountOut_)
func (_FluidPool *FluidPoolTransactor) SwapInWithCallback(opts *bind.TransactOpts, swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "swapInWithCallback", swap0to1_, amountIn_, amountOutMin_, to_)
}

// SwapInWithCallback is a paid mutator transaction binding the contract method 0xbe17c79c.
//
// Solidity: function swapInWithCallback(bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_, address to_) payable returns(uint256 amountOut_)
func (_FluidPool *FluidPoolSession) SwapInWithCallback(swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapInWithCallback(&_FluidPool.TransactOpts, swap0to1_, amountIn_, amountOutMin_, to_)
}

// SwapInWithCallback is a paid mutator transaction binding the contract method 0xbe17c79c.
//
// Solidity: function swapInWithCallback(bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_, address to_) payable returns(uint256 amountOut_)
func (_FluidPool *FluidPoolTransactorSession) SwapInWithCallback(swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapInWithCallback(&_FluidPool.TransactOpts, swap0to1_, amountIn_, amountOutMin_, to_)
}

// SwapOut is a paid mutator transaction binding the contract method 0x286f0e61.
//
// Solidity: function swapOut(bool swap0to1_, uint256 amountOut_, uint256 amountInMax_, address to_) payable returns(uint256 amountIn_)
func (_FluidPool *FluidPoolTransactor) SwapOut(opts *bind.TransactOpts, swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "swapOut", swap0to1_, amountOut_, amountInMax_, to_)
}

// SwapOut is a paid mutator transaction binding the contract method 0x286f0e61.
//
// Solidity: function swapOut(bool swap0to1_, uint256 amountOut_, uint256 amountInMax_, address to_) payable returns(uint256 amountIn_)
func (_FluidPool *FluidPoolSession) SwapOut(swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapOut(&_FluidPool.TransactOpts, swap0to1_, amountOut_, amountInMax_, to_)
}

// SwapOut is a paid mutator transaction binding the contract method 0x286f0e61.
//
// Solidity: function swapOut(bool swap0to1_, uint256 amountOut_, uint256 amountInMax_, address to_) payable returns(uint256 amountIn_)
func (_FluidPool *FluidPoolTransactorSession) SwapOut(swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapOut(&_FluidPool.TransactOpts, swap0to1_, amountOut_, amountInMax_, to_)
}

// SwapOutWithCallback is a paid mutator transaction binding the contract method 0x653295aa.
//
// Solidity: function swapOutWithCallback(bool swap0to1_, uint256 amountOut_, uint256 amountInMax_, address to_) payable returns(uint256 amountIn_)
func (_FluidPool *FluidPoolTransactor) SwapOutWithCallback(opts *bind.TransactOpts, swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "swapOutWithCallback", swap0to1_, amountOut_, amountInMax_, to_)
}

// SwapOutWithCallback is a paid mutator transaction binding the contract method 0x653295aa.
//
// Solidity: function swapOutWithCallback(bool swap0to1_, uint256 amountOut_, uint256 amountInMax_, address to_) payable returns(uint256 amountIn_)
func (_FluidPool *FluidPoolSession) SwapOutWithCallback(swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapOutWithCallback(&_FluidPool.TransactOpts, swap0to1_, amountOut_, amountInMax_, to_)
}

// SwapOutWithCallback is a paid mutator transaction binding the contract method 0x653295aa.
//
// Solidity: function swapOutWithCallback(bool swap0to1_, uint256 amountOut_, uint256 amountInMax_, address to_) payable returns(uint256 amountIn_)
func (_FluidPool *FluidPoolTransactorSession) SwapOutWithCallback(swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.SwapOutWithCallback(&_FluidPool.TransactOpts, swap0to1_, amountOut_, amountInMax_, to_)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd331bef7.
//
// Solidity: function withdraw(uint256 token0Amt_, uint256 token1Amt_, uint256 maxSharesAmt_, address to_) returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactor) Withdraw(opts *bind.TransactOpts, token0Amt_ *big.Int, token1Amt_ *big.Int, maxSharesAmt_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "withdraw", token0Amt_, token1Amt_, maxSharesAmt_, to_)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd331bef7.
//
// Solidity: function withdraw(uint256 token0Amt_, uint256 token1Amt_, uint256 maxSharesAmt_, address to_) returns(uint256 shares_)
func (_FluidPool *FluidPoolSession) Withdraw(token0Amt_ *big.Int, token1Amt_ *big.Int, maxSharesAmt_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.Withdraw(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, maxSharesAmt_, to_)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd331bef7.
//
// Solidity: function withdraw(uint256 token0Amt_, uint256 token1Amt_, uint256 maxSharesAmt_, address to_) returns(uint256 shares_)
func (_FluidPool *FluidPoolTransactorSession) Withdraw(token0Amt_ *big.Int, token1Amt_ *big.Int, maxSharesAmt_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.Withdraw(&_FluidPool.TransactOpts, token0Amt_, token1Amt_, maxSharesAmt_, to_)
}

// WithdrawPerfect is a paid mutator transaction binding the contract method 0x35f0df98.
//
// Solidity: function withdrawPerfect(uint256 shares_, uint256 minToken0Withdraw_, uint256 minToken1Withdraw_, address to_) returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactor) WithdrawPerfect(opts *bind.TransactOpts, shares_ *big.Int, minToken0Withdraw_ *big.Int, minToken1Withdraw_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "withdrawPerfect", shares_, minToken0Withdraw_, minToken1Withdraw_, to_)
}

// WithdrawPerfect is a paid mutator transaction binding the contract method 0x35f0df98.
//
// Solidity: function withdrawPerfect(uint256 shares_, uint256 minToken0Withdraw_, uint256 minToken1Withdraw_, address to_) returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolSession) WithdrawPerfect(shares_ *big.Int, minToken0Withdraw_ *big.Int, minToken1Withdraw_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.WithdrawPerfect(&_FluidPool.TransactOpts, shares_, minToken0Withdraw_, minToken1Withdraw_, to_)
}

// WithdrawPerfect is a paid mutator transaction binding the contract method 0x35f0df98.
//
// Solidity: function withdrawPerfect(uint256 shares_, uint256 minToken0Withdraw_, uint256 minToken1Withdraw_, address to_) returns(uint256 token0Amt_, uint256 token1Amt_)
func (_FluidPool *FluidPoolTransactorSession) WithdrawPerfect(shares_ *big.Int, minToken0Withdraw_ *big.Int, minToken1Withdraw_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.WithdrawPerfect(&_FluidPool.TransactOpts, shares_, minToken0Withdraw_, minToken1Withdraw_, to_)
}

// WithdrawPerfectInOneToken is a paid mutator transaction binding the contract method 0x4c89bfd4.
//
// Solidity: function withdrawPerfectInOneToken(uint256 shares_, uint256 minToken0_, uint256 minToken1_, address to_) returns(uint256 withdrawAmt_)
func (_FluidPool *FluidPoolTransactor) WithdrawPerfectInOneToken(opts *bind.TransactOpts, shares_ *big.Int, minToken0_ *big.Int, minToken1_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.contract.Transact(opts, "withdrawPerfectInOneToken", shares_, minToken0_, minToken1_, to_)
}

// WithdrawPerfectInOneToken is a paid mutator transaction binding the contract method 0x4c89bfd4.
//
// Solidity: function withdrawPerfectInOneToken(uint256 shares_, uint256 minToken0_, uint256 minToken1_, address to_) returns(uint256 withdrawAmt_)
func (_FluidPool *FluidPoolSession) WithdrawPerfectInOneToken(shares_ *big.Int, minToken0_ *big.Int, minToken1_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.WithdrawPerfectInOneToken(&_FluidPool.TransactOpts, shares_, minToken0_, minToken1_, to_)
}

// WithdrawPerfectInOneToken is a paid mutator transaction binding the contract method 0x4c89bfd4.
//
// Solidity: function withdrawPerfectInOneToken(uint256 shares_, uint256 minToken0_, uint256 minToken1_, address to_) returns(uint256 withdrawAmt_)
func (_FluidPool *FluidPoolTransactorSession) WithdrawPerfectInOneToken(shares_ *big.Int, minToken0_ *big.Int, minToken1_ *big.Int, to_ common.Address) (*types.Transaction, error) {
	return _FluidPool.Contract.WithdrawPerfectInOneToken(&_FluidPool.TransactOpts, shares_, minToken0_, minToken1_, to_)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_FluidPool *FluidPoolTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _FluidPool.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_FluidPool *FluidPoolSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _FluidPool.Contract.Fallback(&_FluidPool.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_FluidPool *FluidPoolTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _FluidPool.Contract.Fallback(&_FluidPool.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_FluidPool *FluidPoolTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidPool.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_FluidPool *FluidPoolSession) Receive() (*types.Transaction, error) {
	return _FluidPool.Contract.Receive(&_FluidPool.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_FluidPool *FluidPoolTransactorSession) Receive() (*types.Transaction, error) {
	return _FluidPool.Contract.Receive(&_FluidPool.TransactOpts)
}

// FluidPoolLogArbitrageIterator is returned from FilterLogArbitrage and is used to iterate over the raw logs and unpacked data for LogArbitrage events raised by the FluidPool contract.
type FluidPoolLogArbitrageIterator struct {
	Event *FluidPoolLogArbitrage // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogArbitrageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogArbitrage)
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
		it.Event = new(FluidPoolLogArbitrage)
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
func (it *FluidPoolLogArbitrageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogArbitrageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogArbitrage represents a LogArbitrage event raised by the FluidPool contract.
type FluidPoolLogArbitrage struct {
	Routing *big.Int
	AmtOut  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLogArbitrage is a free log retrieval operation binding the contract event 0x063def03d41a2957d43156b97c271f3e4adea600722defb2cf6ebf9a27650056.
//
// Solidity: event LogArbitrage(int256 routing, uint256 amtOut)
func (_FluidPool *FluidPoolFilterer) FilterLogArbitrage(opts *bind.FilterOpts) (*FluidPoolLogArbitrageIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogArbitrage")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogArbitrageIterator{contract: _FluidPool.contract, event: "LogArbitrage", logs: logs, sub: sub}, nil
}

// WatchLogArbitrage is a free log subscription operation binding the contract event 0x063def03d41a2957d43156b97c271f3e4adea600722defb2cf6ebf9a27650056.
//
// Solidity: event LogArbitrage(int256 routing, uint256 amtOut)
func (_FluidPool *FluidPoolFilterer) WatchLogArbitrage(opts *bind.WatchOpts, sink chan<- *FluidPoolLogArbitrage) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogArbitrage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogArbitrage)
				if err := _FluidPool.contract.UnpackLog(event, "LogArbitrage", log); err != nil {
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

// ParseLogArbitrage is a log parse operation binding the contract event 0x063def03d41a2957d43156b97c271f3e4adea600722defb2cf6ebf9a27650056.
//
// Solidity: event LogArbitrage(int256 routing, uint256 amtOut)
func (_FluidPool *FluidPoolFilterer) ParseLogArbitrage(log types.Log) (*FluidPoolLogArbitrage, error) {
	event := new(FluidPoolLogArbitrage)
	if err := _FluidPool.contract.UnpackLog(event, "LogArbitrage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogBorrowDebtLiquidityIterator is returned from FilterLogBorrowDebtLiquidity and is used to iterate over the raw logs and unpacked data for LogBorrowDebtLiquidity events raised by the FluidPool contract.
type FluidPoolLogBorrowDebtLiquidityIterator struct {
	Event *FluidPoolLogBorrowDebtLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogBorrowDebtLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogBorrowDebtLiquidity)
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
		it.Event = new(FluidPoolLogBorrowDebtLiquidity)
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
func (it *FluidPoolLogBorrowDebtLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogBorrowDebtLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogBorrowDebtLiquidity represents a LogBorrowDebtLiquidity event raised by the FluidPool contract.
type FluidPoolLogBorrowDebtLiquidity struct {
	Amount0 *big.Int
	Amount1 *big.Int
	Shares  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLogBorrowDebtLiquidity is a free log retrieval operation binding the contract event 0x7f81427bed699dc7e687c5ddae6061932938818f79fc0e68903d55ef75ca4561.
//
// Solidity: event LogBorrowDebtLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) FilterLogBorrowDebtLiquidity(opts *bind.FilterOpts) (*FluidPoolLogBorrowDebtLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogBorrowDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogBorrowDebtLiquidityIterator{contract: _FluidPool.contract, event: "LogBorrowDebtLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogBorrowDebtLiquidity is a free log subscription operation binding the contract event 0x7f81427bed699dc7e687c5ddae6061932938818f79fc0e68903d55ef75ca4561.
//
// Solidity: event LogBorrowDebtLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) WatchLogBorrowDebtLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogBorrowDebtLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogBorrowDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogBorrowDebtLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogBorrowDebtLiquidity", log); err != nil {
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

// ParseLogBorrowDebtLiquidity is a log parse operation binding the contract event 0x7f81427bed699dc7e687c5ddae6061932938818f79fc0e68903d55ef75ca4561.
//
// Solidity: event LogBorrowDebtLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) ParseLogBorrowDebtLiquidity(log types.Log) (*FluidPoolLogBorrowDebtLiquidity, error) {
	event := new(FluidPoolLogBorrowDebtLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogBorrowDebtLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogBorrowPerfectDebtLiquidityIterator is returned from FilterLogBorrowPerfectDebtLiquidity and is used to iterate over the raw logs and unpacked data for LogBorrowPerfectDebtLiquidity events raised by the FluidPool contract.
type FluidPoolLogBorrowPerfectDebtLiquidityIterator struct {
	Event *FluidPoolLogBorrowPerfectDebtLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogBorrowPerfectDebtLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogBorrowPerfectDebtLiquidity)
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
		it.Event = new(FluidPoolLogBorrowPerfectDebtLiquidity)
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
func (it *FluidPoolLogBorrowPerfectDebtLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogBorrowPerfectDebtLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogBorrowPerfectDebtLiquidity represents a LogBorrowPerfectDebtLiquidity event raised by the FluidPool contract.
type FluidPoolLogBorrowPerfectDebtLiquidity struct {
	Shares    *big.Int
	Token0Amt *big.Int
	Token1Amt *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogBorrowPerfectDebtLiquidity is a free log retrieval operation binding the contract event 0x486d991947a88580130ff5acd9ec54dc37fb8da4bf6ab78871d5cd6fa5816df7.
//
// Solidity: event LogBorrowPerfectDebtLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) FilterLogBorrowPerfectDebtLiquidity(opts *bind.FilterOpts) (*FluidPoolLogBorrowPerfectDebtLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogBorrowPerfectDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogBorrowPerfectDebtLiquidityIterator{contract: _FluidPool.contract, event: "LogBorrowPerfectDebtLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogBorrowPerfectDebtLiquidity is a free log subscription operation binding the contract event 0x486d991947a88580130ff5acd9ec54dc37fb8da4bf6ab78871d5cd6fa5816df7.
//
// Solidity: event LogBorrowPerfectDebtLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) WatchLogBorrowPerfectDebtLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogBorrowPerfectDebtLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogBorrowPerfectDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogBorrowPerfectDebtLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogBorrowPerfectDebtLiquidity", log); err != nil {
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

// ParseLogBorrowPerfectDebtLiquidity is a log parse operation binding the contract event 0x486d991947a88580130ff5acd9ec54dc37fb8da4bf6ab78871d5cd6fa5816df7.
//
// Solidity: event LogBorrowPerfectDebtLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) ParseLogBorrowPerfectDebtLiquidity(log types.Log) (*FluidPoolLogBorrowPerfectDebtLiquidity, error) {
	event := new(FluidPoolLogBorrowPerfectDebtLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogBorrowPerfectDebtLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogDepositColLiquidityIterator is returned from FilterLogDepositColLiquidity and is used to iterate over the raw logs and unpacked data for LogDepositColLiquidity events raised by the FluidPool contract.
type FluidPoolLogDepositColLiquidityIterator struct {
	Event *FluidPoolLogDepositColLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogDepositColLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogDepositColLiquidity)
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
		it.Event = new(FluidPoolLogDepositColLiquidity)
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
func (it *FluidPoolLogDepositColLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogDepositColLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogDepositColLiquidity represents a LogDepositColLiquidity event raised by the FluidPool contract.
type FluidPoolLogDepositColLiquidity struct {
	Amount0 *big.Int
	Amount1 *big.Int
	Shares  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLogDepositColLiquidity is a free log retrieval operation binding the contract event 0xbfea92097a2487d6a5ccf7b7adc36b6002238f3106568ba4359770f4b67365a4.
//
// Solidity: event LogDepositColLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) FilterLogDepositColLiquidity(opts *bind.FilterOpts) (*FluidPoolLogDepositColLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogDepositColLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogDepositColLiquidityIterator{contract: _FluidPool.contract, event: "LogDepositColLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogDepositColLiquidity is a free log subscription operation binding the contract event 0xbfea92097a2487d6a5ccf7b7adc36b6002238f3106568ba4359770f4b67365a4.
//
// Solidity: event LogDepositColLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) WatchLogDepositColLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogDepositColLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogDepositColLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogDepositColLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogDepositColLiquidity", log); err != nil {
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

// ParseLogDepositColLiquidity is a log parse operation binding the contract event 0xbfea92097a2487d6a5ccf7b7adc36b6002238f3106568ba4359770f4b67365a4.
//
// Solidity: event LogDepositColLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) ParseLogDepositColLiquidity(log types.Log) (*FluidPoolLogDepositColLiquidity, error) {
	event := new(FluidPoolLogDepositColLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogDepositColLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogDepositPerfectColLiquidityIterator is returned from FilterLogDepositPerfectColLiquidity and is used to iterate over the raw logs and unpacked data for LogDepositPerfectColLiquidity events raised by the FluidPool contract.
type FluidPoolLogDepositPerfectColLiquidityIterator struct {
	Event *FluidPoolLogDepositPerfectColLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogDepositPerfectColLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogDepositPerfectColLiquidity)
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
		it.Event = new(FluidPoolLogDepositPerfectColLiquidity)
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
func (it *FluidPoolLogDepositPerfectColLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogDepositPerfectColLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogDepositPerfectColLiquidity represents a LogDepositPerfectColLiquidity event raised by the FluidPool contract.
type FluidPoolLogDepositPerfectColLiquidity struct {
	Shares    *big.Int
	Token0Amt *big.Int
	Token1Amt *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogDepositPerfectColLiquidity is a free log retrieval operation binding the contract event 0x255672effa3d8ba46e409fc964ae332b84d3107ba3a5096b22734606519528a3.
//
// Solidity: event LogDepositPerfectColLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) FilterLogDepositPerfectColLiquidity(opts *bind.FilterOpts) (*FluidPoolLogDepositPerfectColLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogDepositPerfectColLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogDepositPerfectColLiquidityIterator{contract: _FluidPool.contract, event: "LogDepositPerfectColLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogDepositPerfectColLiquidity is a free log subscription operation binding the contract event 0x255672effa3d8ba46e409fc964ae332b84d3107ba3a5096b22734606519528a3.
//
// Solidity: event LogDepositPerfectColLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) WatchLogDepositPerfectColLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogDepositPerfectColLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogDepositPerfectColLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogDepositPerfectColLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogDepositPerfectColLiquidity", log); err != nil {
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

// ParseLogDepositPerfectColLiquidity is a log parse operation binding the contract event 0x255672effa3d8ba46e409fc964ae332b84d3107ba3a5096b22734606519528a3.
//
// Solidity: event LogDepositPerfectColLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) ParseLogDepositPerfectColLiquidity(log types.Log) (*FluidPoolLogDepositPerfectColLiquidity, error) {
	event := new(FluidPoolLogDepositPerfectColLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogDepositPerfectColLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogPaybackDebtInOneTokenIterator is returned from FilterLogPaybackDebtInOneToken and is used to iterate over the raw logs and unpacked data for LogPaybackDebtInOneToken events raised by the FluidPool contract.
type FluidPoolLogPaybackDebtInOneTokenIterator struct {
	Event *FluidPoolLogPaybackDebtInOneToken // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogPaybackDebtInOneTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogPaybackDebtInOneToken)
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
		it.Event = new(FluidPoolLogPaybackDebtInOneToken)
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
func (it *FluidPoolLogPaybackDebtInOneTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogPaybackDebtInOneTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogPaybackDebtInOneToken represents a LogPaybackDebtInOneToken event raised by the FluidPool contract.
type FluidPoolLogPaybackDebtInOneToken struct {
	Shares    *big.Int
	Token0Amt *big.Int
	Token1Amt *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogPaybackDebtInOneToken is a free log retrieval operation binding the contract event 0x97dfa84cbffcf65b8d034f057439472bc93868a66cc0e728c2faffb00f8b4923.
//
// Solidity: event LogPaybackDebtInOneToken(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) FilterLogPaybackDebtInOneToken(opts *bind.FilterOpts) (*FluidPoolLogPaybackDebtInOneTokenIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogPaybackDebtInOneToken")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogPaybackDebtInOneTokenIterator{contract: _FluidPool.contract, event: "LogPaybackDebtInOneToken", logs: logs, sub: sub}, nil
}

// WatchLogPaybackDebtInOneToken is a free log subscription operation binding the contract event 0x97dfa84cbffcf65b8d034f057439472bc93868a66cc0e728c2faffb00f8b4923.
//
// Solidity: event LogPaybackDebtInOneToken(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) WatchLogPaybackDebtInOneToken(opts *bind.WatchOpts, sink chan<- *FluidPoolLogPaybackDebtInOneToken) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogPaybackDebtInOneToken")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogPaybackDebtInOneToken)
				if err := _FluidPool.contract.UnpackLog(event, "LogPaybackDebtInOneToken", log); err != nil {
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

// ParseLogPaybackDebtInOneToken is a log parse operation binding the contract event 0x97dfa84cbffcf65b8d034f057439472bc93868a66cc0e728c2faffb00f8b4923.
//
// Solidity: event LogPaybackDebtInOneToken(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) ParseLogPaybackDebtInOneToken(log types.Log) (*FluidPoolLogPaybackDebtInOneToken, error) {
	event := new(FluidPoolLogPaybackDebtInOneToken)
	if err := _FluidPool.contract.UnpackLog(event, "LogPaybackDebtInOneToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogPaybackDebtLiquidityIterator is returned from FilterLogPaybackDebtLiquidity and is used to iterate over the raw logs and unpacked data for LogPaybackDebtLiquidity events raised by the FluidPool contract.
type FluidPoolLogPaybackDebtLiquidityIterator struct {
	Event *FluidPoolLogPaybackDebtLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogPaybackDebtLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogPaybackDebtLiquidity)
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
		it.Event = new(FluidPoolLogPaybackDebtLiquidity)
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
func (it *FluidPoolLogPaybackDebtLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogPaybackDebtLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogPaybackDebtLiquidity represents a LogPaybackDebtLiquidity event raised by the FluidPool contract.
type FluidPoolLogPaybackDebtLiquidity struct {
	Amount0 *big.Int
	Amount1 *big.Int
	Shares  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLogPaybackDebtLiquidity is a free log retrieval operation binding the contract event 0xb69f152a70520703fe7ab4872a0cb3928386b68cf3c6c83c5d1fc08d196991e8.
//
// Solidity: event LogPaybackDebtLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) FilterLogPaybackDebtLiquidity(opts *bind.FilterOpts) (*FluidPoolLogPaybackDebtLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogPaybackDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogPaybackDebtLiquidityIterator{contract: _FluidPool.contract, event: "LogPaybackDebtLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogPaybackDebtLiquidity is a free log subscription operation binding the contract event 0xb69f152a70520703fe7ab4872a0cb3928386b68cf3c6c83c5d1fc08d196991e8.
//
// Solidity: event LogPaybackDebtLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) WatchLogPaybackDebtLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogPaybackDebtLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogPaybackDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogPaybackDebtLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogPaybackDebtLiquidity", log); err != nil {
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

// ParseLogPaybackDebtLiquidity is a log parse operation binding the contract event 0xb69f152a70520703fe7ab4872a0cb3928386b68cf3c6c83c5d1fc08d196991e8.
//
// Solidity: event LogPaybackDebtLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) ParseLogPaybackDebtLiquidity(log types.Log) (*FluidPoolLogPaybackDebtLiquidity, error) {
	event := new(FluidPoolLogPaybackDebtLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogPaybackDebtLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogPaybackPerfectDebtLiquidityIterator is returned from FilterLogPaybackPerfectDebtLiquidity and is used to iterate over the raw logs and unpacked data for LogPaybackPerfectDebtLiquidity events raised by the FluidPool contract.
type FluidPoolLogPaybackPerfectDebtLiquidityIterator struct {
	Event *FluidPoolLogPaybackPerfectDebtLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogPaybackPerfectDebtLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogPaybackPerfectDebtLiquidity)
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
		it.Event = new(FluidPoolLogPaybackPerfectDebtLiquidity)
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
func (it *FluidPoolLogPaybackPerfectDebtLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogPaybackPerfectDebtLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogPaybackPerfectDebtLiquidity represents a LogPaybackPerfectDebtLiquidity event raised by the FluidPool contract.
type FluidPoolLogPaybackPerfectDebtLiquidity struct {
	Shares    *big.Int
	Token0Amt *big.Int
	Token1Amt *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogPaybackPerfectDebtLiquidity is a free log retrieval operation binding the contract event 0x03b77b44c2fe8816d55a2e4f90a87538c48d4148e35224c07049fd2304fa3a30.
//
// Solidity: event LogPaybackPerfectDebtLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) FilterLogPaybackPerfectDebtLiquidity(opts *bind.FilterOpts) (*FluidPoolLogPaybackPerfectDebtLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogPaybackPerfectDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogPaybackPerfectDebtLiquidityIterator{contract: _FluidPool.contract, event: "LogPaybackPerfectDebtLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogPaybackPerfectDebtLiquidity is a free log subscription operation binding the contract event 0x03b77b44c2fe8816d55a2e4f90a87538c48d4148e35224c07049fd2304fa3a30.
//
// Solidity: event LogPaybackPerfectDebtLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) WatchLogPaybackPerfectDebtLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogPaybackPerfectDebtLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogPaybackPerfectDebtLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogPaybackPerfectDebtLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogPaybackPerfectDebtLiquidity", log); err != nil {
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

// ParseLogPaybackPerfectDebtLiquidity is a log parse operation binding the contract event 0x03b77b44c2fe8816d55a2e4f90a87538c48d4148e35224c07049fd2304fa3a30.
//
// Solidity: event LogPaybackPerfectDebtLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) ParseLogPaybackPerfectDebtLiquidity(log types.Log) (*FluidPoolLogPaybackPerfectDebtLiquidity, error) {
	event := new(FluidPoolLogPaybackPerfectDebtLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogPaybackPerfectDebtLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogWithdrawColInOneTokenIterator is returned from FilterLogWithdrawColInOneToken and is used to iterate over the raw logs and unpacked data for LogWithdrawColInOneToken events raised by the FluidPool contract.
type FluidPoolLogWithdrawColInOneTokenIterator struct {
	Event *FluidPoolLogWithdrawColInOneToken // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogWithdrawColInOneTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogWithdrawColInOneToken)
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
		it.Event = new(FluidPoolLogWithdrawColInOneToken)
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
func (it *FluidPoolLogWithdrawColInOneTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogWithdrawColInOneTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogWithdrawColInOneToken represents a LogWithdrawColInOneToken event raised by the FluidPool contract.
type FluidPoolLogWithdrawColInOneToken struct {
	Shares    *big.Int
	Token0Amt *big.Int
	Token1Amt *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogWithdrawColInOneToken is a free log retrieval operation binding the contract event 0xc98f37914e06db36c18654484db85c4bb864575a1b9f8181133ff33dea2d34f3.
//
// Solidity: event LogWithdrawColInOneToken(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) FilterLogWithdrawColInOneToken(opts *bind.FilterOpts) (*FluidPoolLogWithdrawColInOneTokenIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogWithdrawColInOneToken")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogWithdrawColInOneTokenIterator{contract: _FluidPool.contract, event: "LogWithdrawColInOneToken", logs: logs, sub: sub}, nil
}

// WatchLogWithdrawColInOneToken is a free log subscription operation binding the contract event 0xc98f37914e06db36c18654484db85c4bb864575a1b9f8181133ff33dea2d34f3.
//
// Solidity: event LogWithdrawColInOneToken(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) WatchLogWithdrawColInOneToken(opts *bind.WatchOpts, sink chan<- *FluidPoolLogWithdrawColInOneToken) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogWithdrawColInOneToken")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogWithdrawColInOneToken)
				if err := _FluidPool.contract.UnpackLog(event, "LogWithdrawColInOneToken", log); err != nil {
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

// ParseLogWithdrawColInOneToken is a log parse operation binding the contract event 0xc98f37914e06db36c18654484db85c4bb864575a1b9f8181133ff33dea2d34f3.
//
// Solidity: event LogWithdrawColInOneToken(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) ParseLogWithdrawColInOneToken(log types.Log) (*FluidPoolLogWithdrawColInOneToken, error) {
	event := new(FluidPoolLogWithdrawColInOneToken)
	if err := _FluidPool.contract.UnpackLog(event, "LogWithdrawColInOneToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogWithdrawColLiquidityIterator is returned from FilterLogWithdrawColLiquidity and is used to iterate over the raw logs and unpacked data for LogWithdrawColLiquidity events raised by the FluidPool contract.
type FluidPoolLogWithdrawColLiquidityIterator struct {
	Event *FluidPoolLogWithdrawColLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogWithdrawColLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogWithdrawColLiquidity)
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
		it.Event = new(FluidPoolLogWithdrawColLiquidity)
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
func (it *FluidPoolLogWithdrawColLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogWithdrawColLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogWithdrawColLiquidity represents a LogWithdrawColLiquidity event raised by the FluidPool contract.
type FluidPoolLogWithdrawColLiquidity struct {
	Amount0 *big.Int
	Amount1 *big.Int
	Shares  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLogWithdrawColLiquidity is a free log retrieval operation binding the contract event 0xb61c7f3b23fe9335cc6c6a6e7036457758470877e61a19a5b4924e1ff8289624.
//
// Solidity: event LogWithdrawColLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) FilterLogWithdrawColLiquidity(opts *bind.FilterOpts) (*FluidPoolLogWithdrawColLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogWithdrawColLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogWithdrawColLiquidityIterator{contract: _FluidPool.contract, event: "LogWithdrawColLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogWithdrawColLiquidity is a free log subscription operation binding the contract event 0xb61c7f3b23fe9335cc6c6a6e7036457758470877e61a19a5b4924e1ff8289624.
//
// Solidity: event LogWithdrawColLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) WatchLogWithdrawColLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogWithdrawColLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogWithdrawColLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogWithdrawColLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogWithdrawColLiquidity", log); err != nil {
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

// ParseLogWithdrawColLiquidity is a log parse operation binding the contract event 0xb61c7f3b23fe9335cc6c6a6e7036457758470877e61a19a5b4924e1ff8289624.
//
// Solidity: event LogWithdrawColLiquidity(uint256 amount0, uint256 amount1, uint256 shares)
func (_FluidPool *FluidPoolFilterer) ParseLogWithdrawColLiquidity(log types.Log) (*FluidPoolLogWithdrawColLiquidity, error) {
	event := new(FluidPoolLogWithdrawColLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogWithdrawColLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolLogWithdrawPerfectColLiquidityIterator is returned from FilterLogWithdrawPerfectColLiquidity and is used to iterate over the raw logs and unpacked data for LogWithdrawPerfectColLiquidity events raised by the FluidPool contract.
type FluidPoolLogWithdrawPerfectColLiquidityIterator struct {
	Event *FluidPoolLogWithdrawPerfectColLiquidity // Event containing the contract specifics and raw log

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
func (it *FluidPoolLogWithdrawPerfectColLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolLogWithdrawPerfectColLiquidity)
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
		it.Event = new(FluidPoolLogWithdrawPerfectColLiquidity)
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
func (it *FluidPoolLogWithdrawPerfectColLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolLogWithdrawPerfectColLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolLogWithdrawPerfectColLiquidity represents a LogWithdrawPerfectColLiquidity event raised by the FluidPool contract.
type FluidPoolLogWithdrawPerfectColLiquidity struct {
	Shares    *big.Int
	Token0Amt *big.Int
	Token1Amt *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogWithdrawPerfectColLiquidity is a free log retrieval operation binding the contract event 0x6f837572c1ef6e010a841ff938d593ec054984fefe29df2a0634bbf01f4db35b.
//
// Solidity: event LogWithdrawPerfectColLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) FilterLogWithdrawPerfectColLiquidity(opts *bind.FilterOpts) (*FluidPoolLogWithdrawPerfectColLiquidityIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "LogWithdrawPerfectColLiquidity")
	if err != nil {
		return nil, err
	}
	return &FluidPoolLogWithdrawPerfectColLiquidityIterator{contract: _FluidPool.contract, event: "LogWithdrawPerfectColLiquidity", logs: logs, sub: sub}, nil
}

// WatchLogWithdrawPerfectColLiquidity is a free log subscription operation binding the contract event 0x6f837572c1ef6e010a841ff938d593ec054984fefe29df2a0634bbf01f4db35b.
//
// Solidity: event LogWithdrawPerfectColLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) WatchLogWithdrawPerfectColLiquidity(opts *bind.WatchOpts, sink chan<- *FluidPoolLogWithdrawPerfectColLiquidity) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "LogWithdrawPerfectColLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolLogWithdrawPerfectColLiquidity)
				if err := _FluidPool.contract.UnpackLog(event, "LogWithdrawPerfectColLiquidity", log); err != nil {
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

// ParseLogWithdrawPerfectColLiquidity is a log parse operation binding the contract event 0x6f837572c1ef6e010a841ff938d593ec054984fefe29df2a0634bbf01f4db35b.
//
// Solidity: event LogWithdrawPerfectColLiquidity(uint256 shares, uint256 token0Amt, uint256 token1Amt)
func (_FluidPool *FluidPoolFilterer) ParseLogWithdrawPerfectColLiquidity(log types.Log) (*FluidPoolLogWithdrawPerfectColLiquidity, error) {
	event := new(FluidPoolLogWithdrawPerfectColLiquidity)
	if err := _FluidPool.contract.UnpackLog(event, "LogWithdrawPerfectColLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FluidPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the FluidPool contract.
type FluidPoolSwapIterator struct {
	Event *FluidPoolSwap // Event containing the contract specifics and raw log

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
func (it *FluidPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FluidPoolSwap)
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
		it.Event = new(FluidPoolSwap)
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
func (it *FluidPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FluidPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FluidPoolSwap represents a Swap event raised by the FluidPool contract.
type FluidPoolSwap struct {
	Swap0to1  bool
	AmountIn  *big.Int
	AmountOut *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xdc004dbca4ef9c966218431ee5d9133d337ad018dd5b5c5493722803f75c64f7.
//
// Solidity: event Swap(bool swap0to1, uint256 amountIn, uint256 amountOut, address to)
func (_FluidPool *FluidPoolFilterer) FilterSwap(opts *bind.FilterOpts) (*FluidPoolSwapIterator, error) {

	logs, sub, err := _FluidPool.contract.FilterLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return &FluidPoolSwapIterator{contract: _FluidPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xdc004dbca4ef9c966218431ee5d9133d337ad018dd5b5c5493722803f75c64f7.
//
// Solidity: event Swap(bool swap0to1, uint256 amountIn, uint256 amountOut, address to)
func (_FluidPool *FluidPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *FluidPoolSwap) (event.Subscription, error) {

	logs, sub, err := _FluidPool.contract.WatchLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FluidPoolSwap)
				if err := _FluidPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xdc004dbca4ef9c966218431ee5d9133d337ad018dd5b5c5493722803f75c64f7.
//
// Solidity: event Swap(bool swap0to1, uint256 amountIn, uint256 amountOut, address to)
func (_FluidPool *FluidPoolFilterer) ParseSwap(log types.Log) (*FluidPoolSwap, error) {
	event := new(FluidPoolSwap)
	if err := _FluidPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
