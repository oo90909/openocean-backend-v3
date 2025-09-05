package ekubo

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"time"

	"backend.v3/constants"
	ekubomath "backend.v3/protocol/ekubo/math"
	"backend.v3/protocol/ekubo/math/twamm"

	"backend.v3/abis/generated/ekubo"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

const minTickSpacingsPerPool uint32 = 2
const invalidTickNumber int32 = math.MinInt32

type poolKeys = []poolData

type poolData struct {
	CoreAddress common.Address `json:"core_address"`
	PoolId      string         `json:"pool_id"`
	Token0      common.Address `json:"token0"`
	Token1      common.Address `json:"token1"`
	Fee         string         `json:"fee"`
	TickSpacing uint32         `json:"tick_spacing"`
	Extension   common.Address `json:"extension"`
	Config      string         `json:"config"`
}

type ekuboClient struct {
	c      *http.Client
	apiUrl *url.URL
}

func (c *ekuboClient) poolKeys() (*poolKeys, error) {
	u := c.apiUrl.JoinPath("v1", "poolKeys")
	q := u.Query()
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	res, err := c.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var pks poolKeys
	err = json.Unmarshal(data, &pks)
	if err != nil {
		return nil, err
	}

	return &pks, nil
}

type ekuboState struct {
	ExtensionType ExtensionType        `json:"et"`
	Base          *ekuboBaseState      `json:"b,omitempty"`
	FullRange     *ekuboFullRangeState `json:"f,omitempty"`
	Twamm         *ekuboTwammState     `json:"t,omitempty"`
}

func (s *ekuboState) compute(amount *big.Int, isToken1 bool, fee uint64, tickSpacing uint32) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()
	switch s.ExtensionType {
	case ExtensionTypeBase:
		output, _ = s.Base.compute(amount, isToken1, fee)
	case ExtensionTypeMevResist:
		output = s.Base.computeMevResist(amount, isToken1, fee, tickSpacing)
	case ExtensionTypeFullRange, ExtensionTypeOracle:
		output = s.FullRange.compute(amount, isToken1, fee)
	case ExtensionTypeTwamm:
		output = s.Twamm.compute(amount, isToken1, fee)
	default:
		output = constants.BigZero
	}
	return output
}

type ekuboBaseState struct {
	SqrtRatio       *big.Int          `json:"sr"`
	Liquidity       *big.Int          `json:"lq"`
	ActiveTickIndex int               `json:"ati"`
	SortedTicks     []ekubo.TickDelta `json:"st"`
	TickBounds      [2]int32          `json:"tb"`
	ActiveTick      int32             `json:"at"`
}

type nextInitializedTick struct {
	Tick      *ekubo.TickDelta
	index     int
	sqrtRatio *big.Int
}

func (s *ekuboBaseState) compute(amount *big.Int, isToken1 bool, fee uint64) (*big.Int, *big.Int) {
	sqrtRatio := new(big.Int).Set(s.SqrtRatio)
	liquidity := new(big.Int).Set(s.Liquidity)
	activeTickIndex := s.ActiveTickIndex

	isIncreasing := ekubomath.IsPriceIncreasing(amount, isToken1)

	var sqrtRatioLimit *big.Int
	if isIncreasing {
		sqrtRatioLimit = ekubomath.MaxSqrtRatio
	} else {
		sqrtRatioLimit = ekubomath.MinSqrtRatio
	}

	calculatedAmount := new(big.Int)
	feesPaid := new(big.Int)
	var initializedTicksCrossed uint32 = 0
	amountRemaining := new(big.Int).Set(amount)

	for amountRemaining.Sign() != 0 && sqrtRatio.Cmp(sqrtRatioLimit) != 0 {
		var nextInitTick *nextInitializedTick
		if isIncreasing {
			nextTickIndex := activeTickIndex + 1
			if nextTickIndex < len(s.SortedTicks) {
				tick := &s.SortedTicks[nextTickIndex]
				nextInitTick = &nextInitializedTick{
					Tick:      tick,
					index:     nextTickIndex,
					sqrtRatio: ekubomath.ToSqrtRatio(tick.Number),
				}
			}
		} else if activeTickIndex != -1 {
			tick := &s.SortedTicks[activeTickIndex]
			nextInitTick = &nextInitializedTick{
				Tick:      tick,
				index:     activeTickIndex,
				sqrtRatio: ekubomath.ToSqrtRatio(tick.Number),
			}
		}

		var stepSqrtRatioLimit *big.Int
		if nextInitTick == nil {
			stepSqrtRatioLimit = sqrtRatioLimit
		} else {
			nextRatio := nextInitTick.sqrtRatio
			if (nextRatio.Cmp(sqrtRatioLimit) == -1) == isIncreasing {
				stepSqrtRatioLimit = nextRatio
			} else {
				stepSqrtRatioLimit = sqrtRatioLimit
			}
		}

		step, err := ekubomath.ComputeStep(
			sqrtRatio,
			liquidity,
			stepSqrtRatioLimit,
			amountRemaining,
			isToken1,
			fee,
		)
		if err != nil {
			return constants.BigZero, nil
		}

		amountRemaining.Sub(amountRemaining, step.ConsumedAmount)
		calculatedAmount.Add(calculatedAmount, step.CalculatedAmount)
		feesPaid.Add(feesPaid, step.FeeAmount)
		sqrtRatio = step.SqrtRatioNext

		if nextInitTick != nil {
			tickIndex := nextInitTick.index
			if sqrtRatio.Cmp(nextInitTick.sqrtRatio) == 0 {
				if isIncreasing {
					activeTickIndex = tickIndex
				} else {
					activeTickIndex = tickIndex - 1
				}

				initializedTicksCrossed += 1

				liquidityDelta := nextInitTick.Tick.LiquidityDelta
				liquidityDeltaAbs := new(big.Int).Abs(liquidityDelta)
				if (liquidityDelta.Sign() == 1) == isIncreasing {
					liquidity.Add(liquidity, liquidityDeltaAbs)
				} else {
					liquidity.Sub(liquidity, liquidityDeltaAbs)
				}
			}
		}
	}
	return calculatedAmount, sqrtRatio
}

func (s *ekuboBaseState) computeMevResist(amount *big.Int, isToken1 bool, fee uint64, tickSpacing uint32) *big.Int {
	out, sqrtRatio := s.compute(amount, isToken1, fee)
	if out.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}
	lastTick := s.ActiveTick
	tickAfterSwap := ekubomath.ApproximateSqrtRatioToTick(sqrtRatio)

	approximateFeeMultiplier := math.Abs(float64(tickAfterSwap-lastTick)) / float64(tickSpacing)

	fixedPointAdditionalFee := uint64(min(math.Round(approximateFeeMultiplier*float64(fee)), math.MaxUint64))

	if fixedPointAdditionalFee == 0 {
		return out
	}

	calculatedAmount := out

	if amount.Sign() >= 0 {
		// exact input, remove the additional fee from the output
		calculatedAmount.Sub(calculatedAmount, ekubomath.ComputeFee(calculatedAmount, fixedPointAdditionalFee))
	} else {
		// exact output, add the additional fee to the output
		inputAmountFee := ekubomath.ComputeFee(calculatedAmount, fee)
		inputAmount := new(big.Int).Sub(calculatedAmount, inputAmountFee)

		bf, err := ekubomath.AmountBeforeFee(inputAmount, fixedPointAdditionalFee)
		if err != nil {
			return constants.BigZero
		}
		calculatedAmount.Add(calculatedAmount, bf.Sub(bf, inputAmount))
	}

	return calculatedAmount
}

func NearestInitializedTickIndex(sortedTicks []ekubo.TickDelta, tickNumber int32) int {
	idx, found := slices.BinarySearchFunc(sortedTicks, tickNumber, func(tick ekubo.TickDelta, tickNumber int32) int {
		return cmp.Compare(tick.Number, tickNumber)
	})

	if !found {
		idx--
	}

	return idx
}

func (s *ekuboBaseState) AddLiquidityCutoffs() {
	currentLiquidity := new(big.Int)
	belowActiveTick := true
	var activeTickIndex int

	// The liquidity added/removed by out-of-range initialized ticks (i.e. lower than the min checked tick number)
	liquidityDeltaMin := new(big.Int)

	for i, tick := range s.SortedTicks {
		if belowActiveTick && s.ActiveTick < tick.Number {
			belowActiveTick = false

			activeTickIndex = i - 1

			liquidityDeltaMin.Sub(s.Liquidity, currentLiquidity)

			// We now need to switch to tracking the liquidity that needs to be cut off at the max checked tick number, therefore reset to the actual liquidity
			currentLiquidity.Set(s.Liquidity)
		}

		currentLiquidity.Add(currentLiquidity, tick.LiquidityDelta)
	}

	if belowActiveTick {
		activeTickIndex = len(s.SortedTicks) - 1
		liquidityDeltaMin.Sub(s.Liquidity, currentLiquidity)
		currentLiquidity.Set(s.Liquidity)
	}

	s.ActiveTickIndex = activeTickIndex

	s.UpdateTick(s.TickBounds[0], liquidityDeltaMin, false, true)
	s.UpdateTick(s.TickBounds[1], currentLiquidity, true, true)
}

func (s *ekuboBaseState) UpdateTick(updatedTickNumber int32, liquidityDelta *big.Int, upper, forceInsert bool) {
	ticks := s.SortedTicks

	liquidityDelta = new(big.Int).Set(liquidityDelta)
	if upper {
		liquidityDelta.Neg(liquidityDelta)
	}

	nearestTickIndex := NearestInitializedTickIndex(ticks, updatedTickNumber)

	var (
		nearestTick       *ekubo.TickDelta
		nearestTickNumber = invalidTickNumber
	)

	if nearestTickIndex != -1 {
		nearestTick = &ticks[nearestTickIndex]
		nearestTickNumber = nearestTick.Number
	}

	newTickReferenced := nearestTickNumber != updatedTickNumber

	if newTickReferenced {
		if !forceInsert && nearestTickIndex == -1 {
			delta := ticks[0].LiquidityDelta
			delta.Add(delta, liquidityDelta)
		} else if !forceInsert && nearestTickIndex == len(ticks)-1 {
			delta := ticks[len(ticks)-1].LiquidityDelta
			delta.Add(delta, liquidityDelta)
		} else {
			insertIdx := nearestTickIndex + 1

			s.SortedTicks = slices.Insert(ticks, insertIdx, ekubo.TickDelta{
				Number:         updatedTickNumber,
				LiquidityDelta: liquidityDelta,
			})

			if s.ActiveTick >= updatedTickNumber {
				s.ActiveTickIndex++
			}
		}
	} else {
		newDelta := new(big.Int).Add(nearestTick.LiquidityDelta, liquidityDelta)

		if newDelta.Sign() == 0 && !slices.Contains(s.TickBounds[:], nearestTickNumber) {
			s.SortedTicks = slices.Delete(ticks, nearestTickIndex, nearestTickIndex+1)

			if s.ActiveTick >= updatedTickNumber {
				s.ActiveTickIndex--
			}
		} else {
			nearestTick.LiquidityDelta = newDelta
		}
	}
}

type ekuboFullRangeState struct {
	SqrtRatio *big.Int `json:"sr"`
	Liquidity *big.Int `json:"lq"`
}

func (s *ekuboFullRangeState) compute(amount *big.Int, isToken1 bool, fee uint64) *big.Int {
	out, _, err := s.quoteWithLimitAndOverride(amount, isToken1, fee, nil, nil)
	if err != nil {
		return constants.BigZero
	}
	return out
}

func (s *ekuboFullRangeState) quoteWithLimitAndOverride(amount *big.Int, isToken1 bool, fee uint64, sqrtRatioLimit *big.Int, overrideState *ekuboFullRangeState) (*big.Int, *ekuboFullRangeState, error) {
	state := &ekuboFullRangeState{}
	if overrideState == nil {
		*state = *s
	} else {
		*state = *overrideState
	}

	sqrtRatio := state.SqrtRatio

	isIncreasing := ekubomath.IsPriceIncreasing(amount, isToken1)

	if sqrtRatioLimit == nil {
		if isIncreasing {
			sqrtRatioLimit = ekubomath.MaxSqrtRatio
		} else {
			sqrtRatioLimit = ekubomath.MinSqrtRatio
		}
	}

	step, err := ekubomath.ComputeStep(
		sqrtRatio,
		state.Liquidity,
		sqrtRatioLimit,
		amount,
		isToken1,
		fee,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("swap step computation: %w", err)
	}
	state.SqrtRatio = step.SqrtRatioNext

	return step.CalculatedAmount, state, nil
}

type ekuboTwammState struct {
	FullRangeState     *ekuboFullRangeState `json:"frs"`
	Token0SaleRate     *big.Int             `json:"t0sr"`
	Token1SaleRate     *big.Int             `json:"t1sr"`
	LastExecutionTime  uint64               `json:"let"`
	VirtualOrderDeltas []TwammSaleRateDelta `json:"vod,omitempty"`
}
type TwammSaleRateDelta struct {
	Time           uint64   `json:"t"`
	SaleRateDelta0 *big.Int `json:"s0"`
	SaleRateDelta1 *big.Int `json:"s1"`
}

func (s *ekuboTwammState) compute(amount *big.Int, isToken1 bool, fee uint64) *big.Int {
	estimateTimestamp := uint64(time.Now().Unix()) + 12
	currentTime := max(estimateTimestamp, s.LastExecutionTime)

	nextSqrtRatio := s.FullRangeState.SqrtRatio
	token0SaleRate, token1SaleRate := new(big.Int).Set(s.Token0SaleRate), new(big.Int).Set(s.Token1SaleRate)
	lastExecutionTime := s.LastExecutionTime

	virtualOrderDeltaTimesCrossed := int64(0)
	nextSaleRateDeltaIndex := slices.IndexFunc(s.VirtualOrderDeltas, func(srd TwammSaleRateDelta) bool {
		return srd.Time > lastExecutionTime
	})
	if nextSaleRateDeltaIndex == -1 {
		nextSaleRateDeltaIndex = math.MaxInt
	}

	var fullRangeStateOverride *ekuboFullRangeState

	for lastExecutionTime != currentTime {
		var saleRateDelta *TwammSaleRateDelta
		nextExecutionTime := currentTime

		if nextSaleRateDeltaIndex < len(s.VirtualOrderDeltas) {
			saleRateDelta = &s.VirtualOrderDeltas[nextSaleRateDeltaIndex]
			if nextExecutionTime > saleRateDelta.Time {
				nextExecutionTime = saleRateDelta.Time
			}
		}

		timeElapsed := nextExecutionTime - lastExecutionTime
		if timeElapsed > uint64(math.MaxUint32) {
			return constants.BigZero
		}

		timeElapsedBig := new(big.Int).SetUint64(timeElapsed)

		amount0 := new(big.Int).Rsh(new(big.Int).Mul(token0SaleRate, timeElapsedBig), 32)
		amount1 := new(big.Int).Rsh(new(big.Int).Mul(token1SaleRate, timeElapsedBig), 32)

		if amount0.Sign() == 1 && amount1.Sign() == 1 {
			currentSqrtRatio := nextSqrtRatio
			if currentSqrtRatio.Cmp(ekubomath.MinSqrtRatio) == -1 {
				currentSqrtRatio = ekubomath.MinSqrtRatio
			} else if currentSqrtRatio.Cmp(ekubomath.MaxSqrtRatio) == 1 {
				currentSqrtRatio = ekubomath.MaxSqrtRatio
			}

			nextSqrtRatio = twamm.CalculateNextSqrtRatio(
				currentSqrtRatio,
				s.FullRangeState.Liquidity,
				token0SaleRate,
				token1SaleRate,
				uint32(timeElapsed),
				fee,
			)

			var (
				amount   *big.Int
				isToken1 bool
			)
			if currentSqrtRatio.Cmp(nextSqrtRatio) == -1 {
				amount, isToken1 = amount1, true
			} else {
				amount, isToken1 = amount0, false
			}

			_, state, err := s.FullRangeState.quoteWithLimitAndOverride(amount, isToken1, fee, nextSqrtRatio, fullRangeStateOverride)
			if err != nil {
				return constants.BigZero
			}

			fullRangeStateOverride = state
		} else if amount0.Sign() == 1 || amount1.Sign() == 1 {
			var (
				amount   *big.Int
				isToken1 bool
			)
			if amount0.Sign() != 0 {
				amount, isToken1 = amount0, false
			} else {
				amount, isToken1 = amount1, true
			}

			_, state, err := s.FullRangeState.quoteWithLimitAndOverride(amount, isToken1, fee, nil, fullRangeStateOverride)
			if err != nil {
				return constants.BigZero
			}

			fullRangeStateOverride = state

			nextSqrtRatio = fullRangeStateOverride.SqrtRatio
		}

		if saleRateDelta != nil {
			if saleRateDelta.Time == nextExecutionTime {
				token0SaleRate.Add(token0SaleRate, saleRateDelta.SaleRateDelta0)
				token1SaleRate.Add(token1SaleRate, saleRateDelta.SaleRateDelta1)

				nextSaleRateDeltaIndex++
				virtualOrderDeltaTimesCrossed++
			}
		}

		lastExecutionTime = nextExecutionTime
	}

	out, _, err := s.FullRangeState.quoteWithLimitAndOverride(amount, isToken1, fee, nil, fullRangeStateOverride)
	if err != nil {
		return constants.BigZero
	}
	return out
}

func normalizeTwammState(raw any) *ekuboTwammState {
	raws := raw.([]any)
	var s ekubo.PoolState
	abi.ConvertType(raws[0], &s)

	state := &ekuboTwammState{
		FullRangeState: &ekuboFullRangeState{
			SqrtRatio: ekubomath.FloatSqrtRatioToFixed(s.SqrtRatio),
			Liquidity: s.Liquidity,
		},
		Token0SaleRate:    s.SaleRateToken0,
		Token1SaleRate:    s.SaleRateToken1,
		LastExecutionTime: s.LastVirtualOrderExecutionTime.Uint64(),
	}
	var virtualOrderDeltas []TwammSaleRateDelta
	for _, srd := range s.SaleRateDeltas {
		virtualOrderDeltas = append(virtualOrderDeltas, TwammSaleRateDelta{
			Time:           srd.Time.Uint64(),
			SaleRateDelta0: srd.SaleRateDelta0,
			SaleRateDelta1: srd.SaleRateDelta1,
		})
	}
	state.VirtualOrderDeltas = virtualOrderDeltas
	return state
}

func normalizeBaseState(raw any) *ekuboBaseState {
	raws := raw.([]any)
	var qs []ekubo.QuoteData
	abi.ConvertType(raws[0], &qs)
	s := qs[0]
	state := &ekuboBaseState{
		SqrtRatio:       ekubomath.FloatSqrtRatioToFixed(s.SqrtRatio),
		Liquidity:       s.Liquidity,
		ActiveTickIndex: NearestInitializedTickIndex(s.Ticks, s.Tick),
		ActiveTick:      s.Tick,
		SortedTicks:     s.Ticks,
		TickBounds:      [2]int32{s.MinTick, s.MaxTick},
	}
	state.AddLiquidityCutoffs()
	return state
}

func normalizeFullRangeState(raw any) *ekuboFullRangeState {
	raws := raw.([]any)
	var qs []ekubo.QuoteData
	abi.ConvertType(raws[0], &qs)
	s := qs[0]
	state := &ekuboFullRangeState{
		SqrtRatio: ekubomath.FloatSqrtRatioToFixed(s.SqrtRatio),
		Liquidity: s.Liquidity,
	}
	return state
}
