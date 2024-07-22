package maverick

import (
	"math"
	"math/big"

	"backend.v3/abis/generated/maverick"
	"backend.v3/constants"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/core/types"
)

func newDelta2(amount *big.Int, tokenAIn bool, tickLimit int32) *Delta {
	return &Delta{
		DeltaInBinInternal: constants.BigZero,
		DeltaInErc:         constants.BigZero,
		DeltaOutErc:        constants.BigZero,
		Excess:             new(big.Int).Set(amount),
		TokenAIn:           tokenAIn,
		EndSqrtPrice:       constants.BigZero,
		SqrtPriceLimit:     constants.BigZero,
		SqrtLowerTickPrice: constants.BigZero,
		SqrtUpperTickPrice: constants.BigZero,
		SqrtPrice:          constants.BigZero,
		TickLimit:          tickLimit,
		FractionalPart:     constants.BigZero,
	}
}

func (d *Delta) pastMaxTick(tick int32) bool {
	if d.TokenAIn {
		d.SwappedToMaxPrice = d.TickLimit < tick
	} else {
		d.SwappedToMaxPrice = d.TickLimit > tick
	}
	if d.SwappedToMaxPrice {
		d.Excess = new(big.Int)
		d.SkipCombine = true
	}
	return d.SwappedToMaxPrice
}

func (d *Delta) computeEndPrice(nd *Delta, liquidity *big.Int) {
	endSqrtPrice := divDown(nd.DeltaInBinInternal, liquidity)
	if d.TokenAIn {
		endSqrtPrice = endSqrtPrice.Add(endSqrtPrice, d.SqrtPrice)
	} else {
		endSqrtPrice = endSqrtPrice.Add(endSqrtPrice, inv(d.SqrtPrice))
	}
	if !d.TokenAIn {
		endSqrtPrice = inv(endSqrtPrice)
	}
	nd.FractionalPart = bigMin(
		constants.BigPows[8],
		divDown(
			clip(endSqrtPrice, d.SqrtLowerTickPrice),
			new(big.Int).Mul(constants.BigPows[10], new(big.Int).Sub(d.SqrtUpperTickPrice, d.SqrtLowerTickPrice)),
		),
	)
}

type v2Bin struct {
	MergeBinBalance *big.Int `json:"mbb"`
	TickBalance     *big.Int `json:"tb"`
	TotalSupply     *big.Int `json:"ts"`
	Kind            uint8    `json:"k"`
	Tick            int32    `json:"t"`
	MergeId         uint32   `json:"mid"`
}

type v2Bins map[uint32]v2Bin

type v2Tick struct {
	ReserveA     *big.Int  `json:"rsv0"`
	ReserveB     *big.Int  `json:"rsv1"`
	TotalSupply  *big.Int  `json:"ts"`
	BinIdsByTick [4]uint32 `json:"binIds"`
}

type v2Ticks map[int32]v2Tick

type maverickV2State struct {
	ReserveA         *big.Int `json:"rsvA"`
	ReserveB         *big.Int `json:"rsvB"`
	LastTwa          *big.Int `json:"twa"`
	LastLogPrice     *big.Int `json:"llp"`
	LastTimestamp    *big.Int `json:"lts"`
	ActiveTick       int32    `json:"tick"`
	BinCounter       uint32   `json:"bc"`
	ProtocolFeeRatio *big.Int `json:"pf"`
	Bins             v2Bins   `json:"bins"`
	Ticks            v2Ticks  `json:"ticks"`

	Fees        []*big.Int `json:"fees"`
	Lookback    *big.Int   `json:"lb"`
	TickSpacing *big.Int   `json:"ts"`
}

func (s *maverickV2State) compute(from, to token.Token, input *big.Int) (output *big.Int) {
	input = new(big.Int).Mul(input, constants.BigPows[18-from.Decimals()])
	if from.SortsBefore(to) {
		output, _ = s.getAmountOut(input, from.SortsBefore(to), int32(min(int(s.ActiveTick)+100, math.MaxInt32)), nil)
	} else {
		output, _ = s.getAmountOut(input, from.SortsBefore(to), int32(max(int(s.ActiveTick)-100, math.MinInt32)), nil)
	}
	output = output.Div(output, constants.BigPows[18-to.Decimals()])
	return
}

func (s *maverickV2State) getAmountOut(amount *big.Int, tokenAIn bool, tickLimit int32, swap *maverick.MaverickV2PoolPoolSwap) (output *big.Int, delta *Delta) {
	defer func() {
		if r := recover(); r != nil {
			if swap == nil {
				output = constants.BigZero
			} else {
				// it's weird panic handling events
				output = constants.BigNegOne
			}
		}
	}()

	delta = newDelta2(amount, tokenAIn, tickLimit)
	for delta.Excess.Cmp(constants.BigZero) > 0 {
		delta = delta.combine(s.swapTick(delta, swap))
	}
	if delta.Excess.Cmp(constants.BigZero) == 0 {
		output = delta.DeltaOutErc
	} else {
		output = constants.BigZero
	}
	return
}

func (s *maverickV2State) swapTick(d *Delta, swap *maverick.MaverickV2PoolPoolSwap) (delta *Delta) {
	defer func() {
		if swap != nil {
			s.ActiveTick = int32(d.ActiveTick.Int64())
		}
	}()

	activeTick := d.ActiveTick
	if activeTick == nil {
		activeTick = new(big.Int).SetInt64(int64(s.ActiveTick))
	}
	if d.pastMaxTick(int32(activeTick.Int64())) {
		if d.TokenAIn {
			d.ActiveTick = new(big.Int).Add(activeTick, constants.BigNegOne)
		} else {
			d.ActiveTick = new(big.Int).Add(activeTick, constants.BigOne)
		}
		return d
	}

	for tick := s.Ticks[int32(activeTick.Int64())]; tick.ReserveA.Cmp(constants.BigZero) == 0 && tick.ReserveB.Cmp(constants.BigZero) == 0; {
		if d.TokenAIn {
			activeTick = new(big.Int).Add(activeTick, constants.BigOne)
		} else {
			activeTick = new(big.Int).Add(activeTick, constants.BigNegOne)
		}
		if d.pastMaxTick(int32(activeTick.Int64())) {
			if d.TokenAIn {
				d.ActiveTick = new(big.Int).Add(d.ActiveTick, constants.BigOne)
			} else {
				d.ActiveTick = new(big.Int).Add(d.ActiveTick, constants.BigNegOne)
			}
			return d
		}
	}

	reserveA, reserveB, liquidity := s.tickSqrtPriceAndLiquidity(d, activeTick)
	if swap != nil && swap.Params.ExactOutput {
		delta = s.computeSwapExactOut(d, d.Excess, liquidity, reserveA, reserveB)
	} else {
		delta = s.computeSwapExactIn(d, d.Excess, liquidity, reserveA, reserveB)
	}
	if delta.Excess.Cmp(constants.BigZero) == 0 {
		d.computeEndPrice(delta, liquidity)
	}

	if swap != nil {
		s.allocateSwapValuesToTick(delta, activeTick)
	}

	if delta.Excess.Cmp(constants.BigZero) != 0 {
		if d.TokenAIn {
			if d.TokenAIn {
				d.ActiveTick = new(big.Int).Add(d.ActiveTick, constants.BigOne)
			} else {
				d.ActiveTick = new(big.Int).Add(d.ActiveTick, constants.BigNegOne)
			}
		}
	}
	delta.ActiveTick = d.ActiveTick

	return
}

func (s *maverickV2State) tickSqrtPriceAndLiquidity(d *Delta, activeTick *big.Int) (*big.Int, *big.Int, *big.Int) {
	tick := s.Ticks[int32(activeTick.Int64())]
	reserveA, reserveB := tick.ReserveA, tick.ReserveB
	sqrtLowerTickPrice := tickPrice(s.TickSpacing, activeTick)
	sqrtUpperTickPrice := tickPrice(s.TickSpacing, new(big.Int).Add(activeTick, constants.BigOne))
	sqrtPrice, liquidity := getTickSqrtPriceAndL2(reserveA, reserveB, sqrtLowerTickPrice, sqrtUpperTickPrice)

	d.SqrtLowerTickPrice = sqrtLowerTickPrice
	d.SqrtUpperTickPrice = sqrtUpperTickPrice
	d.SqrtPrice = sqrtPrice
	d.ActiveTick = activeTick
	return reserveA, reserveB, liquidity
}

func (s *maverickV2State) computeSwapExactIn(d *Delta, input, liquidity, reserveA, reserveB *big.Int) *Delta {
	delta := newDelta2(constants.BigZero, d.TokenAIn, d.TickLimit)
	if d.TokenAIn {
		delta.DeltaOutErc = new(big.Int).Set(reserveB)
	} else {
		delta.DeltaOutErc = new(big.Int).Set(reserveA)
	}
	binInput := remainingBinInputSpaceGivenOutput(liquidity, delta.DeltaOutErc, d.SqrtPrice, d.TokenAIn)

	fee := s.Fees[0]
	if !d.TokenAIn {
		fee = s.Fees[1]
	}
	userBinInput := mulDown(input, new(big.Int).Sub(constants.BigPows[18], fee))

	var feeBasis *big.Int
	if userBinInput.Cmp(binInput) < 0 {
		binInput = userBinInput
		delta.DeltaInErc = new(big.Int).Set(input)
		feeBasis = new(big.Int).Sub(delta.DeltaInErc, userBinInput)
	} else {
		feeBasis = mulDivUp(binInput, fee, new(big.Int).Sub(One, fee))
		delta.DeltaInErc = new(big.Int).Add(binInput, feeBasis)
		delta.Excess = clip(input, delta.DeltaInErc)
	}
	delta.DeltaInBinInternal = amountToBinNetOfProtocolFee(delta.DeltaInErc, feeBasis, s.ProtocolFeeRatio)
	if delta.Excess.Cmp(constants.BigZero) != 0 {
		return delta
	}

	in := divUp(binInput, new(big.Int).Add(liquidity, constants.BigOne))
	if d.TokenAIn {
		delta.DeltaOutErc = bigMin(
			delta.DeltaOutErc,
			mulDiv(binInput, inv(d.SqrtPrice), in.Add(in, d.SqrtPrice), false),
		)
	} else {
		delta.DeltaOutErc = bigMin(
			delta.DeltaOutErc,
			mulDiv(binInput, d.SqrtPrice, in.Add(in, invCeil(d.SqrtPrice)), false),
		)
	}
	return delta
}

func (s *maverickV2State) computeSwapExactOut(d *Delta, output, liquidity, reserveA, reserveB *big.Int) *Delta {
	delta := newDelta2(constants.BigZero, d.TokenAIn, d.TickLimit)
	var available *big.Int
	if d.TokenAIn {
		available = reserveB
	} else {
		available = reserveA
	}
	swapped := available.Cmp(output) <= 0
	if swapped {
		delta.DeltaOutErc = available
	} else {
		delta.DeltaOutErc = output
	}
	binInput := remainingBinInputSpaceGivenOutput(liquidity, delta.DeltaOutErc, d.SqrtPrice, d.TokenAIn)

	fee := s.Fees[0]
	if !d.TokenAIn {
		fee = s.Fees[1]
	}
	feeBasis := mulDivUp(binInput, fee, new(big.Int).Sub(One, fee))

	delta.DeltaInErc = new(big.Int).Add(binInput, feeBasis)
	delta.DeltaInBinInternal = amountToBinNetOfProtocolFee(delta.DeltaInErc, feeBasis, s.ProtocolFeeRatio)
	if swapped {
		delta.Excess = clip(output, delta.DeltaOutErc)
	}
	return delta
}

func (c *maverickV2State) allocateSwapValuesToTick(d *Delta, activeTick *big.Int) {
	tick := c.Ticks[int32(activeTick.Int64())]
	reserveA := new(big.Int).Set(tick.ReserveA)
	reserveB := new(big.Int).Set(tick.ReserveB)

	if d.TokenAIn {
		reserveA = reserveA.Add(reserveA, d.DeltaInBinInternal)
		if d.Excess.Cmp(constants.BigZero) > 0 {
			reserveB.SetUint64(0)
		} else {
			reserveB = clip(reserveB, d.DeltaOutErc)
		}
	} else {
		if d.Excess.Cmp(constants.BigZero) > 0 {
			reserveA.SetUint64(0)
		} else {
			reserveA = clip(reserveA, d.DeltaOutErc)
		}
		reserveB = reserveB.Add(reserveB, d.DeltaInBinInternal)
	}
	tick.ReserveA = reserveA
	tick.ReserveB = reserveB

	c.Ticks[int32(activeTick.Int64())] = tick
}

func (s *maverickV2State) clone() *maverickV2State {
	c := &maverickV2State{
		ReserveA:         s.ReserveA,
		ReserveB:         s.ReserveB,
		LastTwa:          s.LastTwa,
		LastLogPrice:     s.LastLogPrice,
		LastTimestamp:    s.LastTimestamp,
		ActiveTick:       s.ActiveTick,
		BinCounter:       s.BinCounter,
		ProtocolFeeRatio: s.ProtocolFeeRatio,
		Bins:             make(v2Bins),
		Ticks:            make(v2Ticks),
		Fees:             s.Fees,
		Lookback:         s.Lookback,
		TickSpacing:      s.TickSpacing,
	}
	for k, v := range s.Bins {
		c.Bins[k] = v
	}
	for k, v := range s.Ticks {
		c.Ticks[k] = v
	}
	return c
}

func (s *maverickV2State) onSwap(event *maverick.MaverickV2PoolPoolSwap, _ *types.Header, tokenA, tokenB token.Token) (*maverickV2State, error) {
	c := s.clone()

	var amount *big.Int
	var from token.Token
	if event.Params.ExactOutput {
		amount = event.AmountOut
		if event.Params.TokenAIn {
			from = tokenB
		} else {
			from = tokenA
		}
	} else {
		amount = event.AmountIn
		if event.Params.TokenAIn {
			from = tokenA
		} else {
			from = tokenB
		}
	}
	input := new(big.Int).Mul(amount, constants.BigPows[18-from.Decimals()])
	output, _ := c.getAmountOut(input, event.Params.TokenAIn, event.Params.TickLimit, event)
	if output.Cmp(constants.BigNegOne) == 0 {
		return nil, state.ErrInvalidLogReceived
	}

	// c.updateValue(d, header.Time)
	// c.moveBins(s.ActiveTick, s.LastTwa, new(big.Int).Mul(constants.BigPows[7], big.NewInt(5)))

	return c, nil
}

// func (c *maverickV2State) updateValue(d *Delta, ts uint64) {
// 	if c.LastTimestamp.Uint64() == ts {
// 		return
// 	}

// 	diff := new(big.Int).SetUint64(ts - c.LastLogPrice.Uint64())
// 	diff = min(c.Lookback, diff)
// 	if diff.Cmp(constants.BigZero) != 0 {
// 		deviation := new(big.Int).Sub(c.LastLogPrice, c.LastTwa)
// 		deviation = min(constants.BigPows[8], deviation.Abs(deviation))
// 		if deviation.Cmp(constants.BigZero) != 0 {
// 			twa := mulDiv(deviation, diff, c.Lookback, false)
// 			if c.LastTwa.Cmp(c.LastLogPrice) > 0 {
// 				c.LastTwa = new(big.Int).Sub(c.LastTwa, twa)
// 			} else {
// 				c.LastTwa = new(big.Int).Add(c.LastTwa, twa)
// 			}
// 		}
// 	}
// 	c.LastTimestamp = new(big.Int).SetUint64(ts)
// 	c.LastLogPrice = new(big.Int).Add(new(big.Int).Mul(d.ActiveTick, constants.BigPows[8]), d.FractionalPart)
// }

// func (c *maverickV2State) moveBins(startTick int32, startTwa, boundary *big.Int) {

// }
