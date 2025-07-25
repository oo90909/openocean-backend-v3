package angle

import (
	"math/big"

	"backend.v3/constants"
)

var (
	BASE_9       = constants.BigPows[9]
	BASE_12      = constants.BigPows[12]
	BASE_18      = constants.BigPows[18]
	BASE_27      = constants.BigPows[27]
	MAX_BURN_FEE = big.NewInt(999_000_000)
)

type angleTransmuterToken struct {
	OracleMint              *big.Int   `json:"om"`
	OracleBurn              *big.Int   `json:"ob"`
	Ratio                   *big.Int   `json:"ra"`
	Balance                 *big.Int   `json:"b"`
	Decimals                uint8      `json:"dec"`
	IsManaged               uint8      `json:"im"`
	XFeeMint                []*big.Int `json:"xfm"`
	XFeeBurn                []*big.Int `json:"xfb"`
	YFeeMint                []*big.Int `json:"yfm"`
	YFeeBurn                []*big.Int `json:"yfb"`
	NormalizedStables       *big.Int   `json:"ns"`
	StablecoinsIssued       *big.Int   `json:"si"`
	TotalIssued             *big.Int   `json:"ts"`
	IsBurnLive              uint8      `json:"ibl"`
	IsMintLive              uint8      `json:"iml"`
	IsWhitelistedCollateral bool       `json:"iwc"`
}

type angleTransmuterState struct {
	Tokens []angleTransmuterToken `json:"tokens"`
}

func (s *angleTransmuterState) compute(isMint bool, i int, input *big.Int) (output *big.Int) {
	if i >= len(s.Tokens) || i < 0 {
		return constants.BigZero
	}
	collateral := s.Tokens[i]
	if collateral.IsWhitelistedCollateral {
		return constants.BigZero
	} else if isMint && collateral.IsMintLive != 0 {
		return collateral.quoteMintExactInput(input)
	} else if !isMint && collateral.IsBurnLive != 0 {
		return collateral.quoteBurnExactInput(input)
	}
	return constants.BigZero
}

func (t *angleTransmuterToken) quoteMintExactInput(amount *big.Int) *big.Int {
	amountOut := new(big.Int).Mul(t.OracleMint, amount)
	amountOut = convertDecimalTo(amountOut, 18+t.Decimals, 18)
	amountOut = quoteFees(t, true, amountOut)
	return amountOut
}

func (t *angleTransmuterToken) quoteBurnExactInput(amount *big.Int) *big.Int {
	amountOut := quoteFees(t, false, amount)
	amountOut = new(big.Int).Div(new(big.Int).Mul(amountOut, t.Ratio), t.OracleBurn)
	amountOut = convertDecimalTo(amountOut, 18, t.Decimals)
	if t.checkAmounts(amountOut) {
		return amountOut
	}
	return constants.BigZero
}

func quoteFees(t *angleTransmuterToken, isMint bool, amountStable *big.Int) *big.Int {
	xFee := t.XFeeBurn
	yFee := t.YFeeBurn
	if isMint {
		xFee = t.XFeeMint
		yFee = t.YFeeMint
	}
	n := len(xFee)

	normalizedStablesMem := t.normalizedStablesMem()
	if normalizedStablesMem.Cmp(constants.BigNegOne) == 0 {
		return constants.BigZero
	}

	// Handling the initialisation and constant fees
	if normalizedStablesMem.Cmp(constants.BigZero) == 0 || n == 1 {
		return computeFee(isMint, amountStable, yFee[0])
	}
	// Increasing precision for `currentExposure` because otherwise if there is a factor 1e9 between total
	// stablecoin supply and one specific collateral, exposure can be null
	currentExposure := new(big.Int).Div(new(big.Int).Mul(t.NormalizedStables, BASE_18), normalizedStablesMem)
	// Store the current amount of stablecoins issued from this collateral
	stablecoinsIssued := t.StablecoinsIssued
	otherStablecoinSupply := new(big.Int).Sub(t.TotalIssued, stablecoinsIssued)

	// Finding in which segment the current exposure to the collateral is
	i := findLowerBound(isMint, xFee, BASE_9, currentExposure)

	amount := constants.BigZero
	for i < n-1 {
		// We compute a linear by part function on the amount swapped
		// The `amountToNextBreakPoint` variable is the `b_{i+1}` value from the whitepaper
		lowerExposure := xFee[i]
		upperExposure := xFee[i+1]
		lowerFees := yFee[i]
		upperFees := yFee[i+1]

		numerator := new(big.Int).Mul(otherStablecoinSupply, upperExposure)
		denominator := new(big.Int).Sub(BASE_9, upperExposure)
		amountToNextBreakPoint := new(big.Int).Div(numerator, denominator)
		if isMint {
			amountToNextBreakPoint = new(big.Int).Sub(amountToNextBreakPoint, t.StablecoinsIssued)
		} else {
			// The `b_{i+1}` value in the burn case is the opposite value of the mint case
			amountToNextBreakPoint = new(big.Int).Sub(t.StablecoinsIssued, amountToNextBreakPoint)
		}

		// Computing the `g_i(0)` value from the whitepaper
		var currentFees *big.Int
		// We can only enter the else in the first iteration of the loop as otherwise we will
		// always be at the beginning of the new segment
		if new(big.Int).Mul(lowerExposure, BASE_9).Cmp(currentExposure) == 0 {
			currentFees = lowerFees
		} else if lowerFees.Cmp(upperFees) == 0 {
			currentFees = lowerFees
		} else {
			// This is the opposite of the `b_i` value from the whitepaper.
			numerator := new(big.Int).Mul(otherStablecoinSupply, lowerExposure)
			denominator := new(big.Int).Sub(BASE_9, lowerExposure)
			amountFromPrevBreakPoint := new(big.Int).Div(numerator, denominator)
			if isMint {
				amountFromPrevBreakPoint = new(big.Int).Sub(t.StablecoinsIssued, amountFromPrevBreakPoint)
			} else {
				amountFromPrevBreakPoint = new(big.Int).Sub(amountFromPrevBreakPoint, t.StablecoinsIssued)
			}
			//  slope = (upperFees - lowerFees) / (amountToNextBreakPoint + amountFromPrevBreakPoint)
			// `currentFees` is the `g(0)` value from the whitepaper
			numerator = new(big.Int).Mul(new(big.Int).Sub(upperFees, lowerFees), amountFromPrevBreakPoint)
			denominator = new(big.Int).Add(amountToNextBreakPoint, amountFromPrevBreakPoint)
			currentFees = new(big.Int).Add(lowerFees, new(big.Int).Div(numerator, denominator))
		}

		// In the mint case, when `!v.isExact`: = `b_{i+1} * (1+(g_i(0)+f_{i+1})/2)`
		amountToNextBreakPointNormalizer := amountToNextBreakPoint
		if amountToNextBreakPointNormalizer.Cmp(amountStable) >= 0 {
			// `(g_i(0) + g_i(M)) / 2 = g(0) + (f_{i+1} - g(0)) * M / (2 * b_{i+1})`
			numerator := new(big.Int).Mul(amountStable, new(big.Int).Sub(upperFees, currentFees))
			denumerator := new(big.Int).Mul(big.NewInt(2), amountToNextBreakPointNormalizer)
			midFee := new(big.Int).Add(currentFees, new(big.Int).Div(numerator, denumerator))
			return new(big.Int).Add(amount, computeFee(isMint, amountStable, midFee))
		} else {
			amountStable = new(big.Int).Sub(amountStable, amountToNextBreakPointNormalizer)

			fees := new(big.Int).Div(new(big.Int).Add(upperFees, currentFees), big.NewInt(2))
			if isMint {
				amount = new(big.Int).Add(amount, invertFeeMint(amountToNextBreakPoint, fees))
			} else {
				amount = new(big.Int).Add(amount, applyFeeBurn(amountToNextBreakPoint, fees))
			}

			currentExposure = new(big.Int).Mul(upperExposure, BASE_9)
			i++
			// Update for the rest of the swaps the stablecoins issued from the asset
			if isMint {
				stablecoinsIssued = new(big.Int).Add(stablecoinsIssued, amountToNextBreakPoint)
			} else {
				stablecoinsIssued = new(big.Int).Sub(stablecoinsIssued, amountToNextBreakPoint)

			}
		}
	}

	return new(big.Int).Add(amount, computeFee(isMint, amountStable, yFee[n-1]))
}

func computeFee(isMint bool, amount, fees *big.Int) *big.Int {
	if isMint {
		return applyFeeMint(amount, fees)
	} else {
		return applyFeeBurn(amount, fees)
	}
}

func applyFeeMint(amount, fees *big.Int) *big.Int {
	if fees.Cmp(BASE_12) >= 0 {
		return new(big.Int).Neg(amount)
	}
	numerator := new(big.Int).Mul(amount, BASE_9)
	denominator := new(big.Int).Add(BASE_9, fees)
	return new(big.Int).Div(numerator, denominator)
}

func applyFeeBurn(amount, fees *big.Int) *big.Int {
	if fees.Cmp(MAX_BURN_FEE) >= 0 {
		return new(big.Int).Neg(amount)
	}
	return new(big.Int).Div(new(big.Int).Mul(new(big.Int).Sub(BASE_9, fees), amount), BASE_9)
}

func invertFeeMint(amount, fees *big.Int) *big.Int {
	if fees.Cmp(BASE_12) >= 0 {
		return new(big.Int).Neg(amount)
	}
	return new(big.Int).Div(new(big.Int).Mul(new(big.Int).Sub(BASE_9, fees), amount), BASE_9)
}

func convertDecimalTo(amount *big.Int, fromDecimals, toDecimals uint8) *big.Int {
	if fromDecimals > toDecimals {
		return new(big.Int).Div(amount, constants.BigPows[fromDecimals-toDecimals])
	} else if fromDecimals < toDecimals {
		return new(big.Int).Mul(amount, constants.BigPows[toDecimals-fromDecimals])
	}
	return amount
}

func (t *angleTransmuterToken) normalizedStablesMem() *big.Int {
	if t.StablecoinsIssued.Cmp(constants.BigZero) == 0 {
		return constants.BigNegOne
	}
	return new(big.Int).Div(new(big.Int).Mul(t.TotalIssued, t.NormalizedStables), t.StablecoinsIssued)
}

func (t *angleTransmuterToken) checkAmounts(amountOut *big.Int) bool {
	if t.IsManaged == 0 && t.Balance.Cmp(amountOut) < 0 {
		return false
	}
	return true
}

func findLowerBound(increasingArray bool, arr []*big.Int, normalizerArray, element *big.Int) int {
	if len(arr) == 0 {
		return 0
	}
	low, high := 1, len(arr)

	if (increasingArray && new(big.Int).Mul(arr[high-1], normalizerArray).Cmp(element) <= 0) ||
		(!increasingArray && new(big.Int).Mul(arr[high-1], normalizerArray).Cmp(element) >= 0) {
		return high - 1
	}

	for low < high {
		mid := (low + high) / 2

		// Note that mid will always be strictly less than high (i.e. it will be a valid array index)
		// because Math.average rounds down (it does integer division with truncation).
		if increasingArray && new(big.Int).Mul(arr[mid], normalizerArray).Cmp(element) > 0 {
			high = mid
		} else if !increasingArray && new(big.Int).Mul(arr[mid], normalizerArray).Cmp(element) < 0 {
			high = mid
		} else {
			low = mid + 1
		}
	}

	// At this point `low` is the exclusive upper bound.
	// `low - 1` is the inclusive lower bound.
	return low - 1
}

func convertUint64ToBigIntArr(array []uint64) []*big.Int {
	arr := make([]*big.Int, len(array))
	for i, v := range array {
		arr[i] = new(big.Int).SetUint64(v)
	}
	return arr
}

func convertInt64ToBigIntArr(array []int64) []*big.Int {
	arr := make([]*big.Int, len(array))
	for i, v := range array {
		arr[i] = new(big.Int).SetInt64(v)
	}
	return arr
}
