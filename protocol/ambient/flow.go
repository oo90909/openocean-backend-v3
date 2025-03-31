package ambient

import (
	"math/big"

	"backend.v3/pkg/solidity"
)

type pairFlow struct {
	baseFlow   *big.Int
	quoteFlow  *big.Int
	baseProto  *big.Int
	quoteProto *big.Int
}

func (f *pairFlow) accumSwap(inBaseQty bool, base *big.Int, quote *big.Int, proto *big.Int) {
	f.accumFlow(base, quote)
	if inBaseQty {
		f.quoteProto.Add(f.quoteProto, proto)
	} else {
		f.baseProto.Add(f.baseProto, proto)
	}
}

func (f *pairFlow) accumFlow(base *big.Int, quote *big.Int) {
	f.baseFlow = solidity.ToInt128(f.baseFlow.Add(f.baseFlow, base))
	f.quoteFlow = solidity.ToInt128(f.quoteFlow.Add(f.quoteFlow, quote))
}
