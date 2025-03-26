package ambient

import (
	"math/big"

	"backend.v3/pkg/solidity"
)

type swapPool struct {
	feeRate      uint16
	protocolTake uint8
}

type bookLevel struct {
	bidLots *big.Int
	askLots *big.Int
}

func toBookLevel(val *big.Int) (l bookLevel) {
	l.bidLots = solidity.U96(new(big.Int).Set(val))
	askLots := new(big.Int).Lsh(val, 64)
	l.askLots = solidity.U96(askLots.Rsh(askLots, 160))
	return
}
