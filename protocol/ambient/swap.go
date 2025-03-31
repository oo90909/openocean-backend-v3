package ambient

import (
	"math/big"

	"backend.v3/pkg/solidity"
)

type swapDirective struct {
	isBuy      bool
	inBaseQty  bool
	qty        *big.Int
	limitPrice *big.Int
}

func assignFees(
	liqFees *big.Int, exchFees *big.Int, inBaseQty bool,
) (paidBase *big.Int, paidQuote *big.Int, paidProto *big.Int) {
	paidBase, paidQuote = new(big.Int), new(big.Int)
	totalFees := solidity.ToInt128(new(big.Int).Add(liqFees, exchFees))
	if inBaseQty {
		paidQuote.Set(totalFees)
	} else {
		paidBase.Set(totalFees)
	}
	paidProto = new(big.Int).Set(exchFees)
	return
}
