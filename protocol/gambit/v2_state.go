package gambit

import (
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/url"

	"backend.v3/constants"
	"backend.v3/protocol/rfq"
	"github.com/ethereum/go-ethereum/common"
)

type gmxV2RfqState struct {
	GmxV2State *GmxV2State                         `json:"g2s"`
	Offchain   *rfq.OffchainState[TokenPricesData] `json:"offchain,omitemptygmxv2"`
}

type Markets struct {
	MarketToken common.Address `json:"marketToken"`
	IndexToken  common.Address `json:"indexToken"`
	LongToken   common.Address `json:"longToken"`
	ShortToken  common.Address `json:"shortToken"`
}
type gmxV2Client struct {
	c      *http.Client
	apiUrl *url.URL
}

type GetPriceImpactUsdParams struct {
	tokenA                        int
	tokenB                        int
	priceForTokenA                *big.Int
	priceForTokenB                *big.Int
	usdDeltaForTokenA             *big.Int
	usdDeltaForTokenB             *big.Int
	includeVirtualInventoryImpact bool
}
type PoolParams struct {
	poolUsdForTokenA     *big.Int
	poolUsdForTokenB     *big.Int
	nextPoolUsdForTokenA *big.Int
	nextPoolUsdForTokenB *big.Int
}

type TokenPrice struct {
	min      *big.Int
	max      *big.Int
	midPrice *big.Int
}

type Tickerts struct {
	min *big.Int
	max *big.Int
}

type TickertsApi struct {
	TokenAddress string `json:"tokenAddress"`
	TokenSymbol  string `json:"tokenSymbol"`
	MinPrice     string `json:"minPrice"`
	MaxPrice     string `json:"maxPrice"`
	UpdatedAt    int64  `json:"updatedAt"`
}

type TokenPricesData map[string]Tickerts

type GmxV2State struct {
	SwapFeeFactorTrue             *big.Int   `json:"sfft"`
	SwapFeeFactorFalse            *big.Int   `json:"sfff"`
	UiFee                         *big.Int   `json:"uf"`
	UiFeeFactor                   *big.Int   `json:"uff"`
	SwapImpactExponentFactor      *big.Int   `json:"sief"`
	SwapImpactFactorTrue          *big.Int   `json:"sift"`
	SwapImpactFactorFalse         *big.Int   `json:"siff"`
	VirtualInventoryForSwapsTrue  *big.Int   `json:"vifwst"`
	VirtualInventoryForSwapsFalse *big.Int   `json:"vifwsf"`
	BaseGasLimit                  *big.Int   `json:"bsl"`
	MultiplierFactor              *big.Int   `json:"mf"`
	EstimatedGasLimit             *big.Int   `json:"eg"`
	SwapOrderGasLimitKey          *big.Int   `json:"sogl"`
	SwapImpactPoolAmount          []*big.Int `json:"spa"`
	PoolAmount                    []*big.Int `json:"pa"`
	GasFeeBaseAmount              *big.Int   `json:"gfba"`
	GasFeePerOracle               *big.Int   `json:"gfpo"`
}

var (
	errOverflow = errors.New("overflow")
)

func (cc *gmxV2Client) tickers() ([]TickertsApi, error) {
	u := cc.apiUrl.JoinPath("tickers")
	// q := u.Query()
	// u.RawQuery = q.Encode()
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

	var price []TickertsApi //额外处理数据结构
	err = json.Unmarshal(data, &price)
	if err != nil {
		return nil, err
	}
	return price, nil
}

func (s *GmxV2State) compute(i, j int, input *big.Int, tokenPricesFrom, tokenPricesTo Tickerts, virtualMarketIdByte32 [32]byte) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	fromIndex := i //new(big.Int).SetInt64(int64(i))
	toIndex := j   //new(big.Int).SetInt64(int64(j))
	fromPriceMin := tokenPricesFrom.min
	fromPriceMax := tokenPricesFrom.max
	toPriceMin := tokenPricesTo.min
	toPriceMax := tokenPricesTo.max

	tokenInPrice := &TokenPrice{
		min: fromPriceMin, max: fromPriceMax,
		midPrice: new(big.Int).Div(new(big.Int).Add(fromPriceMin, fromPriceMax), constants.BigTwo),
	}
	tokenOutPrice := &TokenPrice{
		min: toPriceMin, max: toPriceMax,
		midPrice: new(big.Int).Div(new(big.Int).Add(toPriceMin, toPriceMax), constants.BigTwo),
	}
	params := &GetPriceImpactUsdParams{
		tokenA: fromIndex, tokenB: toIndex,
		priceForTokenA: tokenInPrice.midPrice, priceForTokenB: tokenOutPrice.midPrice,
		usdDeltaForTokenA: new(big.Int).Mul(input, tokenInPrice.midPrice), usdDeltaForTokenB: new(big.Int).Neg(new(big.Int).Mul(input, tokenInPrice.midPrice)),
		includeVirtualInventoryImpact: true,
	}
	priceImpactUsd := s.getPriceImpactUsd(params, virtualMarketIdByte32)

	amountAfterFees := s.getSwapFees(input, new(big.Int).Cmp(priceImpactUsd) > 0)

	if new(big.Int).Cmp(priceImpactUsd) > 0 {
		amountIn := amountAfterFees
		impactAmount, cappedDiffUsd := s.getSwapImpactAmountWithCap(tokenOutPrice, toIndex, priceImpactUsd)

		if cappedDiffUsd.Cmp(constants.BigZero) != 0 {
			tokenInPriceImpactAmount, _ := s.getSwapImpactAmountWithCap(tokenInPrice, fromIndex, cappedDiffUsd)
			amountIn = new(big.Int).Add(amountIn, tokenInPriceImpactAmount)
		}
		amountOut := new(big.Int).Div(new(big.Int).Mul(amountIn, tokenInPrice.min), tokenOutPrice.max)
		return new(big.Int).Add(amountOut, impactAmount)
	} else {
		impactAmount, _ := s.getSwapImpactAmountWithCap(tokenInPrice, fromIndex, priceImpactUsd)
		amountIn := new(big.Int).Sub(amountAfterFees, new(big.Int).Neg(impactAmount))
		return new(big.Int).Div(new(big.Int).Mul(amountIn, tokenInPrice.min), tokenOutPrice.max)
	}

}

func (s *GmxV2State) getPriceImpactUsd(params *GetPriceImpactUsdParams, virtualMarketIdByte32 [32]byte) *big.Int {
	poolParams := s.getNextPoolAmountsUsd(params)
	priceImpactUsd := s._getPriceImpactUsd(poolParams)
	if priceImpactUsd.Cmp(constants.BigZero) >= 0 || !params.includeVirtualInventoryImpact {
		return priceImpactUsd
	}
	hasVirtualInventory, virtualPoolAmountForLongToken, virtualPoolAmountForShortToken := s.getVirtualInventoryForSwaps(virtualMarketIdByte32)
	if !hasVirtualInventory {
		return priceImpactUsd
	}
	var virtualPoolAmountForTokenA, virtualPoolAmountForTokenB *big.Int
	if params.tokenA == 0 {
		virtualPoolAmountForTokenA = virtualPoolAmountForLongToken
		virtualPoolAmountForTokenB = virtualPoolAmountForShortToken
	} else {
		virtualPoolAmountForTokenA = virtualPoolAmountForShortToken
		virtualPoolAmountForTokenB = virtualPoolAmountForLongToken
	}
	poolParamsForVirtualInventory := getNextPoolAmountsParams(
		params,
		virtualPoolAmountForTokenA,
		virtualPoolAmountForTokenB,
	)

	priceImpactUsdForVirtualInventory := s._getPriceImpactUsd(poolParamsForVirtualInventory)
	if priceImpactUsdForVirtualInventory.Cmp(priceImpactUsd) == -1 {
		return priceImpactUsdForVirtualInventory
	}
	return priceImpactUsd
}

func (s *GmxV2State) getSwapFees(amount *big.Int, forPositiveImpact bool) *big.Int {
	feeFactor := s.SwapFeeFactorFalse
	if forPositiveImpact {
		feeFactor = s.SwapFeeFactorTrue
	}
	feeAmount := applyFactor(amount, feeFactor)
	uiFeeReceiverFactor := s.getUiFeeFactor()
	uiFeeAmount := applyFactor(amount, uiFeeReceiverFactor)
	amountAfterFees := new(big.Int).Sub(new(big.Int).Sub(amount, feeAmount), uiFeeAmount)
	return amountAfterFees
}

func (s *GmxV2State) getSwapImpactAmountWithCap(tokenPrice *TokenPrice, tokenIndex int, priceImpactUsd *big.Int) (*big.Int, *big.Int) {
	var impactAmount, cappedDiffUsd *big.Int
	cappedDiffUsd = constants.BigZero

	if priceImpactUsd.Cmp(constants.BigZero) > 0 {
		price := tokenPrice.max
		impactAmount := new(big.Int).Div(priceImpactUsd, price)
		maxImpactAmount := s.SwapImpactPoolAmount[tokenIndex]

		if impactAmount.Cmp(maxImpactAmount) > 0 {

			cappedDiffUsd = new(big.Int).Mul(new(big.Int).Sub(impactAmount, maxImpactAmount), price)
			impactAmount = maxImpactAmount
		}
	} else {
		price := tokenPrice.min
		impactAmount = roundUpMagnitudeDivision(priceImpactUsd, price)
	}
	return impactAmount, cappedDiffUsd
}

func (s *GmxV2State) getUiFeeFactor() *big.Int {
	maxUiFeeFactor := s.UiFee
	uiFeeFactor := s.UiFeeFactor
	if uiFeeFactor.Cmp(maxUiFeeFactor) < 0 {
		return uiFeeFactor
	}
	return maxUiFeeFactor
}

func (s *GmxV2State) getNextPoolAmountsUsd(params *GetPriceImpactUsdParams) *PoolParams {
	poolAmountForTokenA := s.getPoolAmount(params.tokenA)
	poolAmountForTokenB := s.getPoolAmount(params.tokenB)
	return getNextPoolAmountsParams(
		params,
		poolAmountForTokenA,
		poolAmountForTokenB,
	)
}

func getNextPoolAmountsParams(params *GetPriceImpactUsdParams, poolAmountForTokenA, poolAmountForTokenB *big.Int) *PoolParams {
	poolUsdForTokenA := new(big.Int).Mul(poolAmountForTokenA, params.priceForTokenA)
	poolUsdForTokenB := new(big.Int).Mul(poolAmountForTokenB, params.priceForTokenB)
	nextPoolUsdForTokenA := sumReturnUint256(poolUsdForTokenA, params.usdDeltaForTokenA)
	nextPoolUsdForTokenB := sumReturnUint256(poolUsdForTokenB, params.usdDeltaForTokenB)

	poolParams := &PoolParams{poolUsdForTokenA: poolUsdForTokenA, poolUsdForTokenB: poolUsdForTokenB,
		nextPoolUsdForTokenA: nextPoolUsdForTokenA, nextPoolUsdForTokenB: nextPoolUsdForTokenB}
	return poolParams
}

func (s *GmxV2State) _getPriceImpactUsd(poolParams *PoolParams) *big.Int {
	initialDiffUsd := diff(poolParams.poolUsdForTokenA, poolParams.poolUsdForTokenB)
	nextDiffUsd := diff(poolParams.nextPoolUsdForTokenA, poolParams.nextPoolUsdForTokenB)
	isSameSideRebalance := false
	if poolParams.poolUsdForTokenA.Cmp(poolParams.poolUsdForTokenB) == poolParams.nextPoolUsdForTokenA.Cmp(poolParams.nextPoolUsdForTokenB) {
		isSameSideRebalance = true
	}
	impactExponentFactor := s.SwapImpactExponentFactor
	if isSameSideRebalance {
		hasPositiveImpact := false
		if nextDiffUsd.Cmp(initialDiffUsd) > 0 {
			hasPositiveImpact = true
		}
		impactFactor := s.getAdjustedSwapImpactFactor(hasPositiveImpact)
		return getPriceImpactUsdForSameSideRebalance(
			initialDiffUsd,
			nextDiffUsd,
			impactFactor,
			impactExponentFactor,
		)
	} else {
		positiveImpactFactor, negativeImpactFactor := s.getAdjustedSwapImpactFactors()
		return getPriceImpactUsdForCrossoverRebalance(
			initialDiffUsd,
			nextDiffUsd,
			positiveImpactFactor,
			negativeImpactFactor,
			impactExponentFactor,
		)
	}
}

func getPriceImpactUsdForSameSideRebalance(initialDiffUsd, nextDiffUsd, impactFactor, impactExponentFactor *big.Int) *big.Int {

	hasPositiveImpact := false
	if nextDiffUsd.Cmp(initialDiffUsd) < 0 {
		hasPositiveImpact = true
	}
	deltaDiffUsd := diff(
		applyImpactFactor(initialDiffUsd, impactFactor, impactExponentFactor),
		applyImpactFactor(nextDiffUsd, impactFactor, impactExponentFactor),
	)

	return toSigned(deltaDiffUsd, hasPositiveImpact)
}

func getPriceImpactUsdForCrossoverRebalance(initialDiffUsd, nextDiffUsd, positiveImpactFactor, negativeImpactFactor, impactExponentFactor *big.Int) *big.Int {
	positiveImpactUsd := applyImpactFactor(initialDiffUsd, positiveImpactFactor, impactExponentFactor)
	negativeImpactUsd := applyImpactFactor(nextDiffUsd, negativeImpactFactor, impactExponentFactor)
	deltaDiffUsd := diff(positiveImpactUsd, negativeImpactUsd)
	isPositive := false
	if positiveImpactUsd.Cmp(negativeImpactUsd) > 0 {
		isPositive = true
	}
	return toSigned(deltaDiffUsd, isPositive)
}

func applyImpactFactor(diffUsd, impactFactor, impactExponentFactor *big.Int) *big.Int {
	exponentValue := applyExponentFactor(diffUsd, impactExponentFactor)
	return applyFactor(exponentValue, impactFactor)
}

func applyFactor(value, factor *big.Int) *big.Int {
	v, _ := mulDivF(value, factor, constants.BigPows[30])
	return v
}

func applyExponentFactor(floatValue, exponentFactor *big.Int) *big.Int {
	if floatValue.Cmp(constants.BigPows[30]) < 0 {
		return constants.BigZero
	}
	if exponentFactor.Cmp(constants.BigPows[30]) == 0 {
		return floatValue
	}
	weiValue := pow(floatToWei(floatValue), floatToWei(exponentFactor))

	return weiToFloat(weiValue)
}

func floatToWei(value *big.Int) *big.Int {
	return new(big.Int).Div(value, constants.BigPows[12])
}

func weiToFloat(value *big.Int) *big.Int {
	return new(big.Int).Mul(value, constants.BigPows[12])
}

func toSigned(a *big.Int, isPositive bool) *big.Int {
	if isPositive {
		return a
	}
	return new(big.Int).Neg(a)
}

func sumReturnUint256(a, b *big.Int) *big.Int {
	if b.Cmp(constants.BigZero) > 0 {
		return new(big.Int).Add(a, b)
	}
	return new(big.Int).Add(a, new(big.Int).Neg(b))
}

func diff(a, b *big.Int) *big.Int {
	if a.Cmp(b) > 0 {
		return new(big.Int).Sub(a, b)
	}
	return new(big.Int).Sub(b, a)
}

func roundUpMagnitudeDivision(a, b *big.Int) *big.Int {
	if a.Cmp(constants.BigZero) < 0 {
		new(big.Int).Div(new(big.Int).Add(new(big.Int).Sub(a, b), constants.BigOne), b)
	}
	return new(big.Int).Div(new(big.Int).Sub(new(big.Int).Add(a, b), constants.BigOne), b)
}

func (s *GmxV2State) getAdjustedSwapImpactFactor(isPositive bool) *big.Int {
	positiveImpactFactor, negativeImpactFactor := s.getAdjustedSwapImpactFactors()
	if isPositive {
		return positiveImpactFactor
	}
	return negativeImpactFactor
}

func (s *GmxV2State) getAdjustedSwapImpactFactors() (*big.Int, *big.Int) {
	positiveImpactFactor := s.SwapImpactFactorTrue
	negativeImpactFactor := s.SwapImpactFactorFalse

	if positiveImpactFactor.Cmp(negativeImpactFactor) == 1 {
		positiveImpactFactor = negativeImpactFactor
	}
	return positiveImpactFactor, negativeImpactFactor
}

func (s *GmxV2State) getPoolAmount(tokenIndex int) *big.Int {
	return s.PoolAmount[tokenIndex]
}

func (s *GmxV2State) getVirtualInventoryForSwaps(virtualMarketIdByte32 [32]byte) (bool, *big.Int, *big.Int) {
	if virtualMarketIdByte32 == constants.HashZero {
		return false, constants.BigTwo, constants.BigTwo
	}
	return true, s.VirtualInventoryForSwapsTrue, s.VirtualInventoryForSwapsFalse
}

func (s *GmxV2State) executionFee(count int, gasPrice *big.Int) *big.Int {
	gasPerSwap := s.EstimatedGasLimit
	estimatedGasLimit := new(big.Int).Add(s.SwapOrderGasLimitKey, new(big.Int).Mul(gasPerSwap, new(big.Int).SetUint64(uint64(count))))
	baseGasLimit := new(big.Int).Add(s.GasFeeBaseAmount, new(big.Int).Mul(s.GasFeePerOracle, new(big.Int).SetUint64(uint64(3+count))))
	multiplierFactor := s.MultiplierFactor
	gasLimit := new(big.Int).Add(baseGasLimit, applyFactor(estimatedGasLimit, multiplierFactor))

	return new(big.Int).Mul(gasPrice, gasLimit)
}
