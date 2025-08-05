package ambient

func hasSwapLeft(c *curve, swap *swapDirective) bool {
	var inLimit bool
	if swap.isBuy {
		inLimit = c.PriceRoot.Cmp(swap.limitPrice) < 0
	} else {
		inLimit = c.PriceRoot.Cmp(swap.limitPrice) > 0
	}
	return inLimit && (swap.qty.Sign() > 0)
}
