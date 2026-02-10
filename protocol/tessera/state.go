package tessera

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/holiman/uint256"
)

var (
	// Support up to 65% capacity of order book to avoid revert due to on-chain state changes
	maxOrderbookFillFactorBPS = uint256.NewInt(6500)
	bpsDenominatorU256        = uint256.NewInt(10000)
)

type tesseraState struct {
	Reserves []*big.Int `json:"rs"`

	MaxBaseToQuoteAmount  *abis.Uint256  `json:"mbtqa"`
	BaseToQuotePrefetches []PrefetchRate `json:"btqp"`
	MaxQuoteToBaseAmount  *abis.Uint256  `json:"mqtba"`
	QuoteToBasePrefetches []PrefetchRate `json:"qtbp"`

	TradingEnabled bool `json:"te"`
	IsInitialised  bool `json:"ii"`
}
type PrefetchRate struct {
	Rate     *abis.Uint256 `json:"r"`
	AmountIn *abis.Uint256 `json:"ai"`
}

type poolStateLevel struct {
	Amount *big.Int `abi:"amount"`
	Price  *big.Int `abi:"price"`
	Active *big.Int `abi:"active"`
}

type liquidityLevel struct {
	Amount *abis.Uint256
	Price  uint64
}

func (s *tesseraState) compute(isBaseToQuote bool, input *big.Int) *big.Int {
	if !s.TradingEnabled || !s.IsInitialised {
		return constants.BigZero
	}

	var maxPrefetchAmount *abis.Uint256
	var prefetches []PrefetchRate
	if isBaseToQuote {
		maxPrefetchAmount = s.MaxBaseToQuoteAmount
		prefetches = s.BaseToQuotePrefetches
	} else {
		maxPrefetchAmount = s.MaxQuoteToBaseAmount
		prefetches = s.QuoteToBasePrefetches
	}

	amountInRaw := uint256.MustFromBig(input)
	if maxPrefetchAmount != nil && amountInRaw.Cmp(maxPrefetchAmount) > 0 {
		return constants.BigZero
	}

	amountOut := GetClosestRate(amountInRaw, prefetches)
	return amountOut.ToBig()
}

func applyFillFactor(amount *abis.Uint256) *abis.Uint256 {
	if amount == nil {
		return nil
	}
	scaled := new(abis.Uint256)
	scaled.MulDivOverflow(amount, maxOrderbookFillFactorBPS, bpsDenominatorU256)
	return scaled
}

func GetClosestRate(amountIn *abis.Uint256, prefetches []PrefetchRate) *abis.Uint256 {
	if len(prefetches) == 0 {
		return constants.U256Zero
	}

	for i := range prefetches {
		if prefetches[i].Rate == nil && prefetches[i].AmountIn != nil {
			if amountIn.Cmp(prefetches[i].AmountIn) >= 0 {
				return constants.U256Zero
			}
		}
	}

	lowerIdx := -1
	for i := len(prefetches) - 1; i >= 0; i-- {
		if prefetches[i].Rate != nil && prefetches[i].AmountIn.Cmp(amountIn) <= 0 {
			lowerIdx = i
			break
		}
	}

	upperIdx := -1
	for i := range prefetches {
		if prefetches[i].Rate != nil && prefetches[i].AmountIn.Cmp(amountIn) >= 0 {
			upperIdx = i
			break
		}
	}

	if lowerIdx >= 0 && prefetches[lowerIdx].AmountIn.Eq(amountIn) {
		return prefetches[lowerIdx].Rate.Clone()
	}
	if upperIdx >= 0 && prefetches[upperIdx].AmountIn.Eq(amountIn) {
		return prefetches[upperIdx].Rate.Clone()
	}

	// Interpolation between bounds
	if lowerIdx >= 0 && upperIdx >= 0 {
		lowerRate := prefetches[lowerIdx].Rate
		upperRate := prefetches[upperIdx].Rate
		lowerAmount := prefetches[lowerIdx].AmountIn
		upperAmount := prefetches[upperIdx].AmountIn

		diffAmount := new(abis.Uint256).Sub(upperAmount, lowerAmount)
		amountDiff := new(abis.Uint256).Sub(amountIn, lowerAmount)

		var amountOut = new(abis.Uint256)
		if upperRate.Cmp(lowerRate) >= 0 {
			diffRate := new(abis.Uint256).Sub(upperRate, lowerRate)
			amountOut.MulDivOverflow(diffRate, amountDiff, diffAmount)
			return amountOut.Add(lowerRate, amountOut)
		} else {
			diffRate := new(abis.Uint256).Sub(lowerRate, upperRate)
			amountOut.MulDivOverflow(diffRate, amountDiff, diffAmount)
			return amountOut.Sub(lowerRate, amountOut)
		}
	}

	if lowerIdx >= 0 {
		amountOut := amountIn.Clone()
		amountOut.MulDivOverflow(amountOut, prefetches[lowerIdx].Rate, prefetches[lowerIdx].AmountIn)
		return amountOut
	}

	if upperIdx >= 0 {
		amountOut := amountIn.Clone()
		amountOut.MulDivOverflow(amountOut, prefetches[upperIdx].Rate, prefetches[upperIdx].AmountIn)
		return amountOut
	}

	return constants.U256Zero
}
