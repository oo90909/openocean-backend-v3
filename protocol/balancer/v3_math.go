package balancer

import (
	"math/big"

	"backend.v3/constants"
)

var (
	one  = constants.BigPows[18]
	two  = new(big.Int).Mul(big.NewInt(2), one)
	four = new(big.Int).Mul(big.NewInt(4), one)
)

func powUpFixed(x, y *big.Int) *big.Int {
	if y.Cmp(one) == 0 {
		return new(big.Int).Set(x)
	} else if y.Cmp(two) == 0 {
		return mulUp(x, x)
	} else if y.Cmp(four) == 0 {
		square := mulUp(x, x)
		return mulUp(square, square)
	}
	raw := pow(x, y)
	maxError := new(big.Int).Add(mulUp(raw, maxPowRelativeError), constants.BigOne)
	return maxError.Add(raw, maxError)
}
