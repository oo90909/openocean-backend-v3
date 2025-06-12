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

// IFluidDexT1CollateralReserves is an auto generated low-level Go binding around an user-defined struct.
type IFluidDexT1CollateralReserves struct {
	Token0RealReserves      *big.Int
	Token1RealReserves      *big.Int
	Token0ImaginaryReserves *big.Int
	Token1ImaginaryReserves *big.Int
}

// IFluidDexT1ConstantViews is an auto generated low-level Go binding around an user-defined struct.
type IFluidDexT1ConstantViews struct {
	DexId                   *big.Int
	Liquidity               common.Address
	Factory                 common.Address
	Implementations         IFluidDexT1Implementations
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

// IFluidDexT1ConstantViews2 is an auto generated low-level Go binding around an user-defined struct.
type IFluidDexT1ConstantViews2 struct {
	Token0NumeratorPrecision   *big.Int
	Token0DenominatorPrecision *big.Int
	Token1NumeratorPrecision   *big.Int
	Token1DenominatorPrecision *big.Int
}

// IFluidDexT1DebtReserves is an auto generated low-level Go binding around an user-defined struct.
type IFluidDexT1DebtReserves struct {
	Token0Debt              *big.Int
	Token1Debt              *big.Int
	Token0RealReserves      *big.Int
	Token1RealReserves      *big.Int
	Token0ImaginaryReserves *big.Int
	Token1ImaginaryReserves *big.Int
}

// IFluidDexT1Implementations is an auto generated low-level Go binding around an user-defined struct.
type IFluidDexT1Implementations struct {
	Shift                      common.Address
	Admin                      common.Address
	ColOperations              common.Address
	DebtOperations             common.Address
	PerfectOperationsAndOracle common.Address
}

// IFluidDexT1PricesAndExchangePrice is an auto generated low-level Go binding around an user-defined struct.
type IFluidDexT1PricesAndExchangePrice struct {
	LastStoredPrice           *big.Int
	CenterPrice               *big.Int
	UpperRange                *big.Int
	LowerRange                *big.Int
	GeometricMean             *big.Int
	SupplyToken0ExchangePrice *big.Int
	BorrowToken0ExchangePrice *big.Int
	SupplyToken1ExchangePrice *big.Int
	BorrowToken1ExchangePrice *big.Int
}

// StructsDexLimits is an auto generated low-level Go binding around an user-defined struct.
type StructsDexLimits struct {
	WithdrawableToken0 StructsTokenLimit
	WithdrawableToken1 StructsTokenLimit
	BorrowableToken0   StructsTokenLimit
	BorrowableToken1   StructsTokenLimit
}

// StructsPool is an auto generated low-level Go binding around an user-defined struct.
type StructsPool struct {
	Pool   common.Address
	Token0 common.Address
	Token1 common.Address
	Fee    *big.Int
}

// StructsPoolWithReserves is an auto generated low-level Go binding around an user-defined struct.
type StructsPoolWithReserves struct {
	Pool               common.Address
	Token0             common.Address
	Token1             common.Address
	Fee                *big.Int
	CenterPrice        *big.Int
	CollateralReserves IFluidDexT1CollateralReserves
	DebtReserves       IFluidDexT1DebtReserves
	Limits             StructsDexLimits
}

// StructsTokenLimit is an auto generated low-level Go binding around an user-defined struct.
type StructsTokenLimit struct {
	Available      *big.Int
	ExpandsTo      *big.Int
	ExpandDuration *big.Int
}

// FluidResolverMetaData contains all meta data concerning the FluidResolver contract.
var FluidResolverMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"factory_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"liquidity_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"liquidityResolver_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"FACTORY\",\"outputs\":[{\"internalType\":\"contractIFluidDexFactory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"LIQUIDITY\",\"outputs\":[{\"internalType\":\"contractIFluidLiquidity\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"LIQUIDITY_RESOLVER\",\"outputs\":[{\"internalType\":\"contractIFluidLiquidityResolver\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"swap0to1_\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountIn_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin_\",\"type\":\"uint256\"}],\"name\":\"estimateSwapIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"swap0to1_\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountOut_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMax_\",\"type\":\"uint256\"}],\"name\":\"estimateSwapOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn_\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllPoolAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"pools_\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllPools\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.Pool[]\",\"name\":\"pools_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllPoolsReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"collateralReserves\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"debtReserves\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.PoolWithReserves[]\",\"name\":\"poolsReserves_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllPoolsReservesAdjusted\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"collateralReserves\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"debtReserves\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.PoolWithReserves[]\",\"name\":\"poolsReserves_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"}],\"name\":\"getDexCollateralReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"reserves_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"}],\"name\":\"getDexCollateralReservesAdjusted\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"reserves_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"}],\"name\":\"getDexDebtReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"reserves_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"}],\"name\":\"getDexDebtReservesAdjusted\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"reserves_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"}],\"name\":\"getDexLimits\",\"outputs\":[{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dex_\",\"type\":\"address\"}],\"name\":\"getDexPricesAndExchangePrices\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"lastStoredPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"upperRange\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lowerRange\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"geometricMean\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"supplyToken0ExchangePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"borrowToken0ExchangePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"supplyToken1ExchangePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"borrowToken1ExchangePrice\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.PricesAndExchangePrice\",\"name\":\"pex_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"poolId_\",\"type\":\"uint256\"}],\"name\":\"getPool\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.Pool\",\"name\":\"pool_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"poolId_\",\"type\":\"uint256\"}],\"name\":\"getPoolAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"name\":\"getPoolConstantsView\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"dexId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"liquidity\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"shift\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"colOperations\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"debtOperations\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"perfectOperationsAndOracle\",\"type\":\"address\"}],\"internalType\":\"structIFluidDexT1.Implementations\",\"name\":\"implementations\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"deployerContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"supplyToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"borrowToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"supplyToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"borrowToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"exchangePriceToken0Slot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"exchangePriceToken1Slot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"oracleMapping\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.ConstantViews\",\"name\":\"constantsView_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"name\":\"getPoolConstantsView2\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0NumeratorPrecision\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0DenominatorPrecision\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1NumeratorPrecision\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1DenominatorPrecision\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.ConstantViews2\",\"name\":\"constantsView2_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"name\":\"getPoolFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"fee_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"name\":\"getPoolReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"collateralReserves\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"debtReserves\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.PoolWithReserves\",\"name\":\"poolReserves_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"name\":\"getPoolReservesAdjusted\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"collateralReserves\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"debtReserves\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.PoolWithReserves\",\"name\":\"poolReserves_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool_\",\"type\":\"address\"}],\"name\":\"getPoolTokens\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"token0_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"pools_\",\"type\":\"address[]\"}],\"name\":\"getPoolsReserves\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"collateralReserves\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"debtReserves\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.PoolWithReserves[]\",\"name\":\"poolsReserves_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"pools_\",\"type\":\"address[]\"}],\"name\":\"getPoolsReservesAdjusted\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerPrice\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.CollateralReserves\",\"name\":\"collateralReserves\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"token0Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1Debt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1RealReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token0ImaginaryReserves\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"token1ImaginaryReserves\",\"type\":\"uint256\"}],\"internalType\":\"structIFluidDexT1.DebtReserves\",\"name\":\"debtReserves\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"withdrawableToken1\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken0\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandsTo\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expandDuration\",\"type\":\"uint256\"}],\"internalType\":\"structStructs.TokenLimit\",\"name\":\"borrowableToken1\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.DexLimits\",\"name\":\"limits\",\"type\":\"tuple\"}],\"internalType\":\"structStructs.PoolWithReserves[]\",\"name\":\"poolsReserves_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalPools\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// FluidResolverABI is the input ABI used to generate the binding from.
// Deprecated: Use FluidResolverMetaData.ABI instead.
var FluidResolverABI = FluidResolverMetaData.ABI

// FluidResolver is an auto generated Go binding around an Ethereum contract.
type FluidResolver struct {
	FluidResolverCaller     // Read-only binding to the contract
	FluidResolverTransactor // Write-only binding to the contract
	FluidResolverFilterer   // Log filterer for contract events
}

// FluidResolverCaller is an auto generated read-only Go binding around an Ethereum contract.
type FluidResolverCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FluidResolverTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FluidResolverTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FluidResolverFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FluidResolverFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FluidResolverSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FluidResolverSession struct {
	Contract     *FluidResolver    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FluidResolverCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FluidResolverCallerSession struct {
	Contract *FluidResolverCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// FluidResolverTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FluidResolverTransactorSession struct {
	Contract     *FluidResolverTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// FluidResolverRaw is an auto generated low-level Go binding around an Ethereum contract.
type FluidResolverRaw struct {
	Contract *FluidResolver // Generic contract binding to access the raw methods on
}

// FluidResolverCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FluidResolverCallerRaw struct {
	Contract *FluidResolverCaller // Generic read-only contract binding to access the raw methods on
}

// FluidResolverTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FluidResolverTransactorRaw struct {
	Contract *FluidResolverTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFluidResolver creates a new instance of FluidResolver, bound to a specific deployed contract.
func NewFluidResolver(address common.Address, backend bind.ContractBackend) (*FluidResolver, error) {
	contract, err := bindFluidResolver(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FluidResolver{FluidResolverCaller: FluidResolverCaller{contract: contract}, FluidResolverTransactor: FluidResolverTransactor{contract: contract}, FluidResolverFilterer: FluidResolverFilterer{contract: contract}}, nil
}

// NewFluidResolverCaller creates a new read-only instance of FluidResolver, bound to a specific deployed contract.
func NewFluidResolverCaller(address common.Address, caller bind.ContractCaller) (*FluidResolverCaller, error) {
	contract, err := bindFluidResolver(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FluidResolverCaller{contract: contract}, nil
}

// NewFluidResolverTransactor creates a new write-only instance of FluidResolver, bound to a specific deployed contract.
func NewFluidResolverTransactor(address common.Address, transactor bind.ContractTransactor) (*FluidResolverTransactor, error) {
	contract, err := bindFluidResolver(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FluidResolverTransactor{contract: contract}, nil
}

// NewFluidResolverFilterer creates a new log filterer instance of FluidResolver, bound to a specific deployed contract.
func NewFluidResolverFilterer(address common.Address, filterer bind.ContractFilterer) (*FluidResolverFilterer, error) {
	contract, err := bindFluidResolver(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FluidResolverFilterer{contract: contract}, nil
}

// bindFluidResolver binds a generic wrapper to an already deployed contract.
func bindFluidResolver(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FluidResolverMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FluidResolver *FluidResolverRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FluidResolver.Contract.FluidResolverCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FluidResolver *FluidResolverRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidResolver.Contract.FluidResolverTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FluidResolver *FluidResolverRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FluidResolver.Contract.FluidResolverTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FluidResolver *FluidResolverCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FluidResolver.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FluidResolver *FluidResolverTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidResolver.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FluidResolver *FluidResolverTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FluidResolver.Contract.contract.Transact(opts, method, params...)
}

// FACTORY is a free data retrieval call binding the contract method 0x2dd31000.
//
// Solidity: function FACTORY() view returns(address)
func (_FluidResolver *FluidResolverCaller) FACTORY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "FACTORY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FACTORY is a free data retrieval call binding the contract method 0x2dd31000.
//
// Solidity: function FACTORY() view returns(address)
func (_FluidResolver *FluidResolverSession) FACTORY() (common.Address, error) {
	return _FluidResolver.Contract.FACTORY(&_FluidResolver.CallOpts)
}

// FACTORY is a free data retrieval call binding the contract method 0x2dd31000.
//
// Solidity: function FACTORY() view returns(address)
func (_FluidResolver *FluidResolverCallerSession) FACTORY() (common.Address, error) {
	return _FluidResolver.Contract.FACTORY(&_FluidResolver.CallOpts)
}

// LIQUIDITY is a free data retrieval call binding the contract method 0x2861c7d1.
//
// Solidity: function LIQUIDITY() view returns(address)
func (_FluidResolver *FluidResolverCaller) LIQUIDITY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "LIQUIDITY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LIQUIDITY is a free data retrieval call binding the contract method 0x2861c7d1.
//
// Solidity: function LIQUIDITY() view returns(address)
func (_FluidResolver *FluidResolverSession) LIQUIDITY() (common.Address, error) {
	return _FluidResolver.Contract.LIQUIDITY(&_FluidResolver.CallOpts)
}

// LIQUIDITY is a free data retrieval call binding the contract method 0x2861c7d1.
//
// Solidity: function LIQUIDITY() view returns(address)
func (_FluidResolver *FluidResolverCallerSession) LIQUIDITY() (common.Address, error) {
	return _FluidResolver.Contract.LIQUIDITY(&_FluidResolver.CallOpts)
}

// LIQUIDITYRESOLVER is a free data retrieval call binding the contract method 0x6902f79f.
//
// Solidity: function LIQUIDITY_RESOLVER() view returns(address)
func (_FluidResolver *FluidResolverCaller) LIQUIDITYRESOLVER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "LIQUIDITY_RESOLVER")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LIQUIDITYRESOLVER is a free data retrieval call binding the contract method 0x6902f79f.
//
// Solidity: function LIQUIDITY_RESOLVER() view returns(address)
func (_FluidResolver *FluidResolverSession) LIQUIDITYRESOLVER() (common.Address, error) {
	return _FluidResolver.Contract.LIQUIDITYRESOLVER(&_FluidResolver.CallOpts)
}

// LIQUIDITYRESOLVER is a free data retrieval call binding the contract method 0x6902f79f.
//
// Solidity: function LIQUIDITY_RESOLVER() view returns(address)
func (_FluidResolver *FluidResolverCallerSession) LIQUIDITYRESOLVER() (common.Address, error) {
	return _FluidResolver.Contract.LIQUIDITYRESOLVER(&_FluidResolver.CallOpts)
}

// GetAllPoolAddresses is a free data retrieval call binding the contract method 0xc56f1b44.
//
// Solidity: function getAllPoolAddresses() view returns(address[] pools_)
func (_FluidResolver *FluidResolverCaller) GetAllPoolAddresses(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getAllPoolAddresses")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAllPoolAddresses is a free data retrieval call binding the contract method 0xc56f1b44.
//
// Solidity: function getAllPoolAddresses() view returns(address[] pools_)
func (_FluidResolver *FluidResolverSession) GetAllPoolAddresses() ([]common.Address, error) {
	return _FluidResolver.Contract.GetAllPoolAddresses(&_FluidResolver.CallOpts)
}

// GetAllPoolAddresses is a free data retrieval call binding the contract method 0xc56f1b44.
//
// Solidity: function getAllPoolAddresses() view returns(address[] pools_)
func (_FluidResolver *FluidResolverCallerSession) GetAllPoolAddresses() ([]common.Address, error) {
	return _FluidResolver.Contract.GetAllPoolAddresses(&_FluidResolver.CallOpts)
}

// GetAllPools is a free data retrieval call binding the contract method 0xd88ff1f4.
//
// Solidity: function getAllPools() view returns((address,address,address,uint256)[] pools_)
func (_FluidResolver *FluidResolverCaller) GetAllPools(opts *bind.CallOpts) ([]StructsPool, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getAllPools")

	if err != nil {
		return *new([]StructsPool), err
	}

	out0 := *abi.ConvertType(out[0], new([]StructsPool)).(*[]StructsPool)

	return out0, err

}

// GetAllPools is a free data retrieval call binding the contract method 0xd88ff1f4.
//
// Solidity: function getAllPools() view returns((address,address,address,uint256)[] pools_)
func (_FluidResolver *FluidResolverSession) GetAllPools() ([]StructsPool, error) {
	return _FluidResolver.Contract.GetAllPools(&_FluidResolver.CallOpts)
}

// GetAllPools is a free data retrieval call binding the contract method 0xd88ff1f4.
//
// Solidity: function getAllPools() view returns((address,address,address,uint256)[] pools_)
func (_FluidResolver *FluidResolverCallerSession) GetAllPools() ([]StructsPool, error) {
	return _FluidResolver.Contract.GetAllPools(&_FluidResolver.CallOpts)
}

// GetDexLimits is a free data retrieval call binding the contract method 0x180f4c65.
//
// Solidity: function getDexLimits(address dex_) view returns(((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)) limits_)
func (_FluidResolver *FluidResolverCaller) GetDexLimits(opts *bind.CallOpts, dex_ common.Address) (StructsDexLimits, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getDexLimits", dex_)

	if err != nil {
		return *new(StructsDexLimits), err
	}

	out0 := *abi.ConvertType(out[0], new(StructsDexLimits)).(*StructsDexLimits)

	return out0, err

}

// GetDexLimits is a free data retrieval call binding the contract method 0x180f4c65.
//
// Solidity: function getDexLimits(address dex_) view returns(((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)) limits_)
func (_FluidResolver *FluidResolverSession) GetDexLimits(dex_ common.Address) (StructsDexLimits, error) {
	return _FluidResolver.Contract.GetDexLimits(&_FluidResolver.CallOpts, dex_)
}

// GetDexLimits is a free data retrieval call binding the contract method 0x180f4c65.
//
// Solidity: function getDexLimits(address dex_) view returns(((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)) limits_)
func (_FluidResolver *FluidResolverCallerSession) GetDexLimits(dex_ common.Address) (StructsDexLimits, error) {
	return _FluidResolver.Contract.GetDexLimits(&_FluidResolver.CallOpts, dex_)
}

// GetPool is a free data retrieval call binding the contract method 0x068bcd8d.
//
// Solidity: function getPool(uint256 poolId_) view returns((address,address,address,uint256) pool_)
func (_FluidResolver *FluidResolverCaller) GetPool(opts *bind.CallOpts, poolId_ *big.Int) (StructsPool, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getPool", poolId_)

	if err != nil {
		return *new(StructsPool), err
	}

	out0 := *abi.ConvertType(out[0], new(StructsPool)).(*StructsPool)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x068bcd8d.
//
// Solidity: function getPool(uint256 poolId_) view returns((address,address,address,uint256) pool_)
func (_FluidResolver *FluidResolverSession) GetPool(poolId_ *big.Int) (StructsPool, error) {
	return _FluidResolver.Contract.GetPool(&_FluidResolver.CallOpts, poolId_)
}

// GetPool is a free data retrieval call binding the contract method 0x068bcd8d.
//
// Solidity: function getPool(uint256 poolId_) view returns((address,address,address,uint256) pool_)
func (_FluidResolver *FluidResolverCallerSession) GetPool(poolId_ *big.Int) (StructsPool, error) {
	return _FluidResolver.Contract.GetPool(&_FluidResolver.CallOpts, poolId_)
}

// GetPoolAddress is a free data retrieval call binding the contract method 0x00a5ae21.
//
// Solidity: function getPoolAddress(uint256 poolId_) view returns(address pool_)
func (_FluidResolver *FluidResolverCaller) GetPoolAddress(opts *bind.CallOpts, poolId_ *big.Int) (common.Address, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getPoolAddress", poolId_)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPoolAddress is a free data retrieval call binding the contract method 0x00a5ae21.
//
// Solidity: function getPoolAddress(uint256 poolId_) view returns(address pool_)
func (_FluidResolver *FluidResolverSession) GetPoolAddress(poolId_ *big.Int) (common.Address, error) {
	return _FluidResolver.Contract.GetPoolAddress(&_FluidResolver.CallOpts, poolId_)
}

// GetPoolAddress is a free data retrieval call binding the contract method 0x00a5ae21.
//
// Solidity: function getPoolAddress(uint256 poolId_) view returns(address pool_)
func (_FluidResolver *FluidResolverCallerSession) GetPoolAddress(poolId_ *big.Int) (common.Address, error) {
	return _FluidResolver.Contract.GetPoolAddress(&_FluidResolver.CallOpts, poolId_)
}

// GetPoolConstantsView is a free data retrieval call binding the contract method 0x3973a11b.
//
// Solidity: function getPoolConstantsView(address pool_) view returns((uint256,address,address,(address,address,address,address,address),address,address,address,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256) constantsView_)
func (_FluidResolver *FluidResolverCaller) GetPoolConstantsView(opts *bind.CallOpts, pool_ common.Address) (IFluidDexT1ConstantViews, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getPoolConstantsView", pool_)

	if err != nil {
		return *new(IFluidDexT1ConstantViews), err
	}

	out0 := *abi.ConvertType(out[0], new(IFluidDexT1ConstantViews)).(*IFluidDexT1ConstantViews)

	return out0, err

}

// GetPoolConstantsView is a free data retrieval call binding the contract method 0x3973a11b.
//
// Solidity: function getPoolConstantsView(address pool_) view returns((uint256,address,address,(address,address,address,address,address),address,address,address,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256) constantsView_)
func (_FluidResolver *FluidResolverSession) GetPoolConstantsView(pool_ common.Address) (IFluidDexT1ConstantViews, error) {
	return _FluidResolver.Contract.GetPoolConstantsView(&_FluidResolver.CallOpts, pool_)
}

// GetPoolConstantsView is a free data retrieval call binding the contract method 0x3973a11b.
//
// Solidity: function getPoolConstantsView(address pool_) view returns((uint256,address,address,(address,address,address,address,address),address,address,address,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256) constantsView_)
func (_FluidResolver *FluidResolverCallerSession) GetPoolConstantsView(pool_ common.Address) (IFluidDexT1ConstantViews, error) {
	return _FluidResolver.Contract.GetPoolConstantsView(&_FluidResolver.CallOpts, pool_)
}

// GetPoolConstantsView2 is a free data retrieval call binding the contract method 0x3ec841e4.
//
// Solidity: function getPoolConstantsView2(address pool_) view returns((uint256,uint256,uint256,uint256) constantsView2_)
func (_FluidResolver *FluidResolverCaller) GetPoolConstantsView2(opts *bind.CallOpts, pool_ common.Address) (IFluidDexT1ConstantViews2, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getPoolConstantsView2", pool_)

	if err != nil {
		return *new(IFluidDexT1ConstantViews2), err
	}

	out0 := *abi.ConvertType(out[0], new(IFluidDexT1ConstantViews2)).(*IFluidDexT1ConstantViews2)

	return out0, err

}

// GetPoolConstantsView2 is a free data retrieval call binding the contract method 0x3ec841e4.
//
// Solidity: function getPoolConstantsView2(address pool_) view returns((uint256,uint256,uint256,uint256) constantsView2_)
func (_FluidResolver *FluidResolverSession) GetPoolConstantsView2(pool_ common.Address) (IFluidDexT1ConstantViews2, error) {
	return _FluidResolver.Contract.GetPoolConstantsView2(&_FluidResolver.CallOpts, pool_)
}

// GetPoolConstantsView2 is a free data retrieval call binding the contract method 0x3ec841e4.
//
// Solidity: function getPoolConstantsView2(address pool_) view returns((uint256,uint256,uint256,uint256) constantsView2_)
func (_FluidResolver *FluidResolverCallerSession) GetPoolConstantsView2(pool_ common.Address) (IFluidDexT1ConstantViews2, error) {
	return _FluidResolver.Contract.GetPoolConstantsView2(&_FluidResolver.CallOpts, pool_)
}

// GetPoolFee is a free data retrieval call binding the contract method 0x42fcc6fb.
//
// Solidity: function getPoolFee(address pool_) view returns(uint256 fee_)
func (_FluidResolver *FluidResolverCaller) GetPoolFee(opts *bind.CallOpts, pool_ common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getPoolFee", pool_)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolFee is a free data retrieval call binding the contract method 0x42fcc6fb.
//
// Solidity: function getPoolFee(address pool_) view returns(uint256 fee_)
func (_FluidResolver *FluidResolverSession) GetPoolFee(pool_ common.Address) (*big.Int, error) {
	return _FluidResolver.Contract.GetPoolFee(&_FluidResolver.CallOpts, pool_)
}

// GetPoolFee is a free data retrieval call binding the contract method 0x42fcc6fb.
//
// Solidity: function getPoolFee(address pool_) view returns(uint256 fee_)
func (_FluidResolver *FluidResolverCallerSession) GetPoolFee(pool_ common.Address) (*big.Int, error) {
	return _FluidResolver.Contract.GetPoolFee(&_FluidResolver.CallOpts, pool_)
}

// GetPoolTokens is a free data retrieval call binding the contract method 0xca4f2803.
//
// Solidity: function getPoolTokens(address pool_) view returns(address token0_, address token1_)
func (_FluidResolver *FluidResolverCaller) GetPoolTokens(opts *bind.CallOpts, pool_ common.Address) (struct {
	Token0 common.Address
	Token1 common.Address
}, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getPoolTokens", pool_)

	outstruct := new(struct {
		Token0 common.Address
		Token1 common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Token0 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Token1 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// GetPoolTokens is a free data retrieval call binding the contract method 0xca4f2803.
//
// Solidity: function getPoolTokens(address pool_) view returns(address token0_, address token1_)
func (_FluidResolver *FluidResolverSession) GetPoolTokens(pool_ common.Address) (struct {
	Token0 common.Address
	Token1 common.Address
}, error) {
	return _FluidResolver.Contract.GetPoolTokens(&_FluidResolver.CallOpts, pool_)
}

// GetPoolTokens is a free data retrieval call binding the contract method 0xca4f2803.
//
// Solidity: function getPoolTokens(address pool_) view returns(address token0_, address token1_)
func (_FluidResolver *FluidResolverCallerSession) GetPoolTokens(pool_ common.Address) (struct {
	Token0 common.Address
	Token1 common.Address
}, error) {
	return _FluidResolver.Contract.GetPoolTokens(&_FluidResolver.CallOpts, pool_)
}

// GetTotalPools is a free data retrieval call binding the contract method 0xd3ffe67a.
//
// Solidity: function getTotalPools() view returns(uint256)
func (_FluidResolver *FluidResolverCaller) GetTotalPools(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FluidResolver.contract.Call(opts, &out, "getTotalPools")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalPools is a free data retrieval call binding the contract method 0xd3ffe67a.
//
// Solidity: function getTotalPools() view returns(uint256)
func (_FluidResolver *FluidResolverSession) GetTotalPools() (*big.Int, error) {
	return _FluidResolver.Contract.GetTotalPools(&_FluidResolver.CallOpts)
}

// GetTotalPools is a free data retrieval call binding the contract method 0xd3ffe67a.
//
// Solidity: function getTotalPools() view returns(uint256)
func (_FluidResolver *FluidResolverCallerSession) GetTotalPools() (*big.Int, error) {
	return _FluidResolver.Contract.GetTotalPools(&_FluidResolver.CallOpts)
}

// EstimateSwapIn is a paid mutator transaction binding the contract method 0xbb39e3a1.
//
// Solidity: function estimateSwapIn(address dex_, bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_) payable returns(uint256 amountOut_)
func (_FluidResolver *FluidResolverTransactor) EstimateSwapIn(opts *bind.TransactOpts, dex_ common.Address, swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "estimateSwapIn", dex_, swap0to1_, amountIn_, amountOutMin_)
}

// EstimateSwapIn is a paid mutator transaction binding the contract method 0xbb39e3a1.
//
// Solidity: function estimateSwapIn(address dex_, bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_) payable returns(uint256 amountOut_)
func (_FluidResolver *FluidResolverSession) EstimateSwapIn(dex_ common.Address, swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int) (*types.Transaction, error) {
	return _FluidResolver.Contract.EstimateSwapIn(&_FluidResolver.TransactOpts, dex_, swap0to1_, amountIn_, amountOutMin_)
}

// EstimateSwapIn is a paid mutator transaction binding the contract method 0xbb39e3a1.
//
// Solidity: function estimateSwapIn(address dex_, bool swap0to1_, uint256 amountIn_, uint256 amountOutMin_) payable returns(uint256 amountOut_)
func (_FluidResolver *FluidResolverTransactorSession) EstimateSwapIn(dex_ common.Address, swap0to1_ bool, amountIn_ *big.Int, amountOutMin_ *big.Int) (*types.Transaction, error) {
	return _FluidResolver.Contract.EstimateSwapIn(&_FluidResolver.TransactOpts, dex_, swap0to1_, amountIn_, amountOutMin_)
}

// EstimateSwapOut is a paid mutator transaction binding the contract method 0x42571137.
//
// Solidity: function estimateSwapOut(address dex_, bool swap0to1_, uint256 amountOut_, uint256 amountInMax_) payable returns(uint256 amountIn_)
func (_FluidResolver *FluidResolverTransactor) EstimateSwapOut(opts *bind.TransactOpts, dex_ common.Address, swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "estimateSwapOut", dex_, swap0to1_, amountOut_, amountInMax_)
}

// EstimateSwapOut is a paid mutator transaction binding the contract method 0x42571137.
//
// Solidity: function estimateSwapOut(address dex_, bool swap0to1_, uint256 amountOut_, uint256 amountInMax_) payable returns(uint256 amountIn_)
func (_FluidResolver *FluidResolverSession) EstimateSwapOut(dex_ common.Address, swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int) (*types.Transaction, error) {
	return _FluidResolver.Contract.EstimateSwapOut(&_FluidResolver.TransactOpts, dex_, swap0to1_, amountOut_, amountInMax_)
}

// EstimateSwapOut is a paid mutator transaction binding the contract method 0x42571137.
//
// Solidity: function estimateSwapOut(address dex_, bool swap0to1_, uint256 amountOut_, uint256 amountInMax_) payable returns(uint256 amountIn_)
func (_FluidResolver *FluidResolverTransactorSession) EstimateSwapOut(dex_ common.Address, swap0to1_ bool, amountOut_ *big.Int, amountInMax_ *big.Int) (*types.Transaction, error) {
	return _FluidResolver.Contract.EstimateSwapOut(&_FluidResolver.TransactOpts, dex_, swap0to1_, amountOut_, amountInMax_)
}

// GetAllPoolsReserves is a paid mutator transaction binding the contract method 0x6e38c023.
//
// Solidity: function getAllPoolsReserves() returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactor) GetAllPoolsReserves(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getAllPoolsReserves")
}

// GetAllPoolsReserves is a paid mutator transaction binding the contract method 0x6e38c023.
//
// Solidity: function getAllPoolsReserves() returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverSession) GetAllPoolsReserves() (*types.Transaction, error) {
	return _FluidResolver.Contract.GetAllPoolsReserves(&_FluidResolver.TransactOpts)
}

// GetAllPoolsReserves is a paid mutator transaction binding the contract method 0x6e38c023.
//
// Solidity: function getAllPoolsReserves() returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetAllPoolsReserves() (*types.Transaction, error) {
	return _FluidResolver.Contract.GetAllPoolsReserves(&_FluidResolver.TransactOpts)
}

// GetAllPoolsReservesAdjusted is a paid mutator transaction binding the contract method 0x333d01a9.
//
// Solidity: function getAllPoolsReservesAdjusted() returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactor) GetAllPoolsReservesAdjusted(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getAllPoolsReservesAdjusted")
}

// GetAllPoolsReservesAdjusted is a paid mutator transaction binding the contract method 0x333d01a9.
//
// Solidity: function getAllPoolsReservesAdjusted() returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverSession) GetAllPoolsReservesAdjusted() (*types.Transaction, error) {
	return _FluidResolver.Contract.GetAllPoolsReservesAdjusted(&_FluidResolver.TransactOpts)
}

// GetAllPoolsReservesAdjusted is a paid mutator transaction binding the contract method 0x333d01a9.
//
// Solidity: function getAllPoolsReservesAdjusted() returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetAllPoolsReservesAdjusted() (*types.Transaction, error) {
	return _FluidResolver.Contract.GetAllPoolsReservesAdjusted(&_FluidResolver.TransactOpts)
}

// GetDexCollateralReserves is a paid mutator transaction binding the contract method 0x957755e6.
//
// Solidity: function getDexCollateralReserves(address dex_) returns((uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactor) GetDexCollateralReserves(opts *bind.TransactOpts, dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getDexCollateralReserves", dex_)
}

// GetDexCollateralReserves is a paid mutator transaction binding the contract method 0x957755e6.
//
// Solidity: function getDexCollateralReserves(address dex_) returns((uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverSession) GetDexCollateralReserves(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexCollateralReserves(&_FluidResolver.TransactOpts, dex_)
}

// GetDexCollateralReserves is a paid mutator transaction binding the contract method 0x957755e6.
//
// Solidity: function getDexCollateralReserves(address dex_) returns((uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetDexCollateralReserves(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexCollateralReserves(&_FluidResolver.TransactOpts, dex_)
}

// GetDexCollateralReservesAdjusted is a paid mutator transaction binding the contract method 0xc0eec0e8.
//
// Solidity: function getDexCollateralReservesAdjusted(address dex_) returns((uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactor) GetDexCollateralReservesAdjusted(opts *bind.TransactOpts, dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getDexCollateralReservesAdjusted", dex_)
}

// GetDexCollateralReservesAdjusted is a paid mutator transaction binding the contract method 0xc0eec0e8.
//
// Solidity: function getDexCollateralReservesAdjusted(address dex_) returns((uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverSession) GetDexCollateralReservesAdjusted(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexCollateralReservesAdjusted(&_FluidResolver.TransactOpts, dex_)
}

// GetDexCollateralReservesAdjusted is a paid mutator transaction binding the contract method 0xc0eec0e8.
//
// Solidity: function getDexCollateralReservesAdjusted(address dex_) returns((uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetDexCollateralReservesAdjusted(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexCollateralReservesAdjusted(&_FluidResolver.TransactOpts, dex_)
}

// GetDexDebtReserves is a paid mutator transaction binding the contract method 0x55181f11.
//
// Solidity: function getDexDebtReserves(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactor) GetDexDebtReserves(opts *bind.TransactOpts, dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getDexDebtReserves", dex_)
}

// GetDexDebtReserves is a paid mutator transaction binding the contract method 0x55181f11.
//
// Solidity: function getDexDebtReserves(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverSession) GetDexDebtReserves(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexDebtReserves(&_FluidResolver.TransactOpts, dex_)
}

// GetDexDebtReserves is a paid mutator transaction binding the contract method 0x55181f11.
//
// Solidity: function getDexDebtReserves(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetDexDebtReserves(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexDebtReserves(&_FluidResolver.TransactOpts, dex_)
}

// GetDexDebtReservesAdjusted is a paid mutator transaction binding the contract method 0xdde04706.
//
// Solidity: function getDexDebtReservesAdjusted(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactor) GetDexDebtReservesAdjusted(opts *bind.TransactOpts, dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getDexDebtReservesAdjusted", dex_)
}

// GetDexDebtReservesAdjusted is a paid mutator transaction binding the contract method 0xdde04706.
//
// Solidity: function getDexDebtReservesAdjusted(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverSession) GetDexDebtReservesAdjusted(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexDebtReservesAdjusted(&_FluidResolver.TransactOpts, dex_)
}

// GetDexDebtReservesAdjusted is a paid mutator transaction binding the contract method 0xdde04706.
//
// Solidity: function getDexDebtReservesAdjusted(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256) reserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetDexDebtReservesAdjusted(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexDebtReservesAdjusted(&_FluidResolver.TransactOpts, dex_)
}

// GetDexPricesAndExchangePrices is a paid mutator transaction binding the contract method 0x015f6cfa.
//
// Solidity: function getDexPricesAndExchangePrices(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) pex_)
func (_FluidResolver *FluidResolverTransactor) GetDexPricesAndExchangePrices(opts *bind.TransactOpts, dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getDexPricesAndExchangePrices", dex_)
}

// GetDexPricesAndExchangePrices is a paid mutator transaction binding the contract method 0x015f6cfa.
//
// Solidity: function getDexPricesAndExchangePrices(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) pex_)
func (_FluidResolver *FluidResolverSession) GetDexPricesAndExchangePrices(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexPricesAndExchangePrices(&_FluidResolver.TransactOpts, dex_)
}

// GetDexPricesAndExchangePrices is a paid mutator transaction binding the contract method 0x015f6cfa.
//
// Solidity: function getDexPricesAndExchangePrices(address dex_) returns((uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) pex_)
func (_FluidResolver *FluidResolverTransactorSession) GetDexPricesAndExchangePrices(dex_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetDexPricesAndExchangePrices(&_FluidResolver.TransactOpts, dex_)
}

// GetPoolReserves is a paid mutator transaction binding the contract method 0x4bee9395.
//
// Solidity: function getPoolReserves(address pool_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256))) poolReserves_)
func (_FluidResolver *FluidResolverTransactor) GetPoolReserves(opts *bind.TransactOpts, pool_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getPoolReserves", pool_)
}

// GetPoolReserves is a paid mutator transaction binding the contract method 0x4bee9395.
//
// Solidity: function getPoolReserves(address pool_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256))) poolReserves_)
func (_FluidResolver *FluidResolverSession) GetPoolReserves(pool_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolReserves(&_FluidResolver.TransactOpts, pool_)
}

// GetPoolReserves is a paid mutator transaction binding the contract method 0x4bee9395.
//
// Solidity: function getPoolReserves(address pool_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256))) poolReserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetPoolReserves(pool_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolReserves(&_FluidResolver.TransactOpts, pool_)
}

// GetPoolReservesAdjusted is a paid mutator transaction binding the contract method 0xbd964d38.
//
// Solidity: function getPoolReservesAdjusted(address pool_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256))) poolReserves_)
func (_FluidResolver *FluidResolverTransactor) GetPoolReservesAdjusted(opts *bind.TransactOpts, pool_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getPoolReservesAdjusted", pool_)
}

// GetPoolReservesAdjusted is a paid mutator transaction binding the contract method 0xbd964d38.
//
// Solidity: function getPoolReservesAdjusted(address pool_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256))) poolReserves_)
func (_FluidResolver *FluidResolverSession) GetPoolReservesAdjusted(pool_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolReservesAdjusted(&_FluidResolver.TransactOpts, pool_)
}

// GetPoolReservesAdjusted is a paid mutator transaction binding the contract method 0xbd964d38.
//
// Solidity: function getPoolReservesAdjusted(address pool_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256))) poolReserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetPoolReservesAdjusted(pool_ common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolReservesAdjusted(&_FluidResolver.TransactOpts, pool_)
}

// GetPoolsReserves is a paid mutator transaction binding the contract method 0xa5973763.
//
// Solidity: function getPoolsReserves(address[] pools_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactor) GetPoolsReserves(opts *bind.TransactOpts, pools_ []common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getPoolsReserves", pools_)
}

// GetPoolsReserves is a paid mutator transaction binding the contract method 0xa5973763.
//
// Solidity: function getPoolsReserves(address[] pools_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverSession) GetPoolsReserves(pools_ []common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolsReserves(&_FluidResolver.TransactOpts, pools_)
}

// GetPoolsReserves is a paid mutator transaction binding the contract method 0xa5973763.
//
// Solidity: function getPoolsReserves(address[] pools_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetPoolsReserves(pools_ []common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolsReserves(&_FluidResolver.TransactOpts, pools_)
}

// GetPoolsReservesAdjusted is a paid mutator transaction binding the contract method 0xfccca03c.
//
// Solidity: function getPoolsReservesAdjusted(address[] pools_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactor) GetPoolsReservesAdjusted(opts *bind.TransactOpts, pools_ []common.Address) (*types.Transaction, error) {
	return _FluidResolver.contract.Transact(opts, "getPoolsReservesAdjusted", pools_)
}

// GetPoolsReservesAdjusted is a paid mutator transaction binding the contract method 0xfccca03c.
//
// Solidity: function getPoolsReservesAdjusted(address[] pools_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverSession) GetPoolsReservesAdjusted(pools_ []common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolsReservesAdjusted(&_FluidResolver.TransactOpts, pools_)
}

// GetPoolsReservesAdjusted is a paid mutator transaction binding the contract method 0xfccca03c.
//
// Solidity: function getPoolsReservesAdjusted(address[] pools_) returns((address,address,address,uint256,uint256,(uint256,uint256,uint256,uint256),(uint256,uint256,uint256,uint256,uint256,uint256),((uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256),(uint256,uint256,uint256)))[] poolsReserves_)
func (_FluidResolver *FluidResolverTransactorSession) GetPoolsReservesAdjusted(pools_ []common.Address) (*types.Transaction, error) {
	return _FluidResolver.Contract.GetPoolsReservesAdjusted(&_FluidResolver.TransactOpts, pools_)
}
