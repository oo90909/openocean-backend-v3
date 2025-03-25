package ambient

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/ethereum/go-ethereum/common/math"
)

func (c *curve) shaveAtBump(inBaseQty bool, isBuy bool, swapLeft *big.Int) (*big.Int, *big.Int, *big.Int) {
	burnDown := priceToTokenPrecision(c.activeLiquidity(), c.PriceRoot, inBaseQty)
	solidity.Require(swapLeft.Cmp(burnDown) > 0)
	if isBuy {
		return c.setShaveUp(inBaseQty, burnDown)
	}
	return c.setShaveDown(inBaseQty, burnDown)
}

func (c *curve) setShaveUp(inBaseQty bool, burnDown *big.Int) (*big.Int, *big.Int, *big.Int) {
	if c.PriceRoot.Cmp(new(big.Int).Sub(maxSqrtRatio, constants.BigOne)) < 0 {
		c.PriceRoot = c.PriceRoot.Add(c.PriceRoot, constants.BigOne)
	}
	paidQuote := new(big.Int)
	paidBase := solidity.ToInt128(burnDown)
	burnSwap := new(big.Int)
	if inBaseQty {
		burnSwap.Set(burnDown)
	}
	return paidBase, paidQuote, burnSwap
}

func (c *curve) setShaveDown(inBaseQty bool, burnDown *big.Int) (*big.Int, *big.Int, *big.Int) {
	if c.PriceRoot.Cmp(minSqrtRatio) > 0 {
		c.PriceRoot = c.PriceRoot.Sub(c.PriceRoot, constants.BigOne)
	}
	paidBase := new(big.Int)
	paidQuote := solidity.ToInt128(burnDown)
	var burnSwap = new(big.Int)
	if !inBaseQty {
		burnSwap.Set(burnDown)
	}
	return paidBase, paidQuote, burnSwap
}

func (c *curve) rollPrice(price *big.Int, inBase, isBuy bool, amount *big.Int) (*big.Int, *big.Int, *big.Int) {
	flow, counterFlow := c.deriveDemand(price, inBase)
	paidFlow, paidCounter := signFixed(flow, counterFlow, inBase, isBuy)
	return c.setCurvePosition(inBase, isBuy, amount, price, paidFlow, paidCounter)
}

func (c *curve) setCurvePosition(inBase, isBuy bool, amount, price, paidFlow, paidCounter *big.Int) (*big.Int, *big.Int, *big.Int) {
	c.PriceRoot.Set(price)

	spent := flowToSpent(paidFlow, inBase, isBuy)
	left := math.BigMax(spent.Sub(amount, spent), constants.BigZero)
	if inBase {
		return paidFlow, paidCounter, left
	}
	return paidCounter, paidFlow, left
}

func flowToSpent(paidFlow *big.Int, inBase, isBuy bool) *big.Int {
	spent := new(big.Int).Set(paidFlow)
	if inBase != isBuy {
		spent.Neg(spent)
	}
	if spent.Cmp(constants.BigZero) < 0 {
		return spent.SetUint64(0)
	}
	return solidity.U128(spent)
}

func (c *curve) deriveDemand(price *big.Int, inBase bool) (*big.Int, *big.Int) {
	liq := c.activeLiquidity()
	baseFlow := deltaBase(liq, c.PriceRoot, price)
	quoteFlow := deltaQuote(liq, c.PriceRoot, price)
	if inBase {
		return baseFlow, quoteFlow
	}
	return quoteFlow, baseFlow
}

func signFlow(flowMagn, counterMagn *big.Int, inBase, isBuy bool) (flow, counter *big.Int) {
	flow, counter = signMagn(flowMagn, counterMagn, inBase, isBuy)
	counter.Add(counter, big.NewInt(4))
	return
}

func signFixed(flowMagn, counterMagn *big.Int, inBase, isBuy bool) (*big.Int, *big.Int) {
	flow, counter := signMagn(flowMagn, counterMagn, inBase, isBuy)
	return flow.Add(flow, big.NewInt(4)), counter.Add(counter, big.NewInt(4))
}

func signMagn(flowMagn, counterMagn *big.Int, inBase, isBuy bool) (*big.Int, *big.Int) {
	if inBase == isBuy {
		return solidity.ToInt128(flowMagn), new(big.Int).Neg(solidity.ToInt128(counterMagn))
	}
	return new(big.Int).Neg(solidity.ToInt128(flowMagn)), solidity.ToInt128(counterMagn)
}

func (c *curve) rollFlow(flow *big.Int, inBase, isBuy bool, amount *big.Int) (*big.Int, *big.Int, *big.Int) {
	counterFlow, nextPrice := c.deriveImpact(flow, inBase, isBuy)
	paidFlow, paidCounter := signFlow(flow, counterFlow, inBase, isBuy)
	return c.setCurvePosition(inBase, isBuy, amount, nextPrice, paidFlow, paidCounter)
}

func (c *curve) deriveImpact(flow *big.Int, inBase, isBuy bool) (counterFlow *big.Int, nextPrice *big.Int) {
	liq := c.activeLiquidity()
	nextPrice = deriveFlowPrice(c.PriceRoot, liq, flow, inBase, isBuy)
	if !inBase {
		counterFlow = deltaBase(liq, c.PriceRoot, nextPrice)
	} else {
		counterFlow = deltaQuote(liq, c.PriceRoot, nextPrice)
	}
	return
}

func deriveFlowPrice(price, liq, flow *big.Int, inBase, isBuy bool) (curvePrice *big.Int) {
	if inBase {
		curvePrice = calcBaseFlowPirce(price, liq, flow, isBuy)
	} else {
		curvePrice = calcQuoteFlowPrice(price, liq, flow, isBuy)
	}
	if curvePrice.Cmp(maxSqrtRatio) >= 0 {
		return curvePrice.Sub(maxSqrtRatio, constants.BigOne)
	}
	if curvePrice.Cmp(minSqrtRatio) < 0 {
		return curvePrice.Set(minSqrtRatio)
	}
	return curvePrice
}

func calcBaseFlowPirce(price, liq, flow *big.Int, isBuy bool) *big.Int {
	if liq.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Set(solidity.MaxUint128)
	}

	delta := divQ64(flow, liq)
	if delta.Cmp(solidity.MaxUint128) > 0 {
		return new(big.Int).Set(solidity.MaxUint128)
	}

	priceDelta := solidity.U128(delta)
	if isBuy {
		return new(big.Int).Add(price, priceDelta)
	}
	if priceDelta.Cmp(price) >= 0 {
		return new(big.Int)
	}
	return priceDelta.Add(priceDelta, constants.BigOne).Sub(price, priceDelta)
}

func calcQuoteFlowPrice(price, liq, flow *big.Int, isBuy bool) *big.Int {
	invPrice := recipQ64(price)
	invNext := calcBaseFlowPirce(invPrice, liq, flow, !isBuy)
	if invNext.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Set(maxSqrtRatio)
	}
	return invNext.Add(recipQ64(invNext), constants.BigOne)
}
