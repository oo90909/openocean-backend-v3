package fluid

import (
	"math/big"
	"time"

	"backend.v3/abis/generated/fluid"
	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common"
)

var (
	MIN_SWAP_LIQUIDITY = big.NewInt(8500)
	TWO_DECIMALS       = big.NewInt(100)
	X96, _             = new(big.Int).SetString("79228162514264337593543950335", 0)
	X128, _            = new(big.Int).SetString("340282366920938463463374607431768211455", 0)
	SLOT               = common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000001")
)

type fluidDexState struct {
	DexReserves              DexReserves
	IsSwapAndArbitragePaused *big.Int `json:"swap"`
}

type DexReserves struct {
	Fee                *big.Int                            `json:"fee"`
	CenterPrice        *big.Int                            `json:"cp"`
	CollateralReserves fluid.IFluidDexT1CollateralReserves `json:"cr"`
	DebtReserves       fluid.IFluidDexT1DebtReserves       `json:"dr"`
	DexLimits          fluid.StructsDexLimits              `json:"dl"`
}

func (s *DexReserves) compute(swap0To1 bool, amountInAdjusted, syncTime *big.Int, toDecimals uint8) *big.Int {
	if (new(big.Int).Add(s.CollateralReserves.Token0RealReserves, s.DebtReserves.Token0RealReserves).Cmp(constants.BigZero) == 0) &&
		(new(big.Int).Add(s.CollateralReserves.Token1RealReserves, s.DebtReserves.Token1RealReserves).Cmp(constants.BigZero) == 0) {
		return constants.BigZero
	}
	amountOut := s.swapInAdjusted(
		swap0To1,
		amountInAdjusted,
		s.Fee,
		s.CenterPrice,
		syncTime,
		s.CollateralReserves,
		s.DebtReserves,
		toDecimals,
		s.DexLimits,
	)
	amountOut = amountOut.Mul(amountOut, constants.BigPows[toDecimals]).Div(amountOut, constants.BigPows[12])
	return amountOut
}

func (s *DexReserves) swapInAdjusted(
	swap0To1 bool,
	amountToSwap, fee, centerPrice, syncTime *big.Int,
	collateralReserves fluid.IFluidDexT1CollateralReserves,
	debtReserves fluid.IFluidDexT1DebtReserves,
	toDecimals uint8,
	currentLimits fluid.StructsDexLimits,
) (output *big.Int) {
	token0RealReserves := collateralReserves.Token0RealReserves
	token1RealReserves := collateralReserves.Token1RealReserves
	token0ImaginaryReserves := collateralReserves.Token0ImaginaryReserves
	token1ImaginaryReserves := collateralReserves.Token1ImaginaryReserves

	debtToken0RealReserves := debtReserves.Token0RealReserves
	debtToken1RealReserves := debtReserves.Token1RealReserves
	debtToken0ImaginaryReserves := debtReserves.Token0ImaginaryReserves
	debtToken1ImaginaryReserves := debtReserves.Token1ImaginaryReserves

	colPoolEnabled := false
	if (token0RealReserves.Sign() > 0) &&
		(token1RealReserves.Sign() > 0) &&
		(token0ImaginaryReserves.Sign() > 0) &&
		(token1ImaginaryReserves.Sign() > 0) {
		colPoolEnabled = true
	}
	debtPoolEnabled := false
	if (debtToken0RealReserves.Sign() > 0) &&
		(debtToken1RealReserves.Sign() > 0) &&
		(debtToken0ImaginaryReserves.Sign() > 0) &&
		(debtToken1ImaginaryReserves.Sign() > 0) {
		debtPoolEnabled = true
	}
	var colReserveIn, colReserveOut, debtReserveIn, debtReserveOut *big.Int
	var colIReserveIn, colIReserveOut, debtIReserveIn, debtIReserveOut *big.Int
	var borrowable, withdrawable *big.Int

	if swap0To1 {
		colReserveIn = token0RealReserves
		colReserveOut = token1RealReserves
		colIReserveIn = token0ImaginaryReserves
		colIReserveOut = token1ImaginaryReserves
		debtReserveIn = debtToken0RealReserves
		debtReserveOut = debtToken1RealReserves
		debtIReserveIn = debtToken0ImaginaryReserves
		debtIReserveOut = debtToken1ImaginaryReserves
		borrowable = getExpandedLimit(
			syncTime,
			currentLimits.BorrowableToken1,
		)
		withdrawable = getExpandedLimit(
			syncTime,
			currentLimits.WithdrawableToken1,
		)
	} else {
		colReserveIn = token1RealReserves
		colReserveOut = token0RealReserves
		colIReserveIn = token1ImaginaryReserves
		colIReserveOut = token0ImaginaryReserves
		debtReserveIn = debtToken1RealReserves
		debtReserveOut = debtToken0RealReserves
		debtIReserveIn = debtToken1ImaginaryReserves
		debtIReserveOut = debtToken0ImaginaryReserves
		borrowable = getExpandedLimit(
			syncTime,
			currentLimits.BorrowableToken0,
		)
		withdrawable = getExpandedLimit(
			syncTime,
			currentLimits.WithdrawableToken0,
		)
	}
	borrowable = new(big.Int).Div(new(big.Int).Mul(borrowable, constants.BigPows[12]), constants.BigPows[toDecimals])
	withdrawable = new(big.Int).Div(new(big.Int).Mul(withdrawable, constants.BigPows[12]), constants.BigPows[toDecimals])

	var a *big.Int
	if colPoolEnabled && debtPoolEnabled {
		a = swapRoutingIn(
			amountToSwap,
			colIReserveOut,
			colIReserveIn,
			debtIReserveOut,
			debtIReserveIn,
		)
	} else if debtPoolEnabled {
		a = constants.BigNegOne
	} else if colPoolEnabled {
		a = new(big.Int).Add(amountToSwap, constants.BigOne)
	} else {
		return constants.BigZero
	}
	amountOutCollateral := constants.BigZero
	amountOutDebt := constants.BigZero
	amountInCollateral := constants.BigZero
	amountInDebt := constants.BigZero
	if a.Sign() <= 0 {
		amountInDebt = amountToSwap

		amountOutDebt = getAmountOut(
			applyFeeForSell(amountToSwap, fee),
			debtIReserveIn,
			debtIReserveOut,
		)
	} else if a.Cmp(amountToSwap) >= 0 {
		amountInCollateral = amountToSwap
		amountOutCollateral = getAmountOut(
			applyFeeForSell(amountToSwap, fee),
			colIReserveIn,
			colIReserveOut,
		)
	} else {
		amountInCollateral = a
		amountOutCollateral = getAmountOut(
			applyFeeForSell(a, fee),
			colIReserveIn,
			colIReserveOut,
		)
		amountInDebt = new(big.Int).Sub(amountToSwap, a)
		amountOutDebt = getAmountOut(
			applyFeeForSell(amountInDebt, fee),
			debtIReserveIn,
			debtIReserveOut,
		)
	}
	if amountOutDebt.Cmp(debtReserveOut) > 0 || amountOutDebt.Cmp(borrowable) > 0 {
		return constants.BigZero
	}
	if amountOutCollateral.Cmp(colReserveOut) > 0 || amountOutCollateral.Cmp(withdrawable) > 0 {
		return constants.BigZero
	}
	if amountInCollateral.Sign() > 0 {
		var reservesRatioValid bool
		if swap0To1 {
			reservesRatioValid = verifyToken1Reserves(
				new(big.Int).Add(colReserveIn, amountInCollateral),
				new(big.Int).Sub(colReserveOut, amountOutCollateral),
				centerPrice,
			)
		} else {
			reservesRatioValid = verifyToken0Reserves(
				new(big.Int).Sub(colReserveOut, amountOutCollateral),
				new(big.Int).Add(colReserveIn, amountInCollateral),
				centerPrice,
			)
		}
		if !reservesRatioValid {
			return constants.BigZero
		}
	}
	if amountInDebt.Sign() > 0 {
		var reservesRatioValid bool
		if swap0To1 {
			reservesRatioValid = verifyToken1Reserves(
				new(big.Int).Add(debtReserveIn, amountInDebt),
				new(big.Int).Sub(debtReserveOut, amountOutDebt),
				centerPrice,
			)
		} else {
			reservesRatioValid = verifyToken0Reserves(
				new(big.Int).Sub(debtReserveOut, amountOutDebt),
				new(big.Int).Add(debtReserveIn, amountInDebt),
				centerPrice,
			)
		}
		if !reservesRatioValid {
			return constants.BigZero
		}
	}
	PRECISION := constants.BigPows[27]
	var oldPrice, newPrice *big.Int
	if amountInCollateral.Cmp(amountInDebt) > 0 {
		if swap0To1 {
			oldPrice = new(big.Int).Div(new(big.Int).Mul(colIReserveOut, PRECISION), colIReserveIn)
			ca := new(big.Int).Mul(new(big.Int).Sub(colIReserveOut, amountOutCollateral), PRECISION)
			newPrice = ca.Div(ca, new(big.Int).Add(colIReserveIn, amountInCollateral))
		} else {
			oldPrice = new(big.Int).Div(new(big.Int).Mul(colIReserveIn, PRECISION), colIReserveOut)
			ca := new(big.Int).Mul(new(big.Int).Add(colIReserveIn, amountInCollateral), PRECISION)
			newPrice = ca.Div(ca, new(big.Int).Sub(colIReserveOut, amountOutCollateral))
		}
	} else {
		if swap0To1 {
			oldPrice = new(big.Int).Div(new(big.Int).Mul(debtIReserveOut, PRECISION), debtIReserveIn)
			ca := new(big.Int).Mul(new(big.Int).Sub(debtIReserveOut, amountOutDebt), PRECISION)
			newPrice = ca.Div(ca, new(big.Int).Add(debtIReserveIn, amountInDebt))
		} else {
			oldPrice = new(big.Int).Div(new(big.Int).Mul(debtIReserveIn, PRECISION), debtIReserveOut)
			ca := new(big.Int).Mul(new(big.Int).Add(debtIReserveIn, amountInDebt), PRECISION)
			newPrice = ca.Div(ca, new(big.Int).Sub(debtIReserveOut, amountOutDebt))
		}
	}

	MAX_PRICE_DIFF := big.NewInt(5)
	var priceDiff *big.Int
	if oldPrice.Cmp(newPrice) > 0 {
		priceDiff = new(big.Int).Sub(oldPrice, newPrice)
	} else {
		priceDiff = new(big.Int).Sub(newPrice, oldPrice)
	}
	maxAllowedDiff := new(big.Int).Div(new(big.Int).Mul(oldPrice, MAX_PRICE_DIFF), big.NewInt(100))
	if priceDiff.Cmp(maxAllowedDiff) > 0 {
		return constants.BigZero
	}
	totalAmountOut := new(big.Int).Add(amountOutCollateral, amountOutDebt)
	return totalAmountOut
}

func getAmountOut(amountIn, iReserveIn, iReserveOut *big.Int) *big.Int {
	numerator := new(big.Int).Mul(amountIn, iReserveOut)
	denominator := new(big.Int).Add(iReserveIn, amountIn)
	return numerator.Div(numerator, denominator)
}

func swapRoutingIn(t, x, y, x2, y2 *big.Int) *big.Int {
	xyRoot := new(big.Int).Mul(x, y)
	xyRoot = xyRoot.Mul(xyRoot, constants.BigPows[18]).Sqrt(xyRoot) //sqart
	x2y2Root := new(big.Int).Mul(x2, y2)
	x2y2Root = x2y2Root.Mul(x2y2Root, constants.BigPows[18]).Sqrt(x2y2Root) //sqart

	numerator := new(big.Int).Mul(y2, xyRoot)
	y1 := new(big.Int).Mul(t, xyRoot)
	numerator = numerator.Add(numerator, y1).Sub(numerator, new(big.Int).Mul(y, x2y2Root))
	denominator := new(big.Int).Add(xyRoot, x2y2Root)
	return numerator.Div(numerator, denominator)
}

func getExpandedLimit(syncTime *big.Int, limit fluid.StructsTokenLimit) *big.Int {
	currentTime := big.NewInt(time.Now().Unix())
	elapsedTime := new(big.Int).Sub(currentTime, syncTime)
	if elapsedTime.Cmp(big.NewInt(10)) < 0 {
		return limit.Available
	}
	if elapsedTime.Cmp(limit.ExpandDuration) >= 0 {
		return limit.ExpandsTo
	}
	PRECISION := big.NewInt(1000000)
	ratio := new(big.Int).Div(new(big.Int).Mul(elapsedTime, PRECISION), limit.ExpandDuration)
	l := new(big.Int).Sub(limit.ExpandsTo, limit.Available)
	l = l.Mul(l, ratio).Div(l, PRECISION)
	l = l.Add(l, limit.Available)
	return l

}

func verifyToken0Reserves(token0Reserves, token1Reserves, price *big.Int) bool {
	t1 := new(big.Int).Mul(token1Reserves, constants.BigPows[27])
	t1 = t1.Div(t1, new(big.Int).Mul(price, MIN_SWAP_LIQUIDITY))
	if token0Reserves.Cmp(t1) >= 0 {
		return true
	} else {
		return false
	}
}

func applyFeeForSell(amount, fee *big.Int) *big.Int {
	a := new(big.Int).Sub(constants.BigPows[6], fee)
	a = a.Mul(a, amount)
	return a.Div(a, constants.BigPows[6])
}

func verifyToken1Reserves(token0Reserves, token1Reserves, price *big.Int) bool {
	t0 := new(big.Int).Mul(token0Reserves, price)
	t0 = t0.Div(t0, new(big.Int).Mul(constants.BigPows[27], MIN_SWAP_LIQUIDITY))
	if token1Reserves.Cmp(t0) >= 0 {
		return true
	} else {
		return false
	}
}

func fromFluidDexReserves(st *fluid.StructsPoolWithReserves) DexReserves {
	limits := st.Limits
	return DexReserves{
		Fee:         st.Fee,
		CenterPrice: st.CenterPrice,
		CollateralReserves: fluid.IFluidDexT1CollateralReserves{
			Token0RealReserves:      st.CollateralReserves.Token0RealReserves,
			Token1RealReserves:      st.CollateralReserves.Token1RealReserves,
			Token0ImaginaryReserves: st.CollateralReserves.Token0ImaginaryReserves,
			Token1ImaginaryReserves: st.CollateralReserves.Token1ImaginaryReserves,
		},
		DebtReserves: fluid.IFluidDexT1DebtReserves{
			Token0Debt:              st.DebtReserves.Token0Debt,
			Token1Debt:              st.DebtReserves.Token1Debt,
			Token0RealReserves:      st.DebtReserves.Token0RealReserves,
			Token1RealReserves:      st.DebtReserves.Token1RealReserves,
			Token0ImaginaryReserves: st.DebtReserves.Token0ImaginaryReserves,
			Token1ImaginaryReserves: st.DebtReserves.Token1ImaginaryReserves,
		},
		DexLimits: fluid.StructsDexLimits{
			WithdrawableToken0: fluid.StructsTokenLimit{
				Available:      limits.WithdrawableToken0.Available,
				ExpandsTo:      limits.WithdrawableToken0.ExpandsTo,
				ExpandDuration: limits.WithdrawableToken0.ExpandDuration,
			},
			WithdrawableToken1: fluid.StructsTokenLimit{
				Available:      limits.WithdrawableToken1.Available,
				ExpandsTo:      limits.WithdrawableToken1.ExpandsTo,
				ExpandDuration: limits.WithdrawableToken1.ExpandDuration,
			},
			BorrowableToken0: fluid.StructsTokenLimit{
				Available:      limits.BorrowableToken0.Available,
				ExpandsTo:      limits.BorrowableToken0.ExpandsTo,
				ExpandDuration: limits.BorrowableToken0.ExpandDuration,
			},
			BorrowableToken1: fluid.StructsTokenLimit{
				Available:      limits.BorrowableToken1.Available,
				ExpandsTo:      limits.BorrowableToken1.ExpandsTo,
				ExpandDuration: limits.BorrowableToken1.ExpandDuration,
			},
		},
	}
}
