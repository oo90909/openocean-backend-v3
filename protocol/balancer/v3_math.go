package balancer

import (
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/holiman/uint256"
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
	raw := pow(uint256.MustFromBig(x), uint256.MustFromBig(y))
	maxError := new(abis.Uint256).AddUint64(mulUpU256(raw, maxPowRelativeError), 1)
	return maxError.Add(raw, maxError).ToBig()
}

func calculateImbalance(balances []*big.Int) *big.Int {
	median := findMedian(balances)
	total, diff := new(big.Int), new(big.Int)
	for _, b := range balances {
		total.Add(total, b)
		diff.Add(diff, new(big.Int).Abs(new(big.Int).Sub(b, median)))
	}
	return divDownFixed(diff, total)
}

func findMedian(balances []*big.Int) *big.Int {
	slices.SortStableFunc(balances, func(a, b *big.Int) int { return a.Cmp(b) })
	mid := len(balances) / 2
	if len(balances)%2 == 0 {
		return new(big.Int).Quo(new(big.Int).Add(balances[mid-1], balances[mid]), constants.BigTwo)
	}
	return new(big.Int).Set(balances[mid])
}
