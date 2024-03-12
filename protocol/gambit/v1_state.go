package gambit

import (
	"math/big"
	"time"

	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	pricePrecision     = constants.BigPows[30]
	basisPointsDivisor = big.NewInt(10000)
)

type gambitV1Token struct {
	MinPrice        *big.Int `json:"minP"`
	MaxPrice        *big.Int `json:"maxP"`
	Stable          bool     `json:"st"`
	Whitelisted     bool     `json:"wlist"`
	Amounts         *big.Int `json:"amts"`
	MaxAmounts      *big.Int `json:"max"`
	BufferAmounts   *big.Int `json:"buf"`
	PoolAmounts     *big.Int `json:"pool"`
	ReservedAmounts *big.Int `json:"rsv"`
	Weights         *big.Int `json:"wght"`
}

type gambitV1Fee struct {
	StableSwapFeeBasisPoints *big.Int `json:"sstbp"`
	SwapFeeBasisPoints       *big.Int `json:"sfbp"`
	StableTaxBasisPoints     *big.Int `json:"stbp"`
	TaxBasisPoints           *big.Int `json:"tbp"`
	MintBurnFeeBasisPoints   *big.Int `json:"mbbp"`
	HasDynamicFees           bool     `json:"dyn"`
}

type gambitV1PriceToken struct {
	ChainlinkPrice        *big.Int `json:"clp"`
	StrictStable          bool     `json:"st"`
	SpreadBasisPoints     *big.Int `json:"sbp"`
	AdjustmentAdditive    bool     `json:"aa"`
	AdjustmentBasisPoints *big.Int `json:"abp"`
	PriceDecimals         *big.Int `json:"pdec"`
	FavorFastPrice        bool     `json:"ffp"` // TODO this flag could be unstable
	FastPrice             *big.Int `json:"fp"`
}

type gambitV1Price struct {
	// AmmEnabled              bool // must be false
	// V2Pricing               bool // must be false
	// PriceSampleSpace        *big.Int // must equal 1
	SecondaryPriceEnabled   bool     `json:"spe"`
	MaxStrictPriceDeviation *big.Int `json:"mspd"`

	// FastPriceFeed fields
	VariantFastPriceFeed          bool                  `json:"vfp"` // variant implementation of FastPriceFeed
	PriceDuration                 *big.Int              `json:"pd"`
	LastUpdatedAt                 *big.Int              `json:"lastUp"`
	MaxDeviationBasisPoints       *big.Int              `json:"mdbp"`
	VolBasisPoints                *big.Int              `json:"vbp"`
	SpreadBasisPointsIfInactive   *big.Int              `json:"sbpi,omitempty"`
	SpreadBasisPointsIfChainError *big.Int              `json:"sbpe,omitempty"`
	MaxPriceUpdateDelay           *big.Int              `json:"mpud,omitempty"`
	Tokens                        []*gambitV1PriceToken `json:"tokens"`
}

func (p *gambitV1Price) getPrice(i int, maximize bool) *big.Int {
	token := p.Tokens[i]
	price := p.getPriceV1(token, maximize)
	if token.AdjustmentBasisPoints.Cmp(constants.BigZero) > 0 {
		if token.AdjustmentAdditive {
			return price.Mul(price, new(big.Int).Add(basisPointsDivisor, token.AdjustmentBasisPoints)).Div(price, basisPointsDivisor)
		} else {
			return price.Mul(price, new(big.Int).Sub(basisPointsDivisor, token.AdjustmentBasisPoints)).Div(price, basisPointsDivisor)
		}
	}
	return price
}

func (p *gambitV1Price) getPriceV1(token *gambitV1PriceToken, maximize bool) *big.Int {
	price := p.getPrimaryPrice(token)
	if p.SecondaryPriceEnabled {
		if p.VariantFastPriceFeed {
			price = p.getVariantSecondaryPrice(token, price, maximize)
		} else {
			price = p.getSecondaryPrice(token, price, maximize)
		}
	}
	if token.StrictStable {
		one := new(big.Int).Set(pricePrecision)
		delta := new(big.Int).Sub(price, one)
		delta = delta.Abs(delta)
		if delta.Cmp(p.MaxStrictPriceDeviation) <= 0 {
			return one
		}
		if (maximize && price.Cmp(one) > 0) || (!maximize && price.Cmp(one) < 0) {
			return price
		}
		return one
	}
	if maximize {
		return price.Mul(price, new(big.Int).Add(basisPointsDivisor, token.SpreadBasisPoints)).Div(price, basisPointsDivisor)
	}
	return price.Mul(price, new(big.Int).Sub(basisPointsDivisor, token.SpreadBasisPoints)).Div(price, basisPointsDivisor)
}

func (p *gambitV1Price) getPrimaryPrice(token *gambitV1PriceToken) *big.Int {
	price := new(big.Int).Set(token.ChainlinkPrice)
	decimals := uint8(token.PriceDecimals.Uint64()) // should be safe
	return price.Mul(price, pricePrecision).Div(price, constants.BigPows[decimals])
}

func (p *gambitV1Price) getSecondaryPrice(token *gambitV1PriceToken, price *big.Int, maximize bool) *big.Int {
	ts := time.Now().Unix()
	if new(big.Int).Add(p.LastUpdatedAt, p.MaxPriceUpdateDelay).Int64() < ts {
		if maximize {
			return price.Mul(price, new(big.Int).Add(basisPointsDivisor, p.SpreadBasisPointsIfChainError)).Div(price, basisPointsDivisor)
		}
		return price.Mul(price, new(big.Int).Sub(basisPointsDivisor, p.SpreadBasisPointsIfChainError)).Div(price, basisPointsDivisor)
	}
	if new(big.Int).Add(p.LastUpdatedAt, p.PriceDuration).Int64() < ts {
		if maximize {
			return price.Mul(price, new(big.Int).Add(basisPointsDivisor, p.SpreadBasisPointsIfInactive)).Div(price, basisPointsDivisor)
		}
		return price.Mul(price, new(big.Int).Sub(basisPointsDivisor, p.SpreadBasisPointsIfInactive)).Div(price, basisPointsDivisor)
	}

	fastPrice := new(big.Int).Set(token.FastPrice)
	if fastPrice.Cmp(constants.BigZero) == 0 {
		return price
	}
	diff := new(big.Int).Sub(price, fastPrice)
	diff = diff.Abs(diff).Mul(diff, basisPointsDivisor).Div(diff, price)
	if !token.FavorFastPrice || diff.Cmp(p.MaxDeviationBasisPoints) > 0 {
		if maximize {
			return math.BigMax(price, fastPrice)
		}
		return math.BigMin(price, fastPrice)
	}
	return fastPrice
}

func (p *gambitV1Price) getVariantSecondaryPrice(token *gambitV1PriceToken, price *big.Int, maximize bool) *big.Int {
	ts := time.Now().Unix()
	if new(big.Int).Add(p.LastUpdatedAt, p.PriceDuration).Int64() < ts {
		return price
	}

	fastPrice := new(big.Int).Set(token.FastPrice)
	if fastPrice.Cmp(constants.BigZero) == 0 {
		return price
	}

	maxPrice := new(big.Int).Add(basisPointsDivisor, p.MaxDeviationBasisPoints)
	maxPrice = maxPrice.Mul(price, maxPrice).Div(maxPrice, basisPointsDivisor)
	minPrice := new(big.Int).Sub(basisPointsDivisor, p.MaxDeviationBasisPoints)
	minPrice = minPrice.Mul(price, minPrice).Div(minPrice, basisPointsDivisor)
	if token.FavorFastPrice && fastPrice.Cmp(minPrice) >= 0 && fastPrice.Cmp(maxPrice) <= 0 {
		if maximize {
			if price.Cmp(fastPrice) > 0 {
				volPrice := new(big.Int).Add(basisPointsDivisor, p.VolBasisPoints)
				volPrice = volPrice.Mul(fastPrice, volPrice).Div(volPrice, basisPointsDivisor)
				return math.BigMin(volPrice, price)
			}
			return fastPrice
		}
		if price.Cmp(fastPrice) < 0 {
			volPrice := new(big.Int).Sub(basisPointsDivisor, p.VolBasisPoints)
			volPrice = volPrice.Mul(fastPrice, volPrice).Div(volPrice, basisPointsDivisor)
			return math.BigMax(volPrice, price)
		}
		return fastPrice
	}

	if maximize {
		if price.Cmp(fastPrice) > 0 {
			return price
		}
		return math.BigMin(fastPrice, maxPrice)
	}
	if price.Cmp(fastPrice) < 0 {
		return price
	}
	return math.BigMax(fastPrice, minPrice)
}

type gambitV1State struct {
	SwapEnabled       bool             `json:"swap"`
	TotalTokenWeights *big.Int         `json:"ttwght"`
	GambitSupply      *big.Int         `json:"supply"`
	Fee               gambitV1Fee      `json:"fee"`
	Price             gambitV1Price    `json:"price"`
	Tokens            []*gambitV1Token `json:"tokens"`
}

func (s *gambitV1State) clone() *gambitV1State {
	c := new(gambitV1State)

	c.SwapEnabled = s.SwapEnabled
	c.TotalTokenWeights = s.TotalTokenWeights
	c.GambitSupply = s.GambitSupply
	c.Fee = s.Fee
	c.Price = s.Price
	c.Price.Tokens = make([]*gambitV1PriceToken, len(s.Price.Tokens))
	for i, t := range s.Price.Tokens {
		c.Price.Tokens[i] = &gambitV1PriceToken{
			ChainlinkPrice:        t.ChainlinkPrice,
			StrictStable:          t.StrictStable,
			SpreadBasisPoints:     t.SpreadBasisPoints,
			AdjustmentAdditive:    t.AdjustmentAdditive,
			AdjustmentBasisPoints: t.AdjustmentBasisPoints,
			PriceDecimals:         t.PriceDecimals,
			FavorFastPrice:        t.FavorFastPrice,
			FastPrice:             t.FastPrice,
		}
	}
	c.Tokens = make([]*gambitV1Token, len(s.Tokens))
	for i, t := range s.Tokens {
		c.Tokens[i] = &gambitV1Token{
			MinPrice:        t.MinPrice,
			MaxPrice:        t.MaxPrice,
			Stable:          t.Stable,
			Whitelisted:     t.Whitelisted,
			Amounts:         t.Amounts,
			MaxAmounts:      t.MaxAmounts,
			BufferAmounts:   t.BufferAmounts,
			PoolAmounts:     t.PoolAmounts,
			ReservedAmounts: t.ReservedAmounts,
			Weights:         t.Weights,
		}
	}
	return c
}

func (s *gambitV1State) compute(i, j int, from, to token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	in := s.Tokens[i]
	out := s.Tokens[j]
	if !s.SwapEnabled || !in.Whitelisted || !out.Whitelisted {
		return constants.BigZero
	}

	priceIn := in.MinPrice
	priceOut := out.MaxPrice
	output = new(big.Int).Mul(input, priceIn)
	output = output.Div(output, priceOut)
	output = adjustForDecimals(output, from.Decimals(), to.Decimals())

	gambit := new(big.Int).Mul(input, priceIn)
	gambit = gambit.Div(gambit, pricePrecision)
	gambit = adjustForDecimals(gambit, from.Decimals(), 18) // gambit token decimals is 18

	// check amount conditions
	if in.MaxAmounts.Cmp(constants.BigZero) != 0 && new(big.Int).Add(in.Amounts, gambit).Cmp(in.MaxAmounts) > 0 {
		return constants.BigZero
	}
	poolOutput := new(big.Int).Sub(out.PoolAmounts, output)
	if poolOutput.Cmp(out.BufferAmounts) < 0 || out.ReservedAmounts.Cmp(poolOutput) > 0 {
		return constants.BigZero
	}
	fee := s.getSwapFeeBasisPoints(in, out, gambit)
	return output.Mul(output, new(big.Int).Sub(basisPointsDivisor, fee)).Div(output, basisPointsDivisor)
}

func (s *gambitV1State) getSwapFeeBasisPoints(in, out *gambitV1Token, gambit *big.Int) *big.Int {
	stable := in.Stable && out.Stable
	var basis, tax *big.Int
	if stable {
		basis = s.Fee.StableSwapFeeBasisPoints
		tax = s.Fee.StableTaxBasisPoints
	} else {
		basis = s.Fee.SwapFeeBasisPoints
		tax = s.Fee.TaxBasisPoints
	}
	feeIn := s.getFeeBasisPoints(in, gambit, basis, tax, true)
	feeOut := s.getFeeBasisPoints(out, gambit, basis, tax, false)
	return math.BigMax(feeIn, feeOut)
}

func (s *gambitV1State) getFeeBasisPoints(token *gambitV1Token, gambit, basis, tax *big.Int, increment bool) *big.Int {
	if !s.Fee.HasDynamicFees {
		return basis
	}

	initial := new(big.Int).Set(token.Amounts)
	var next *big.Int
	if increment {
		next = new(big.Int).Add(initial, gambit)
	} else {
		next = math.BigMax(new(big.Int).Sub(initial, gambit), constants.BigZero)
	}

	target := s.getTargetAmount(token)
	if target.Cmp(constants.BigZero) == 0 {
		return basis
	}
	initialDiff := initial.Sub(initial, target).Abs(initial)
	nextDiff := next.Sub(next, target).Abs(next)
	if nextDiff.Cmp(initialDiff) < 0 {
		rebate := initialDiff.Mul(tax, initialDiff).Div(initialDiff, target)
		return math.BigMax(rebate.Sub(basis, rebate), constants.BigZero)
	}

	diff := initialDiff.Add(initialDiff, nextDiff).Div(initialDiff, big.NewInt(2))
	if diff.Cmp(target) > 0 {
		diff.Set(target)
	}
	return diff.Mul(tax, diff).Div(diff, target).Add(basis, diff)
}

func (s *gambitV1State) getTargetAmount(token *gambitV1Token) *big.Int {
	supply := s.GambitSupply
	if supply.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}
	weight := new(big.Int).Set(token.Weights)
	return weight.Mul(weight, supply).Div(weight, s.TotalTokenWeights)
}

func adjustForDecimals(amount *big.Int, div, mul uint8) *big.Int {
	return amount.Mul(amount, constants.BigPows[mul]).Div(amount, constants.BigPows[div])
}

func (s *gambitV1State) updateGambitAmounts(i int, delta *big.Int) *gambitV1State {
	c := s.clone()
	c.Tokens[i].Amounts = new(big.Int).Add(s.Tokens[i].Amounts, delta)
	return c
}

func (s *gambitV1State) updatePoolAmounts(i int, delta *big.Int) *gambitV1State {
	c := s.clone()
	c.Tokens[i].PoolAmounts = new(big.Int).Add(s.Tokens[i].PoolAmounts, delta)
	return c
}

func (s *gambitV1State) updateReservedAmounts(i int, delta *big.Int) *gambitV1State {
	c := s.clone()
	c.Tokens[i].ReservedAmounts = new(big.Int).Add(s.Tokens[i].ReservedAmounts, delta)
	return c
}
