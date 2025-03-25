package ambient

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
)

func (c *curve) assimilateLiquidity(feesPaid *big.Int, inBase bool) {
	liquidity := c.activeLiquidity()
	if liquidity.Cmp(constants.BigZero) == 0 {
		return
	}
	feesInBase := !inBase
	feesToLiq := shaveForPrecision(liquidity, c.PriceRoot, feesPaid, feesInBase)
	inflator := calcLiquidityInflator(liquidity, c.PriceRoot, feesToLiq, feesInBase)
	if inflator > 0 {
		c.stepToLiquidity(inflator, feesInBase)
	}
}

func calcLiquidityInflator(liq *big.Int, price *big.Int, feesPaid *big.Int, inBaseQty bool) uint64 {
	reserve := reserveAtPrice(liq, price, inBaseQty)
	return calcReserveInflator(reserve, feesPaid)
}

func calcReserveInflator(reserve *big.Int, feesPaid *big.Int) uint64 {
	if reserve.Cmp(constants.BigZero) == 0 || feesPaid.Cmp(reserve) > 0 {
		return 0
	}

	nextReserve := new(big.Int).Add(reserve, feesPaid)
	inflatorRoot := compoundDivide(nextReserve, reserve)

	inflator := approxSqrtCompound(inflatorRoot)
	solidity.Require(inflator < fixedPointQ48.Uint64())
	return inflator
}

func shaveForPrecision(liq *big.Int, price *big.Int, feesPaid *big.Int, isFeesInBase bool) *big.Int {
	bufferTokens := new(big.Int).Mul(constants.BigTwo, priceToTokenPrecision(liq, price, isFeesInBase))
	if feesPaid.Cmp(bufferTokens) <= 0 {
		return new(big.Int)
	}
	return new(big.Int).Sub(feesPaid, bufferTokens)
}

func (c *curve) stepToLiquidity(inflator uint64, feesInBase bool) {
	c.PriceRoot = compoundPrice(c.PriceRoot, inflator, feesInBase)
	c.SeedDeflator = compoundStack(c.SeedDeflator, inflator)
	concRewards := compoundShrink(inflator, c.SeedDeflator)
	newAmbientSeeds := mulQ48(new(big.Int).Set(c.ConcLiq), big.NewInt(int64(concRewards)))
	c.ConcGrowth += roundDownConcRewards(concRewards, newAmbientSeeds)
	c.AmbientSeeds.Add(c.AmbientSeeds, newAmbientSeeds)
}

func roundDownConcRewards(concInflator uint64, newAmbientSeeds *big.Int) uint64 {
	if newAmbientSeeds.Cmp(constants.BigZero) == 0 {
		return 0
	}
	r := new(big.Int).Mul(big.NewInt(int64(concInflator)), newAmbientSeeds)
	return r.Div(r, new(big.Int).Add(newAmbientSeeds, constants.BigOne)).Uint64()
}
