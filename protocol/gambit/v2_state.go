package gambit

import (
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"time"

	"backend.v3/constants"
	"backend.v3/protocol/rfq"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
)

type ticker struct {
	Token    common.Address `json:"tokenAddress"`
	MinPrice string         `json:"minPrice"`
	MaxPrice string         `json:"maxPrice"`
}

type gmxV2Client struct {
	c      *http.Client
	apiUrl *url.URL
}

func (cc *gmxV2Client) tickers() ([]ticker, error) {
	u := cc.apiUrl.JoinPath("tickers")
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var tickers []ticker
	err = json.Unmarshal(data, &tickers)
	if err != nil {
		return nil, err
	}
	return tickers, nil
}

type priceImpactUsdParams struct {
	tokenA            int
	tokenB            int
	priceForTokenA    *big.Int
	priceForTokenB    *big.Int
	usdDeltaForTokenA *big.Int
	usdDeltaForTokenB *big.Int
	// includeVirtualInventoryImpact bool // always true
}

func (p *priceImpactUsdParams) nextPoolAmountsParams(amountA, amountB *big.Int) poolParams {
	poolUsdForTokenA := new(big.Int).Mul(amountA, p.priceForTokenA)
	if p.usdDeltaForTokenA.Cmp(constants.BigZero) < 0 && new(big.Int).Neg(p.usdDeltaForTokenA).Cmp(poolUsdForTokenA) > 0 {
		panic("usd delta exceeds pool value")
	}
	poolUsdForTokenB := new(big.Int).Mul(amountB, p.priceForTokenB)
	if p.usdDeltaForTokenB.Cmp(constants.BigZero) < 0 && new(big.Int).Neg(p.usdDeltaForTokenB).Cmp(poolUsdForTokenB) > 0 {
		panic("usd delta exceeds pool value")
	}

	return poolParams{
		poolUsdForTokenA:     poolUsdForTokenA,
		poolUsdForTokenB:     poolUsdForTokenB,
		nextPoolUsdForTokenA: new(big.Int).Add(poolUsdForTokenA, p.usdDeltaForTokenA),
		nextPoolUsdForTokenB: new(big.Int).Add(poolUsdForTokenB, p.usdDeltaForTokenB),
	}
}

type poolParams struct {
	poolUsdForTokenA     *big.Int
	poolUsdForTokenB     *big.Int
	nextPoolUsdForTokenA *big.Int
	nextPoolUsdForTokenB *big.Int
}

type tokenPrice struct {
	Min *big.Int `json:"min"`
	Max *big.Int `json:"max"`
	Mid *big.Int `json:"mid"`
}

func (p *tokenPrice) swapImpactAmountWithCap(impact, maxImpact *big.Int) (impactAmount *big.Int, cappedDiff *big.Int) {
	cappedDiff = constants.BigZero
	if impact.Cmp(constants.BigZero) > 0 {
		impactAmount = new(big.Int).Quo(impact, p.Max)
		if impactAmount.Cmp(maxImpact) > 0 {
			cappedDiff = new(big.Int).Mul(new(big.Int).Sub(impactAmount, maxImpact), p.Max)
			impactAmount.Set(maxImpact)
		}
	} else {
		impactAmount = roundUpMagnitudeDivision(impact, p.Min)
	}
	return
}

type tokenPrices struct {
	Prices    []tokenPrice `json:"ps"`
	Timestamp time.Time    `json:"ts"`
}

type gmxV2State struct {
	VirtualMarketId          string                          `json:"vmid"`
	PositiveSwapFeeFactor    *big.Int                        `json:"psff"`
	NegativeSwapFeeFactor    *big.Int                        `json:"nsff"`
	MaxUiFee                 *big.Int                        `json:"uf"`
	UiFeeFactor              *big.Int                        `json:"uff"`
	SwapImpactExponentFactor *big.Int                        `json:"sief"`
	PositiveSwapImpactFactor *big.Int                        `json:"psif"`
	NegativeSwapImpactFactor *big.Int                        `json:"nsif"`
	MultiplierFactor         *big.Int                        `json:"mf"`
	SingleSwapGasLimit       *big.Int                        `json:"eg"`
	SwapOrderGasLimit        *big.Int                        `json:"sogl"`
	GasFeeBaseAmount         *big.Int                        `json:"gfba"`
	GasFeePerOracle          *big.Int                        `json:"gfpo"`
	PoolAmounts              []*big.Int                      `json:"pa"`
	SwapImpactPoolAmounts    []*big.Int                      `json:"spa"`
	MaxPoolAmounts           []*big.Int                      `json:"mpa"`
	VirtualInventoryForSwaps []*big.Int                      `json:"vifs"`
	Offchain                 *rfq.OffchainState[tokenPrices] `json:"offchain,omitempty"`
}

func (s *gmxV2State) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	offchain := s.Offchain.Get()
	in := offchain.Prices[i]
	out := offchain.Prices[j]

	impact := s.priceImpactUsd(priceImpactUsdParams{
		tokenA:            i,
		tokenB:            j,
		priceForTokenA:    in.Mid,
		priceForTokenB:    out.Mid,
		usdDeltaForTokenA: new(big.Int).Mul(input, in.Mid),
		usdDeltaForTokenB: new(big.Int).Neg(new(big.Int).Mul(input, in.Mid)),
	})

	fee := s.swapFee(input, impact.Cmp(constants.BigZero) > 0)
	input = new(big.Int).Sub(input, fee)
	output = new(big.Int)
	if impact.Cmp(constants.BigZero) > 0 {
		impactAmount, cappedDiff := out.swapImpactAmountWithCap(impact, s.SwapImpactPoolAmounts[j])
		if cappedDiff.Cmp(constants.BigZero) != 0 {
			priceImpactAmount, _ := in.swapImpactAmountWithCap(cappedDiff, s.SwapImpactPoolAmounts[i])
			input = input.Add(input, priceImpactAmount)
		}
		if new(big.Int).Add(input, fee).Cmp(s.MaxPoolAmounts[i]) <= 0 {
			output = output.Mul(input, in.Min).Quo(output, out.Max).Add(output, impactAmount)
		}
	} else {
		impactAmount, _ := in.swapImpactAmountWithCap(impact, s.SwapImpactPoolAmounts[i])
		impactAmount = new(big.Int).Neg(impactAmount)
		if input.Cmp(impactAmount) <= 0 {
			panic("swap price impact exceeds input")
		}
		input = input.Sub(input, impactAmount)
		if new(big.Int).Add(input, fee).Cmp(s.MaxPoolAmounts[i]) <= 0 {
			output = output.Mul(input, in.Min).Quo(output, out.Max)
		}
	}
	// TODO missing validations
	return
}

func (s *gmxV2State) priceImpactUsd(params priceImpactUsdParams) *big.Int {
	impact := s.priceImpact(params.nextPoolAmountsParams(s.PoolAmounts[params.tokenA], s.PoolAmounts[params.tokenB]))
	if impact.Cmp(constants.BigZero) >= 0 {
		return impact
	}
	if virtualPoolAmountForTokenA, virtualPoolAmountForTokenB, ok := s.virtualInventoryForSwaps(); ok {
		if params.tokenA == 1 {
			virtualPoolAmountForTokenA, virtualPoolAmountForTokenB = virtualPoolAmountForTokenB, virtualPoolAmountForTokenA
		}
		virtualImpact := s.priceImpact(params.nextPoolAmountsParams(virtualPoolAmountForTokenA, virtualPoolAmountForTokenB))
		if virtualImpact.Cmp(impact) < 0 {
			return virtualImpact
		}
	}
	return impact
}

func (s *gmxV2State) swapFee(amount *big.Int, positiveImpact bool) *big.Int {
	factor := s.NegativeSwapFeeFactor
	if positiveImpact {
		factor = s.PositiveSwapFeeFactor
	}
	fee := applyFactor(amount, factor)
	uiFee := applyFactor(amount, s.uiFeeFactor())
	return new(big.Int).Add(fee, uiFee)
}

func (s *gmxV2State) uiFeeFactor() *big.Int {
	return math.BigMin(s.UiFeeFactor, s.MaxUiFee)
}

func (s *gmxV2State) priceImpact(params poolParams) *big.Int {
	initialDiff := diff(params.poolUsdForTokenA, params.poolUsdForTokenB)
	nextDiff := diff(params.nextPoolUsdForTokenA, params.nextPoolUsdForTokenB)

	if (params.poolUsdForTokenA.Cmp(params.poolUsdForTokenB) <= 0) == (params.nextPoolUsdForTokenA.Cmp(params.nextPoolUsdForTokenB) <= 0) {
		return priceImpactUsdForSameSideRebalance(
			initialDiff,
			nextDiff,
			s.adjustedSwapImpactFactor(nextDiff.Cmp(initialDiff) < 0),
			s.SwapImpactExponentFactor,
		)
	} else {
		positiveImpactFactor, negativeImpactFactor := s.adjustedSwapImpactFactors()
		return priceImpactUsdForCrossoverRebalance(
			initialDiff,
			nextDiff,
			positiveImpactFactor,
			negativeImpactFactor,
			s.SwapImpactExponentFactor,
		)
	}
}

func priceImpactUsdForSameSideRebalance(initialDiff, nextDiff, impactFactor, impactExponentFactor *big.Int) *big.Int {
	deltaDiff := diff(
		applyImpactFactor(initialDiff, impactFactor, impactExponentFactor),
		applyImpactFactor(nextDiff, impactFactor, impactExponentFactor),
	)
	return toSigned(deltaDiff, nextDiff.Cmp(initialDiff) < 0)
}

func priceImpactUsdForCrossoverRebalance(initialDiff, nextDiff, positiveImpactFactor, negativeImpactFactor, impactExponentFactor *big.Int) *big.Int {
	positiveImpact := applyImpactFactor(initialDiff, positiveImpactFactor, impactExponentFactor)
	negativeImpact := applyImpactFactor(nextDiff, negativeImpactFactor, impactExponentFactor)
	deltaDiff := diff(positiveImpact, negativeImpact)
	return toSigned(deltaDiff, positiveImpact.Cmp(negativeImpact) > 0)
}

func (s *gmxV2State) adjustedSwapImpactFactor(positive bool) *big.Int {
	positiveImpactFactor, negativeImpactFactor := s.adjustedSwapImpactFactors()
	if positive {
		return positiveImpactFactor
	}
	return negativeImpactFactor
}

func (s *gmxV2State) adjustedSwapImpactFactors() (*big.Int, *big.Int) {
	positive := s.PositiveSwapImpactFactor
	negative := s.NegativeSwapImpactFactor
	if positive.Cmp(negative) > 0 {
		positive = negative
	}
	return positive, negative
}

func (s *gmxV2State) virtualInventoryForSwaps() (*big.Int, *big.Int, bool) {
	if len(s.VirtualInventoryForSwaps) == 0 {
		return nil, nil, false
	}
	return s.VirtualInventoryForSwaps[0], s.VirtualInventoryForSwaps[1], true
}

func (s *gmxV2State) executionFee(count int, gasPrice *big.Int) *big.Int {
	gas := new(big.Int).Set(s.SingleSwapGasLimit)
	gas = gas.Mul(gas, big.NewInt(int64(count))).Add(gas, s.SwapOrderGasLimit)
	base := new(big.Int).Set(s.GasFeeBaseAmount)
	base = base.Add(base, new(big.Int).Mul(s.GasFeePerOracle, big.NewInt(int64(count+3))))
	gas = gas.Add(base, applyFactor(gas, s.MultiplierFactor))
	return gas.Mul(gas, gasPrice)
}
