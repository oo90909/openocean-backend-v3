package pendle

import (
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"time"

	"backend.v3/abis/generated/pendle"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var (
	IMPLIED_RATE_TIME     = big.NewInt(31536000) // 365 * 86400
	PERCENTAGE_DECIMALS   = big.NewInt(100)
	MAX_MARKET_PROPORTION = new(big.Int).Mul(constants.BigPows[18], big.NewInt(96)) //(1e18 * 96) / 100
	NINE                  = big.NewInt(999)
	THOUSAND              = big.NewInt(1000)
	ONE                   = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil) //constants.BigPows[18]
	FOURPOW               = new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil) //constants.BigPows[18]
)

type marketMakers struct {
	Markets []markets `json:"markets"`
}

type markets struct {
	Address         string `json:"address"`
	Pt              string `json:"pt"`
	Yt              string `json:"yt"`
	Sy              string `json:"sy"`
	UnderlyingAsset string `json:"underlyingAsset"`
	Expiry          string `json:"expiry"`
}

type pendleClient struct {
	c      *http.Client
	apiUrl *url.URL
}

type readState struct {
	TotalPt           *big.Int `json:"pt"`
	TotalSy           *big.Int `json:"sy"`
	TotalLp           *big.Int `json:"lp"`
	ScalarRoot        *big.Int `json:"sr"`
	Expiry            *big.Int `json:"exp"`
	LnFeeRateRoot     *big.Int `json:"lf"`
	ReserveFeePercent *big.Int `json:"rf"`
	LastLnImpliedRate *big.Int `json:"llir"`
}

type pendleState struct {
	State        *readState `json:"rs"`
	Index        *big.Int   `json:"index"`
	ExchangeRate *big.Int   `json:"er"`
	IsExpired    bool       `json:"e"`
}

type MarketPreCompute struct {
	rateScalar *big.Int
	totalAsset *big.Int
	rateAnchor *big.Int
	feeRate    *big.Int
}

type ApproxParams struct {
	guessMin      *big.Int
	guessMax      *big.Int
	guessOffchain *big.Int
	maxIteration  uint64
	eps           *big.Int
}

func (hc *pendleClient) marketMakers(chainId chain.ChainId) (*marketMakers, error) {
	u := hc.apiUrl.JoinPath("core", "v1", chainId.String(), "markets", "active")
	q := u.Query()
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	res, err := hc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var mm marketMakers
	err = json.Unmarshal(data, &mm)
	if err != nil {
		return nil, err
	}

	return &mm, nil
}

func (s *pendleState) compute(baseIn bool, input *big.Int) *big.Int {
	if s.IsExpired {
		return constants.BigZero
	}

	readState := s.State
	index := pyIndexCurrent(s.Index, s.ExchangeRate)
	blockTime := big.NewInt(time.Now().Unix())
	var output *big.Int
	comp := readState.getMarketPreCompute(blockTime, index)

	if comp == nil {
		return output
	}

	if baseIn {
		approx := new(ApproxParams)
		approx.eps = FOURPOW
		approx.guessMin = constants.BigZero
		approx.guessOffchain = constants.BigZero
		approx.maxIteration = 256
		output = readState.tokenToPt(input, index, approx, comp)
	} else {
		output = readState.ptToToken(input, index, comp)
	}
	return output
}

func (s *readState) ptToToken(exactPtIn, index *big.Int, comp *MarketPreCompute) *big.Int {
	netPtToAccount := new(big.Int).Neg(exactPtIn)
	if s.TotalPt.Cmp(netPtToAccount) <= 0 {
		return constants.BigZero
	}
	netSyToAccount := s.calcSyIn(comp, index, netPtToAccount)
	if netSyToAccount.Cmp(constants.BigZero) > 0 {
		return netSyToAccount
	}
	return constants.BigZero
}

func (s *readState) tokenToPt(exactSyIn, index *big.Int, approx *ApproxParams, comp *MarketPreCompute) *big.Int {
	approx.guessMax = guessMaxMin(comp, s.TotalPt)
	if approx.guessMax == nil {
		return constants.BigZero
	}

	for iter := uint64(0); iter < approx.maxIteration; iter++ {
		guess := nextGuess(approx, iter)

		netSyIn := s.calcSyIn(comp, index, unt256ToInt256(guess))
		if netSyIn == nil || guess == nil {
			return constants.BigZero
		}
		if netSyIn.Cmp(exactSyIn) <= 0 {
			if isASmallerApproxB(netSyIn, exactSyIn, approx.eps) {
				return guess
			}
			approx.guessMin = guess
		} else {
			approx.guessMax = new(big.Int).Sub(guess, constants.BigOne)
		}
	}
	return constants.BigZero
}

func guessMaxMin(comp *MarketPreCompute, totalPt *big.Int) *big.Int {
	logitP := exp(mulDown(new(big.Int).Sub(comp.feeRate, comp.rateAnchor), comp.rateScalar))
	if logitP == nil {
		return nil
	}
	proportion := divDown(logitP, new(big.Int).Add(logitP, ONE))
	numerator := mulDown(proportion, new(big.Int).Add(totalPt, comp.totalAsset))
	maxPtOut := new(big.Int).Sub(totalPt, numerator)
	maxPtOut = int256ToUint256(maxPtOut)
	maxPtOut = maxPtOut.Div(maxPtOut.Mul(maxPtOut, NINE), THOUSAND)
	if maxPtOut.Cmp(abi.MaxUint256) > 0 {
		return abi.MaxUint256
	}
	return maxPtOut
}

func pyIndexCurrent(pyIndexStored, exchangeRate *big.Int) *big.Int {
	if pyIndexStored.Cmp(exchangeRate) > 0 {
		return pyIndexStored
	}
	return exchangeRate
}
func (s *readState) calcSyIn(comp *MarketPreCompute, index, netPtToAccount *big.Int) *big.Int {
	preFeeExchangeRate := getExchangeRate(
		s.TotalPt,
		comp.totalAsset,
		comp.rateScalar,
		comp.rateAnchor,
		netPtToAccount,
	)
	if preFeeExchangeRate == nil {
		return constants.BigZero
	}
	preFeeAssetToAccount := new(big.Int).Neg(divDown(netPtToAccount, preFeeExchangeRate))
	fee := comp.feeRate
	if netPtToAccount.Cmp(constants.BigZero) > 0 {
		postFeeExchangeRate := divDown(preFeeExchangeRate, fee)
		if postFeeExchangeRate.Cmp(ONE) < 0 {
			return constants.BigZero
		}
		fee = mulDown(preFeeAssetToAccount, new(big.Int).Sub(ONE, fee))
	} else {
		pa := new(big.Int).Mul(preFeeAssetToAccount, new(big.Int).Sub(ONE, fee))
		fee = pa.Neg(pa.Div(pa, fee))
	}
	netAssetToAccount := preFeeAssetToAccount.Sub(preFeeAssetToAccount, fee)
	netSyToAccount := assetToSyUp(index, netAssetToAccount) //netSyToAccount
	if netAssetToAccount.Cmp(constants.BigZero) < 0 {
		netSyToAccount = assetToSy(index, netAssetToAccount)
	}
	return netSyToAccount.Abs(netSyToAccount)
}

func getExchangeRate(totalPt, totalAsset, rateScalar, rateAnchor, netPtToAccount *big.Int) *big.Int {
	numerator := subNoNeg(totalPt, netPtToAccount)
	if numerator == nil {
		return nil
	}
	proportion := divDown(numerator, new(big.Int).Add(totalPt, totalAsset))
	if proportion.Cmp(MAX_MARKET_PROPORTION) > 0 {
		return nil
	}
	lnProportion := logProportion(proportion)
	if lnProportion == nil {
		return nil
	}
	exchangeRate := new(big.Int).Add(divDown(lnProportion, rateScalar), rateAnchor)
	if exchangeRate.Cmp(ONE) < 0 {
		return nil
	}
	return exchangeRate
}

func (s *readState) getMarketPreCompute(blockTime, index *big.Int) *MarketPreCompute {
	timeToExpiry := new(big.Int).Sub(s.Expiry, blockTime)

	res := new(MarketPreCompute)
	res.rateScalar = getRateScalar(s.ScalarRoot, timeToExpiry)
	res.totalAsset = syToAsset(index, s.TotalSy)

	if res.rateScalar == nil || s.TotalPt.Cmp(constants.BigZero) == 0 || res.totalAsset.Cmp(constants.BigZero) == 0 {
		return nil
	}
	res.rateAnchor = getRateAnchor(
		s.TotalPt,
		s.LastLnImpliedRate,
		res.totalAsset,
		res.rateScalar,
		timeToExpiry,
	)
	if res.rateAnchor == nil {
		return nil
	}
	res.feeRate = getExchangeRateFromImpliedRate(s.LnFeeRateRoot, timeToExpiry)
	if res.feeRate == nil {
		return nil
	}
	return res
}

func syToAsset(index, syAmount *big.Int) *big.Int {
	return new(big.Int).Div(new(big.Int).Mul(syAmount, index), ONE)
}

func getRateScalar(scalarRoot, timeToExpiry *big.Int) *big.Int {
	rateScalar := new(big.Int).Div(new(big.Int).Mul(scalarRoot, IMPLIED_RATE_TIME), timeToExpiry)
	if rateScalar.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	return rateScalar
}

func getRateAnchor(totalPt, lastLnImpliedRate, totalAsset, rateScalar, timeToExpiry *big.Int) *big.Int {
	newExchangeRate := getExchangeRateFromImpliedRate(lastLnImpliedRate, timeToExpiry)
	if newExchangeRate == nil || newExchangeRate.Cmp(ONE) < 0 {
		return nil
	}

	proportion := divDown(totalPt, new(big.Int).Add(totalPt, totalAsset))
	lnProportion := logProportion(proportion)
	rateAnchor := newExchangeRate.Sub(newExchangeRate, divDown(lnProportion, rateScalar))
	return rateAnchor
}

func getExchangeRateFromImpliedRate(lnImpliedRate, timeToExpiry *big.Int) *big.Int {
	rt := new(big.Int).Div(new(big.Int).Mul(lnImpliedRate, timeToExpiry), IMPLIED_RATE_TIME)
	return exp(rt)
}

func nextGuess(approx *ApproxParams, iter uint64) *big.Int {
	if iter == 0 && approx.guessOffchain.Cmp(constants.BigZero) != 0 {
		return approx.guessOffchain
	}
	if approx.guessMin.Cmp(approx.guessMax) <= 0 {
		return new(big.Int).Div(new(big.Int).Add(approx.guessMin, approx.guessMax), constants.BigTwo)
	}
	return nil
}

func fromPendleState(ms *pendle.MarketState) *readState {
	return &readState{
		TotalPt:           ms.TotalPt,
		TotalSy:           ms.TotalSy,
		TotalLp:           ms.TotalLp,
		ScalarRoot:        ms.ScalarRoot,
		Expiry:            ms.Expiry,
		LnFeeRateRoot:     ms.LnFeeRateRoot,
		ReserveFeePercent: ms.ReserveFeePercent,
		LastLnImpliedRate: ms.LastLnImpliedRate,
	}
}
