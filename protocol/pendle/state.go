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
	MAX_MARKET_PROPORTION = new(big.Int).Div(new(big.Int).Mul(constants.BigPows[18], big.NewInt(96)), PERCENTAGE_DECIMALS) //(1e18 * 96) / 100
	NINE                  = big.NewInt(999)
	THOUSAND              = big.NewInt(1000)
	ONE                   = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil) //constants.BigPows[18]
	GUESS_RANGE_TWEAK     = new(big.Int).Div(new(big.Int).Mul(big.NewInt(5), ONE), PERCENTAGE_DECIMALS)
	THREEPOW              = new(big.Int).Exp(big.NewInt(10), big.NewInt(13), nil) //constants.BigPows[18]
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

type ApproxState struct {
	stage         *big.Int
	ranges        []*big.Int
	hardBounds    []*big.Int
	curGuess      *big.Int
	startingGuess *big.Int
	maxIteration  uint64
	eps           *big.Int
}

func (hc *pendleClient) marketMakers(chainId chain.ChainId) (*marketMakers, error) {
	allMarkets := &marketMakers{}
	for _, ep := range []string{"active", "inactive"} {
		url := hc.apiUrl.JoinPath("core", "v1", chainId.String(), "markets", ep)
		req, _ := http.NewRequest(http.MethodGet, url.String(), nil)
		res, err := hc.c.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()

		body, err := io.ReadAll(res.Body)
		if err != nil {
			return nil, err
		}

		var mm marketMakers
		if err := json.Unmarshal(body, &mm); err != nil {
			return nil, err
		}

		allMarkets.Markets = append(allMarkets.Markets, mm.Markets...)
	}
	return allMarkets, nil
}

func (s *pendleState) compute(baseIn bool, pt bool, input *big.Int) *big.Int {
	index := pyIndexCurrent(s.Index, s.ExchangeRate)
	if s.IsExpired {
		if pt && !baseIn {
			return assetToSy(index, input)
		}
		return constants.BigZero
	}

	readState := s.State
	blockTime := big.NewInt(time.Now().Unix())
	var output *big.Int
	comp := readState.getMarketPreCompute(blockTime, index)

	if comp == nil {
		return output
	}
	if baseIn {
		if pt {
			output = readState.tokenToPt(input, index, blockTime, comp)
		} else {
			output = readState.tokenToYt(input, index, blockTime, comp)
		}
	} else {
		if pt {
			output = readState.ptToToken(input, index, comp)
		} else {
			output = readState.ytToToken(input, index, comp)
		}
	}
	return output
}

func (s *readState) ptToToken(exactPtIn, index *big.Int, comp *MarketPreCompute) *big.Int {
	netPtToAccount := new(big.Int).Neg(exactPtIn)
	if s.TotalPt.Cmp(netPtToAccount) <= 0 {
		return constants.BigZero
	}
	netSyToAccount := s.calcSyIn(comp, index, netPtToAccount)
	if netSyToAccount.Sign() > 0 {
		return netSyToAccount
	}
	return constants.BigZero
}

func (s *readState) tokenToPt(exactSyIn, index, blockTime *big.Int, comp *MarketPreCompute) *big.Int {
	estimateAmount := s.estimateAmount(blockTime, exactSyIn, index, false)
	hardBound1 := guessMaxMin(comp, s.TotalPt)
	approx := initNoOffChain(estimateAmount, []*big.Int{constants.BigZero, hardBound1})

	if approx == nil {
		return constants.BigZero
	}
	for iter := uint64(0); iter < approx.maxIteration; iter++ { //
		guess := approx.curGuess

		netSyIn := s.calcSyIn(comp, index, guess)
		netSyIn = netSyIn.Neg(netSyIn)
		if netSyIn == nil || guess == nil {
			return constants.BigZero
		}
		if netSyIn.Cmp(exactSyIn) <= 0 {
			if isASmallerApproxB(netSyIn, exactSyIn, approx.eps) {
				return guess
			}
			approx = transitionUp(approx, false)
		} else {
			approx = transitionDown(approx, true)
		}
		if approx == nil {
			return constants.BigZero
		}
	}
	return constants.BigZero
}

func (s *readState) tokenToYt(exactSyIn, index, blockTime *big.Int, comp *MarketPreCompute) *big.Int {
	estimateAmount := s.estimateAmount(blockTime, exactSyIn, index, true)
	hardBound1 := calcSoftMaxPtIn(s.TotalPt, comp.totalAsset)
	approx := initNoOffChain(estimateAmount, []*big.Int{syToAsset(index, exactSyIn), hardBound1})

	if approx == nil {
		return constants.BigZero
	}
	for iter := uint64(0); iter < approx.maxIteration; iter++ {
		guess := approx.curGuess

		netSyOut := s.calcSyIn(comp, index, new(big.Int).Neg(guess)) //out
		if netSyOut == nil || guess == nil {
			return constants.BigZero
		}
		netSyToTokenizePt := assetToSyUp(index, guess)
		netSyToPull := new(big.Int).Sub(netSyToTokenizePt, netSyOut)
		if netSyToPull.Cmp(exactSyIn) <= 0 {
			if isASmallerApproxB(netSyToPull, exactSyIn, approx.eps) {
				return guess
			}
			approx = transitionUp(approx, false)
		} else {
			approx = transitionDown(approx, true)
		}
		if approx == nil {
			return constants.BigZero
		}
	}
	return constants.BigZero
}

func (s *readState) ytToToken(exactPtIn, index *big.Int, comp *MarketPreCompute) *big.Int {
	if s.TotalPt.Cmp(exactPtIn) <= 0 {
		return constants.BigZero
	}
	netSyToAccount := s.calcSyIn(comp, index, exactPtIn)
	netSyToAccount = netSyToAccount.Neg(netSyToAccount)
	if netSyToAccount.Sign() <= 0 {
		return constants.BigZero
	}
	amountPYToRedeems0 := syToAssetUp(index, netSyToAccount)
	amountPYToRedeems0 = amountPYToRedeems0.Sub(exactPtIn, amountPYToRedeems0)
	//syToUser = SYUtils.assetToSy(indexCurrent, amountPY)
	return assetToSy(index, amountPYToRedeems0)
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
	if netPtToAccount.Sign() > 0 {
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
	var netSyToAccount *big.Int
	if netAssetToAccount.Sign() < 0 {
		netSyToAccount = assetToSyUp(index, netAssetToAccount)
	} else {
		netSyToAccount = assetToSy(index, netAssetToAccount)
	}
	return netSyToAccount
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

	if res.rateScalar == nil || s.TotalPt.Sign() == 0 || res.totalAsset.Sign() == 0 {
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
	if rateScalar.Sign() <= 0 {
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

// func nextGuess(approx *ApproxParams, iter uint64) *big.Int {
// 	if iter == 0 && approx.guessOffchain.Sign() != 0 {
// 		return approx.guessOffchain
// 	}
// 	if approx.guessMin.Cmp(approx.guessMax) <= 0 {
// 		return calcMidpoint(approx)
// 	}
// 	return nil
// }

func calcSoftMaxPtIn(totalPt, totalAsset *big.Int) *big.Int {
	p := new(big.Int).Add(totalPt, totalAsset)
	p = mulDown(MAX_MARKET_PROPORTION, p)
	return p.Sub(p, totalPt)
}

func transitionDown(state *ApproxState, excludeGuessFromRange bool) *ApproxState {
	state.ranges[1] = state.curGuess
	if excludeGuessFromRange {
		state.ranges[1] = new(big.Int).Sub(state.ranges[1], constants.BigOne)
	}

	if state.stage.Sign() == 0 {
		state.stage = constants.BigOne
		state.curGuess = state.ranges[0]
	} else if state.stage == constants.BigOne {
		if state.curGuess == state.hardBounds[0] {
			return nil
		}
		var shouldExtend bool
		if state.curGuess == state.ranges[0] {
			shouldExtend = true
		}
		if !shouldExtend {
			state.stage = constants.BigTwo
			state = moveGuessToMiddle(state)
			return state
		}
		distToStartingGuess := new(big.Int).Sub(state.startingGuess, state.ranges[0])
		extendedLower := subWithLowerBound(state.ranges[0], distToStartingGuess, state.hardBounds[0])
		state.ranges[0] = extendedLower
		state.curGuess = extendedLower
	} else if state.stage == constants.BigTwo {
		state = moveGuessToMiddle(state)
	} else {
		return nil
	}
	return state
}

func moveGuessToMiddle(state *ApproxState) *ApproxState {
	if state.ranges[0].Cmp(state.ranges[1]) > 0 {
		return nil
	}
	state.curGuess = new(big.Int).Div(new(big.Int).Add(state.ranges[0], state.ranges[1]), constants.BigTwo)
	return state
}

//	enum ApproxStage {
//	    INITIAL,
//	    RANGE_SEARCHING,
//	    RESULT_FINDING
//	}
func transitionUp(state *ApproxState, excludeGuessFromRange bool) *ApproxState {
	state.ranges[0] = state.curGuess
	if excludeGuessFromRange {
		state.ranges[0] = new(big.Int).Add(state.ranges[0], constants.BigOne)
	}
	if state.stage.Sign() == 0 {
		state.stage = constants.BigOne
		state.curGuess = state.ranges[1]
	} else if state.stage == constants.BigOne {
		if state.curGuess == state.hardBounds[1] {
			return nil
		}
		var shouldExtend bool
		if state.curGuess == state.ranges[1] {
			shouldExtend = true
		}
		if !shouldExtend {
			state.stage = constants.BigTwo
			state = moveGuessToMiddle(state)
			return state
		}
		distFromStartingGuess := new(big.Int).Sub(state.ranges[1], state.startingGuess)
		extendedUpper := addWithUpperBound(state.ranges[1], distFromStartingGuess, state.hardBounds[1])
		state.ranges[1] = extendedUpper
		state.curGuess = extendedUpper
	} else if state.stage == constants.BigTwo {
		state = moveGuessToMiddle(state)
	} else {
		return nil
	}
	return state
}

// func scaleClamp(original, target, current *big.Int, approx *ApproxParams) *big.Int {
// 	o := new(big.Int).Mul(original, target)
// 	scaled := o.Div(o, current)
// 	if scaled.Cmp(approx.guessMax) >= 0 || scaled.Cmp(approx.guessMin) <= 0 {
// 		return calcMidpoint(approx)
// 	}
// 	return scaled
// }

// func calcMidpoint(approx *ApproxParams) *big.Int {
// 	a := new(big.Int).Add(approx.guessMin, approx.guessMax)
// 	return a.Div(a.Add(a, constants.BigOne), constants.BigTwo)
// }

func (s *readState) estimateAmount(blockTime, amountIn, index *big.Int, yt bool) *big.Int {
	timeToExpiry := new(big.Int).Sub(s.Expiry, blockTime)
	assetToPtRate := getExchangeRateFromImpliedRate(s.LastLnImpliedRate, timeToExpiry)
	ptToAssetRate := divDown(ONE, assetToPtRate)
	ytToAssetRate := new(big.Int).Sub(ONE, ptToAssetRate)
	//forYT SY
	exactAssetIn := syToAsset(index, amountIn)
	var estimatedAmountOut *big.Int
	if yt {
		//forYT
		estimatedAmountOut = divDown(exactAssetIn, ytToAssetRate)
	} else {
		//forPT
		estimatedAmountOut = divDown(exactAssetIn, ptToAssetRate)
	}

	return estimatedAmountOut
}

func initNoOffChain(estimation *big.Int, hardBounds []*big.Int) *ApproxState {
	if hardBounds[0].Cmp(hardBounds[1]) > 0 {
		return nil
	}
	startingGuess := clamp(estimation, hardBounds[0], hardBounds[1])
	rangesLower := mulDown(startingGuess, new(big.Int).Sub(ONE, GUESS_RANGE_TWEAK))
	if rangesLower.Cmp(hardBounds[0]) < 0 {
		rangesLower = hardBounds[0]
	}
	rangesUpper := mulDown(startingGuess, new(big.Int).Add(ONE, GUESS_RANGE_TWEAK))
	if rangesUpper.Cmp(hardBounds[1]) > 0 {
		rangesUpper = hardBounds[1]
	}
	return &ApproxState{
		stage:         constants.BigZero, //INITIAL
		ranges:        []*big.Int{rangesLower, rangesUpper},
		hardBounds:    hardBounds,
		curGuess:      startingGuess,
		startingGuess: startingGuess,
		maxIteration:  uint64(30),
		eps:           THREEPOW,
	}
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
