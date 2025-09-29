package balancer

import (
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/solidity"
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

func computeFourthRootPriceRatio(
	currentTime, priceRatioUpdateStartTime, priceRatioUpdateEndTime uint32, startFourthRootPriceRatio, endFourthRootPriceRatio *abis.Uint256,
) *abis.Uint256 {
	if currentTime >= priceRatioUpdateEndTime {
		return endFourthRootPriceRatio
	} else if currentTime <= priceRatioUpdateStartTime {
		return startFourthRootPriceRatio
	}

	exponent := divDownFixedU256(
		new(abis.Uint256).SetUint64(uint64(currentTime-priceRatioUpdateStartTime)),
		new(abis.Uint256).SetUint64(uint64(priceRatioUpdateEndTime-priceRatioUpdateStartTime)),
	)
	currentFourthRootPriceRatio := mulDownU256(
		startFourthRootPriceRatio,
		pow(divDownFixedU256(endFourthRootPriceRatio, startFourthRootPriceRatio), exponent),
	)
	return solidity.MaxUint256(solidity.MinUint256(startFourthRootPriceRatio, endFourthRootPriceRatio), currentFourthRootPriceRatio)
}

func computeVirtualBalancesUpdatingPriceRatio(
	balances []*abis.Uint256, currentFourthRootPriceRatio, lastVirtualBalanceA, lastVirtualBalanceB *abis.Uint256,
) []*big.Int {
	centeredness, above := computeCenteredness(balances, lastVirtualBalanceA, lastVirtualBalanceB)

	var balanceUnder, lastVirutalBalanceUnder, lastVirtualBalanceOver *abis.Uint256
	if above {
		balanceUnder = balances[0]
		lastVirutalBalanceUnder = lastVirtualBalanceA
		lastVirtualBalanceOver = lastVirtualBalanceB
	} else {
		balanceUnder = balances[1]
		lastVirutalBalanceUnder = lastVirtualBalanceB
		lastVirtualBalanceOver = lastVirtualBalanceA
	}

	sqrtPriceRatio := mulDownU256(currentFourthRootPriceRatio, currentFourthRootPriceRatio)

	virtualBalanceUnder := new(abis.Uint256)
	t := new(abis.Uint256)
	virtualBalanceUnder = virtualBalanceUnder.Div(
		t.Add(
			centeredness,
			sqrtU256(
				t.
					Mul(uint256.NewInt(4), sqrtPriceRatio).
					Add(t, centeredness).
					Sub(t, new(abis.Uint256).Mul(constants.U256Two, constants.U256Pows[18])). // 2e18
					Mul(t, centeredness).
					Add(t, constants.U256Pows[36]),
			),
		).Add(t, constants.U256Pows[18]).Mul(t, balanceUnder),
		virtualBalanceUnder.Mul(constants.U256Two, virtualBalanceUnder.Sub(sqrtPriceRatio, constants.U256Pows[18])),
	)
	virtualBalanceOver := t.Mul(virtualBalanceUnder, lastVirtualBalanceOver).Div(t, lastVirutalBalanceUnder)

	if above {
		return []*big.Int{virtualBalanceUnder.ToBig(), virtualBalanceOver.ToBig()}
	}
	return []*big.Int{virtualBalanceOver.ToBig(), virtualBalanceUnder.ToBig()}
}

func computeCenteredness(balances []*abis.Uint256, virtualBalanceA, virtualBalanceB *abis.Uint256) (*abis.Uint256, bool) {
	if balances[0].IsZero() {
		return constants.U256Zero, false
	} else if balances[1].IsZero() {
		return constants.U256Zero, true
	}

	numerator := new(abis.Uint256).Mul(balances[0], virtualBalanceB)
	denominator := new(abis.Uint256).Mul(virtualBalanceA, balances[1])
	if denominator.Gt(numerator) {
		return divDownFixedU256(denominator, numerator), true
	} else {
		return divDownFixedU256(numerator, denominator), false
	}
}

func sqrtU256(x *abis.Uint256) *abis.Uint256 {
	if x.LtUint64(2) {
		return new(abis.Uint256).Set(x)
	}

	value := new(abis.Uint256).Set(x)
	r := uint256.NewInt(1)
	t := new(abis.Uint256)
	for _, power := range []uint{128, 64, 32, 16, 8, 4, 2} {
		if t.Rsh(value, uint(power)).Sign() > 0 {
			value = value.Rsh(value, power)
			r = r.Lsh(r, power/2)
		}
	}
	r = r.Mul(uint256.NewInt(3), r).Rsh(r, 1)
	for range 6 {
		r = r.Add(r, t.Div(x, r)).Rsh(r, 1)
	}
	if r.Gt(t.Div(x, r)) {
		r = r.SubUint64(r, 1)
	}
	return r
}

func computeVirtualBalancesUpdatingPriceRange(
	balances []*abis.Uint256,
	virtualBalanceA, virtualBalanceB, dailyPriceShiftBase *abis.Uint256,
	above bool,
	currentTime, lastTime uint32,
) []*big.Int {
	t := new(abis.Uint256)
	sqrtPriceRatio := sqrtU256(t.Mul(computePriceRatio(balances, virtualBalanceA, virtualBalanceB), constants.U256Pows[18]))

	var balanceUnder, balanceOver, virtualBalanceUnder, virtualBalanceOver *abis.Uint256
	if above {
		balanceUnder, balanceOver = balances[0], balances[1]
		virtualBalanceOver = virtualBalanceB
	} else {
		balanceUnder, balanceOver = balances[1], balances[0]
		virtualBalanceOver = virtualBalanceA
	}

	duration := uint256.NewInt(uint64(min(currentTime-lastTime, 3600*24*30))) // 30 days

	virtualBalanceOver = solidity.MaxUint256(
		mulDownU256(
			virtualBalanceOver,
			pow(dailyPriceShiftBase, duration.Mul(duration, constants.U256Pows[18])),
		),
		divDownFixedU256(
			balanceOver,
			t.Sub(sqrtU256(t.Mul(sqrtPriceRatio, constants.U256Pows[18])), constants.U256Pows[18]),
		),
	)

	virtualBalanceUnder = new(abis.Uint256).Add(virtualBalanceOver, balanceOver)
	virtualBalanceUnder = virtualBalanceUnder.Mul(balanceUnder, virtualBalanceUnder).Div(
		virtualBalanceUnder,
		t.Sub(mulDownU256(t.Sub(sqrtPriceRatio, constants.U256Pows[18]), virtualBalanceOver), balanceOver),
	)

	if above {
		return []*big.Int{virtualBalanceUnder.ToBig(), virtualBalanceOver.ToBig()}
	}
	return []*big.Int{virtualBalanceOver.ToBig(), virtualBalanceUnder.ToBig()}
}

func computePriceRatio(balances []*abis.Uint256, virtualBalanceA, virtualBalanceB *abis.Uint256) *abis.Uint256 {
	currentInvariant := computeInvariant(balances, virtualBalanceA, virtualBalanceB, true)

	minPrice := new(abis.Uint256).Mul(virtualBalanceB, virtualBalanceB)
	minPrice = minPrice.Div(minPrice, currentInvariant)
	maxPrice := divDownFixedU256(currentInvariant, mulDownU256(virtualBalanceA, virtualBalanceA))

	return divUpFixedU256(maxPrice, minPrice)
}

func computeInvariant(balances []*abis.Uint256, virtualBalanceA, virtualBalanceB *abis.Uint256, roundDown bool) *abis.Uint256 {
	a := new(abis.Uint256).Add(balances[0], virtualBalanceA)
	b := new(abis.Uint256).Add(balances[1], virtualBalanceB)
	if roundDown {
		return mulDownU256(a, b)
	}
	return mulUpU256(a, b)
}
