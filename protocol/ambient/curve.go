package ambient

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/ethereum/go-ethereum/common/math"
)

type curve struct {
	PriceRoot    *big.Int `json:"pr"`
	AmbientSeeds *big.Int `json:"as"`
	ConcLiq      *big.Int `json:"cl"`
	SeedDeflator uint64   `json:"sd"`
	ConcGrowth   uint64   `json:"cg"`
}

func (c *curve) swapToLimit(accum *pairFlow, swap *swapDirective, p *swapPool, bumpTick Tick) {
	limitPrice := c.determineLimit(bumpTick, swap.limitPrice, swap.isBuy)
	startPrice := new(big.Int).Set(c.PriceRoot)
	paidBase, paidQuote, paidProto := c.bookExchangeFees(swap.qty, p, swap.inBaseQty, limitPrice)
	accum.accumSwap(swap.inBaseQty, paidBase, paidQuote, paidProto)
	paidBase, paidQuote, swap.qty = c.swapOverCurve(swap.inBaseQty, swap.isBuy, swap.qty, limitPrice)
	accum.accumSwap(swap.inBaseQty, paidBase, paidQuote, constants.BigZero)
	c.assertPriceDirection(swap.isBuy, startPrice)
}

func (c *curve) bookExchangeFees(
	swapQty *big.Int, p *swapPool, inBaseQty bool, limitPrice *big.Int,
) (*big.Int, *big.Int, *big.Int) {
	liqFees, exchFees := c.calcFeeOverSwap(swapQty, p.feeRate, p.protocolTake, inBaseQty, limitPrice)
	c.assimilateLiquidity(liqFees, inBaseQty)
	return assignFees(liqFees, exchFees, inBaseQty)
}

func (c curve) determineLimit(bumpTick Tick, limitPrice *big.Int, isBuy bool) *big.Int {
	bounded := c.boundLimit(bumpTick, limitPrice, isBuy)
	if bounded.Cmp(minSqrtRatio) < 0 {
		return new(big.Int).Set(minSqrtRatio)
	}
	if bounded.Cmp(maxSqrtRatio) >= 0 {
		return new(big.Int).Sub(maxSqrtRatio, constants.BigOne)
	}
	return bounded
}

func (c curve) boundLimit(bumpTick Tick, limitPrice *big.Int, isBuy bool) *big.Int {
	if bumpTick <= minTick || bumpTick >= maxTick {
		return limitPrice
	}
	if isBuy {
		bumpPrice, err := getSqrtRatioAtTick(bumpTick)
		if err != nil {
			panic(err)
		}
		return math.BigMin(bumpPrice.Sub(bumpPrice, constants.BigOne), limitPrice)
	}
	bumpPrice, err := getSqrtRatioAtTick(bumpTick)
	if err != nil {
		panic(err)
	}
	return math.BigMax(bumpPrice, limitPrice)
}

func (c curve) calcFeeOverSwap(
	swapQty *big.Int, feeRate uint16, protoTake uint8, inBaseQty bool, limitPrice *big.Int,
) (*big.Int, *big.Int) {
	flow := c.calcLimitCounter(swapQty, inBaseQty, limitPrice)
	return calcFeeOverFlow(flow, feeRate, protoTake)
}

func calcFeeOverFlow(flow *big.Int, feeRate uint16, protoProp uint8) (*big.Int, *big.Int) {
	totalFee := new(big.Int).Mul(flow, big.NewInt(int64(feeRate)))
	totalFee.Div(totalFee, big.NewInt(1_000_000))
	protoFee := new(big.Int).Mul(totalFee, big.NewInt(int64(protoProp)))
	protoFee = solidity.U128(protoFee.Div(protoFee, big.NewInt(256)))
	liqFee := new(big.Int).Sub(solidity.U128(totalFee), protoFee)
	return liqFee, protoFee
}

func (c curve) calcLimitCounter(swapQty *big.Int, inBaseQty bool, limitPrice *big.Int) *big.Int {
	isBuy := limitPrice.Cmp(c.PriceRoot) > 0
	flow := c.calcLimitFlow(swapQty, inBaseQty, limitPrice)
	return invertFlow(c.activeLiquidity(), c.PriceRoot, flow, isBuy, inBaseQty)
}

func invertFlow(liquidity *big.Int, price *big.Int, denowFlow *big.Int, isBuy bool, inBase bool) *big.Int {
	if liquidity.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}
	invertReserve := reserveAtPrice(liquidity, price, !inBase)
	initReserve := reserveAtPrice(liquidity, price, inBase)

	endReserve := new(big.Int)
	if isBuy == inBase {
		endReserve.Add(initReserve, denowFlow)
	} else {
		endReserve.Sub(initReserve, denowFlow)
	}
	if endReserve.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Set(solidity.MaxUint128)
	}

	endInvert := new(big.Int).Mul(liquidity, liquidity)
	endInvert.Div(endInvert, endReserve)
	return endInvert.Sub(endInvert, invertReserve).Abs(endInvert)
}

func (c curve) calcLimitFlow(swapQty *big.Int, inBaseQty bool, limitPrice *big.Int) *big.Int {
	var limitFlow *big.Int
	liquidity := c.activeLiquidity()
	if inBaseQty {
		limitFlow = deltaBase(liquidity, c.PriceRoot, limitPrice)
	} else {
		limitFlow = deltaQuote(liquidity, c.PriceRoot, limitPrice)
	}
	return math.BigMin(limitFlow, swapQty)
}

func (c curve) activeLiquidity() *big.Int {
	ambient := inflateLiquiditySeed(c.AmbientSeeds, c.SeedDeflator)
	return addLiquidity(ambient, c.ConcLiq)
}

func reserveAtPrice(liquidity *big.Int, price *big.Int, inBase bool) *big.Int {
	if inBase {
		return mulQ64(liquidity, price)
	}
	return divQ64(liquidity, price)
}

func deltaBase(liquidity *big.Int, priceX *big.Int, priceY *big.Int) *big.Int {
	delta := new(big.Int).Sub(priceX, priceY)
	delta = delta.Abs(delta)
	return reserveAtPrice(liquidity, delta, true)
}

func deltaQuote(liquidity *big.Int, price *big.Int, limitPrice *big.Int) *big.Int {
	if limitPrice.Cmp(price) > 0 {
		return calcQuoteDelta(liquidity, limitPrice, price)
	}
	return calcQuoteDelta(liquidity, price, limitPrice)
}

func calcQuoteDelta(liquidity *big.Int, priceBig *big.Int, priceSmall *big.Int) *big.Int {
	priceDelta := new(big.Int).Sub(priceBig, priceSmall)
	r := divQ64(liquidity, priceSmall)
	return r.Mul(r, priceDelta).Quo(r, priceBig)
}

func priceToTokenPrecision(liq *big.Int, price *big.Int, inBase bool) *big.Int {
	if inBase {
		r := new(big.Int).Set(liq)
		return r.Rsh(r, 64).Add(r, constants.BigOne)
	}
	step := divQ64(liq, new(big.Int).Sub(price, constants.BigOne))
	start := divQ64(liq, price)
	delta := new(big.Int).Sub(step, start)
	return solidity.U128(delta.Add(delta, constants.BigOne))
}

func (c *curve) swapOverCurve(inBase, isBuy bool, amount, limitPrice *big.Int) (paidBase, paidQuote, left *big.Int) {
	if isBuy {
		solidity.Require(limitPrice.Cmp(c.PriceRoot) >= 0)
	} else {
		solidity.Require(limitPrice.Cmp(c.PriceRoot) <= 0)
	}

	realFlows := c.calcLimitFlow(amount, inBase, limitPrice)
	hitsLimit := realFlows.Cmp(amount) < 0
	if hitsLimit {
		paidBase, paidQuote, left = c.rollPrice(limitPrice, inBase, isBuy, amount)
		solidity.Require(c.PriceRoot.Cmp(limitPrice) == 0 && left.Cmp(constants.BigZero) > 0)
	} else {
		startPrice := new(big.Int).Set(c.PriceRoot)
		paidBase, paidQuote, left = c.rollFlow(realFlows, inBase, isBuy, amount)
		c.assertFlowEndStable(left, isBuy, limitPrice)
		c.assertPriceDirection(isBuy, startPrice)
	}
	return
}

func (c *curve) assertFlowEndStable(left *big.Int, isBuy bool, limitPrice *big.Int) {
	if isBuy {
		solidity.Require(c.PriceRoot.Cmp(limitPrice) < 0 && left.Cmp(constants.BigZero) == 0)
	} else {
		solidity.Require(c.PriceRoot.Cmp(limitPrice) > 0 && left.Cmp(constants.BigZero) == 0)
	}
}

func (c *curve) assertPriceDirection(isBuy bool, startPrice *big.Int) {
	if isBuy {
		solidity.Require(c.PriceRoot.Cmp(startPrice) >= 0)
	} else {
		solidity.Require(c.PriceRoot.Cmp(startPrice) <= 0)
	}
}
