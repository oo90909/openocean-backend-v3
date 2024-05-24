package maverick

import (
	"math/big"
	"strconv"

	"backend.v3/abis/generated/maverick"
	"backend.v3/constants"
	"backend.v3/state"
	"backend.v3/token"
)

type bin struct {
	ReserveA  *big.Int `json:"rA"`
	ReserveB  *big.Int `json:"rB"`
	LowerTick *big.Int `json:"lt"`
	Kind      *big.Int `json:"k"`
	MergeId   *big.Int `json:"mid"`
}

type binMap map[string]*big.Int

func getMapPointer(tick *big.Int) (*big.Int, *big.Int) {
	offset := new(big.Int).And(tick, OffsetMask)
	index := new(big.Int).Rsh(tick, 8)
	return offset, index
}

func (bm binMap) nextActive(tick *big.Int, isRight bool, minBinMapIndex, maxBinMapIndex *big.Int) *big.Int {
	if isRight {
		tick = new(big.Int).Add(tick, constants.BigOne)
	}
	offset, index := getMapPointer(new(big.Int).Mul(tick, Kinds))
	var shift, tack, nextTick *big.Int
	if isRight {
		shift = offset
		tack = constants.BigOne
		nextTick = big.NewInt(1000000000)
	} else {
		shift = new(big.Int).Sub(WordSize, offset)
		tack = constants.BigNegOne
		nextTick = big.NewInt(-1000000000)
	}

	if len(bm) == 0 {
		// we can never find anything so don't bother going to the expensive loop
		return nextTick
	}

	// we'll use a single bigInt for nextWord through the loop, instead of allocating every times
	nextWord := new(big.Int)
	for i := 0; i < 4000; i++ {
		bin, ok := bm[index.Text(16)]
		if ok {
			nextWord.Set(bin)
		} else {
			nextWord.SetInt64(0)
		}
		if i == 0 {
			// after the 1st iteration `shift` will be set to 0, so we can skip this to avoid over allocating
			if isRight {
				nextWord.Rsh(nextWord, uint(shift.Uint64()))
			} else {
				nextWord.Lsh(nextWord, uint(shift.Uint64()))
			}
		}
		nextWord.And(nextWord, BitMask)
		if nextWord.Cmp(constants.BigZero) != 0 {
			break
		}
		if i == 0 {
			shift = big.NewInt(0)
		}
		// mapIndex already get allocated within `getMapPointer`, so we can safely overwrite it here
		index = index.Add(index, tack)
		// mapIndex will always either increase or decrease, not both
		// so we can check against min/max index and terminate early
		if tack.Sign() > 0 && index.Cmp(maxBinMapIndex) > 0 {
			break
		}
		if tack.Sign() < 0 && index.Cmp(minBinMapIndex) < 0 {
			break
		}
	}

	if nextWord.Cmp(constants.BigZero) != 0 {
		var subIndex *big.Int
		if isRight {
			subIndex = new(big.Int).Add(lsb(nextWord), shift)
		} else {
			subIndex = new(big.Int).Sub(msb(nextWord), shift)
		}
		subIndex = subIndex.Add(new(big.Int).Mul(index, WordSize), subIndex)
		pos := new(big.Int).Set(subIndex)
		if subIndex.Cmp(constants.BigZero) < 0 {
			pos = pos.Add(pos, constants.BigOne)
		}
		nextTick = pos.Quo(pos, Kinds) // use truncated div here instead of Euclidean div (-1427/4 = -356 instead of -357)
		if subIndex.Cmp(constants.BigZero) < 0 {
			nextTick = nextTick.Sub(nextTick, constants.BigOne)
		}
	}

	return nextTick
}

func (bm binMap) getKindAtTick(tick *big.Int) *big.Int {
	offset, index := getMapPointer(new(big.Int).Mul(tick, Kinds))
	bin, ok := bm[index.Text(16)]
	if !ok {
		bin = new(big.Int)
	}
	return new(big.Int).And(new(big.Int).Rsh(bin, uint(offset.Int64())), Mask)
}

func (bm binMap) putKindAtTick(tick *big.Int, kind *big.Int) *big.Int {
	tick = new(big.Int).Mul(tick, Kinds)
	tick = tick.Add(tick, kind)
	offset, index := getMapPointer(tick)
	key := index.Text(16)
	value, ok := bm[key]
	if !ok {
		value = new(big.Int)
	}
	value = value.Or(value, offset.Lsh(constants.BigOne, uint(offset.Uint64())))
	bm[key] = value
	return index
}

func (bm binMap) removeKindAtTick(tick *big.Int, kind *big.Int) binMap {
	tick = new(big.Int).Mul(tick, Kinds)
	tick = tick.Add(tick, kind)
	offset, index := getMapPointer(tick)
	key := index.Text(16)
	value, ok := bm[key]
	if ok {
		// value & ~(1 << offset) & BitMask
		value = value.And(value, offset.Lsh(constants.BigOne, uint(offset.Uint64())).Not(offset)).And(value, BitMask)
	}
	if value.Cmp(constants.BigZero) == 0 {
		delete(bm, key)
	}
	return bm
}

type Delta struct {
	DeltaInBinInternal *big.Int
	DeltaInErc         *big.Int
	DeltaOutErc        *big.Int
	Excess             *big.Int
	TokenAIn           bool
	EndSqrtPrice       *big.Int
	SwappedToMaxPrice  bool
	SkipCombine        bool
	DecrementTick      bool
	SqrtPriceLimit     *big.Int
	SqrtLowerTickPrice *big.Int
	SqrtUpperTickPrice *big.Int
	SqrtPrice          *big.Int
	ActiveTick         *big.Int
}

func newDelta(amount *big.Int, tokenAIn bool) *Delta {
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
	}
}

func (d *Delta) combine(other *Delta) *Delta {
	if !d.SkipCombine {
		d.DeltaInBinInternal = new(big.Int).Add(d.DeltaInBinInternal, other.DeltaInBinInternal)
		d.DeltaInErc = new(big.Int).Add(d.DeltaInErc, other.DeltaInErc)
		d.DeltaOutErc = new(big.Int).Add(d.DeltaOutErc, other.DeltaOutErc)
	}
	d.Excess = other.Excess
	d.DecrementTick = other.DecrementTick
	d.EndSqrtPrice = other.EndSqrtPrice
	d.SwappedToMaxPrice = other.SwappedToMaxPrice
	d.ActiveTick = other.ActiveTick
	return d
}

func (d *Delta) pastMaxPrice() *Delta {
	if d.TokenAIn {
		d.SwappedToMaxPrice = d.SqrtPriceLimit.Cmp(constants.BigZero) != 0 && d.SqrtPriceLimit.Cmp(d.SqrtPrice) <= 0
	} else {
		d.SwappedToMaxPrice = d.SqrtPriceLimit.Cmp(constants.BigZero) != 0 && d.SqrtPriceLimit.Cmp(d.SqrtPrice) >= 0
	}
	return d
}

func (d *Delta) noSwapReset() *Delta {
	d.Excess = constants.BigZero
	d.SkipCombine = true
	d.EndSqrtPrice = d.SqrtPrice
	return d
}

func (d *Delta) sqrtEdgePrice() *big.Int {
	limitInBin := d.limitInBin()
	if limitInBin {
		return d.SqrtPriceLimit
	}
	if d.TokenAIn {
		return d.SqrtUpperTickPrice
	}
	return d.SqrtLowerTickPrice
}

func (d *Delta) limitInBin() bool {
	if d.TokenAIn {
		return d.SqrtPriceLimit.Cmp(d.SqrtPrice) >= 0 && d.SqrtPriceLimit.Cmp(d.SqrtUpperTickPrice) <= 0
	}
	return d.SqrtPriceLimit.Cmp(d.SqrtPrice) <= 0 && d.SqrtPriceLimit.Cmp(d.SqrtLowerTickPrice) >= 0
}

func (d *Delta) adjustBin(bin *bin, binAmount, totalAmount *big.Int) *bin {
	deltaIn := mulDiv(d.DeltaInBinInternal, binAmount, totalAmount, false)
	deltaOut := constants.BigZero
	if d.Excess.Cmp(constants.BigZero) == 0 {
		deltaOut = mulDiv(d.DeltaOutErc, binAmount, totalAmount, true)
	}
	if d.TokenAIn {
		bin.ReserveA = new(big.Int).Add(bin.ReserveA, deltaIn)
		if d.Excess.Cmp(constants.BigZero) > 0 {
			bin.ReserveB = constants.BigZero
		} else {
			bin.ReserveB = clip(bin.ReserveB, deltaOut)
		}
	} else {
		bin.ReserveB = new(big.Int).Add(bin.ReserveB, deltaIn)
		if d.Excess.Cmp(constants.BigZero) > 0 {
			bin.ReserveA = constants.BigZero
		} else {
			bin.ReserveA = clip(bin.ReserveA, deltaOut)
		}
	}
	return bin
}

type maverickV2State struct {
	ActiveTick       int32                          `json:"tick"`
	Status           uint8                          `json:"st"`
	BinCounter       *big.Int                       `json:"bc"`
	ProtocolFeeRatio uint64                         `json:"pfr"`
	TickSpacing      *big.Int                       `json:"ts"`
	Fee              *big.Int                       `json:"fee"`
	Bins             map[string]bin                 `json:"bins"`
	BinPositions     map[string]map[string]*big.Int `json:"bpos"`
	BinMap           binMap                         `json:"bm"`
	MinBinMapIndex   *big.Int                       `json:"minBmIdx"`
	MaxBinMapIndex   *big.Int                       `json:"maxBmIdx"`
	BalanceA         *big.Int                       `json:"b0"`
	BalanceB         *big.Int                       `json:"b1"`
}

func (s *maverickV2State) setBins(raws []maverick.IPoolInformationBinInfo) *maverickV2State {
	bins := make(map[string]bin)
	binPositions := make(map[string]map[string]*big.Int)
	binMap := make(binMap)
	var minBinMapIndex, maxBinMapIndex *big.Int

	for i := range raws {
		b := bin{
			ReserveA:  raws[i].ReserveA,
			ReserveB:  raws[i].ReserveB,
			LowerTick: big.NewInt(int64(raws[i].LowerTick)),
			Kind:      big.NewInt(int64(raws[i].Kind)),
			MergeId:   raws[i].MergeId,
		}
		bins[raws[i].Id.String()] = b

		if raws[i].MergeId.Cmp(constants.BigZero) == 0 {
			// update binMap
			index := binMap.putKindAtTick(b.LowerTick, b.Kind)
			if minBinMapIndex == nil || minBinMapIndex.Cmp(index) > 0 {
				minBinMapIndex = index
			}
			if maxBinMapIndex == nil || maxBinMapIndex.Cmp(index) < 0 {
				maxBinMapIndex = index
			}

			// update binPosition
			position, ok := binPositions[b.LowerTick.String()]
			if !ok {
				position = make(map[string]*big.Int)
				binPositions[b.LowerTick.String()] = position
			}
			position[b.Kind.String()] = raws[i].Id
		}
	}

	s.Bins = bins
	s.BinPositions = binPositions
	s.BinMap = binMap
	s.MinBinMapIndex = minBinMapIndex
	s.MaxBinMapIndex = maxBinMapIndex

	return s
}

func (s *maverickV2State) compute(from, to token.Token, input *big.Int) *big.Int {
	input = scaleFrom(input, from.Decimals())
	output := s.getAmountOut(input, from.SortsBefore(to), nil)
	output = scaleTo(output, to.Decimals())
	var targetBalance *big.Int
	if from.SortsBefore(to) {
		targetBalance = s.BalanceA
	} else {
		targetBalance = s.BalanceB
	}
	if output.Cmp(targetBalance) > 0 {
		output = constants.BigZero
	}
	return output
}

func (s *maverickV2State) getAmountOut(amount *big.Int, tokenAIn bool, swap *maverick.MaverickPoolSwap) (output *big.Int) {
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

	delta := newDelta(amount, tokenAIn)
	for i := 0; delta.Excess.Cmp(constants.BigZero) > 0 && (swap != nil || i <= MaxSwapIteration); i++ {
		delta = delta.combine(s.swapTick(delta, swap))
	}
	if delta.Excess.Cmp(constants.BigZero) == 0 {
		output = delta.DeltaOutErc
	} else {
		output = constants.BigZero
	}
	return
}

func (s *maverickV2State) swapTick(d *Delta, swap *maverick.MaverickPoolSwap) (delta *Delta) {
	activeTick := d.ActiveTick
	if activeTick == nil {
		activeTick = new(big.Int).SetInt64(int64(s.ActiveTick))
	}
	if d.DecrementTick {
		activeTick = activeTick.Sub(activeTick, constants.BigOne)
	}

	kind := s.BinMap.getKindAtTick(activeTick)
	if kind.Cmp(constants.BigZero) == 0 {
		activeTick = s.BinMap.nextActive(activeTick, d.TokenAIn, s.MinBinMapIndex, s.MaxBinMapIndex)
	}

	reserveA, reserveB, sqrtPrice, liquidity, bins := s.currentTickLiquidity(activeTick)
	d.SqrtPrice = sqrtPrice
	d.SqrtLowerTickPrice = tickPrice(s.TickSpacing, activeTick)
	d.SqrtUpperTickPrice = tickPrice(s.TickSpacing, new(big.Int).Add(activeTick, constants.BigOne))
	d.pastMaxPrice()
	if d.SwappedToMaxPrice {
		d.noSwapReset()
		return d
	}

	if swap != nil && swap.ExactOutput {
		delta = s.computeSwapExactOut(d, liquidity, reserveA, reserveB)
	} else {
		delta = s.computeSwapExactIn(d, liquidity, reserveA, reserveB)
	}

	if swap != nil {
		for id, bin := range bins {
			var binAmount, totalAmount *big.Int
			if reserveB.Cmp(constants.BigZero) > 0 {
				binAmount = bin.ReserveB
				totalAmount = reserveB
			} else {
				binAmount = bin.ReserveA
				totalAmount = reserveA
			}
			bin := delta.adjustBin(bin, binAmount, totalAmount)
			s.Bins[id] = *bin
		}
	}

	delta.ActiveTick = activeTick
	if delta.Excess.Cmp(constants.BigZero) != 0 {
		if d.TokenAIn {
			delta.ActiveTick = new(big.Int).Add(delta.ActiveTick, constants.BigOne)
		}
		delta.DecrementTick = !d.TokenAIn
	}
	return delta
}

func (s *maverickV2State) computeSwapExactIn(d *Delta, liquidity, reserveA, reserveB *big.Int) *Delta {
	sqrtPrice := d.SqrtPrice
	sqrtEdgePrice := d.sqrtEdgePrice()
	amountIn := d.Excess
	var binAmountIn *big.Int
	if d.TokenAIn {
		binAmountIn = deltaAmount(liquidity, sqrtPrice, sqrtEdgePrice, true)
	} else {
		binAmountIn = deltaAmount(liquidity, sqrtEdgePrice, sqrtPrice, false)
	}

	delta := newDelta(constants.BigZero, d.TokenAIn)
	var feeBasis *big.Int
	amount := mul(amountIn, new(big.Int).Sub(One, s.Fee))
	if amount.Cmp(binAmountIn) >= 0 {
		feeBasis = mulDiv(binAmountIn, s.Fee, new(big.Int).Sub(One, s.Fee), true)
		delta.DeltaInErc = new(big.Int).Add(binAmountIn, feeBasis)
		if d.limitInBin() {
			delta.SwappedToMaxPrice = true
		} else {
			delta.EndSqrtPrice = sqrtEdgePrice
			delta.DeltaOutErc = reserveA
			if delta.TokenAIn {
				delta.DeltaOutErc = reserveB
			}
			delta.Excess = clip(amountIn, delta.DeltaInErc)
		}
	} else {
		binAmountIn = amount
		delta.DeltaInErc = amountIn
		feeBasis = new(big.Int).Sub(delta.DeltaInErc, binAmountIn)
	}
	delta.DeltaInBinInternal = amountToBin(new(big.Int).SetUint64(s.ProtocolFeeRatio), delta.DeltaInErc, feeBasis)
	if delta.Excess.Cmp(constants.BigZero) != 0 || liquidity.Cmp(constants.BigZero) == 0 {
		return delta
	}

	var reserve, price, endSqrtPrice *big.Int
	if delta.TokenAIn {
		reserve = reserveB
		price = inv(sqrtPrice)
		endSqrtPrice = new(big.Int).Set(sqrtPrice)
	} else {
		reserve = reserveA
		price = new(big.Int).Set(sqrtPrice)
		endSqrtPrice = inv(sqrtPrice)
	}
	endSqrtPrice = endSqrtPrice.Add(div(binAmountIn, liquidity), endSqrtPrice)
	delta.DeltaOutErc = min(reserve, mulDiv(binAmountIn, price, endSqrtPrice, false))
	delta.EndSqrtPrice = endSqrtPrice
	if !delta.TokenAIn {
		delta.EndSqrtPrice = inv(delta.EndSqrtPrice)
	}
	return delta
}

func (s *maverickV2State) computeSwapExactOut(d *Delta, liquidity, reserveA, reserveB *big.Int) *Delta {
	amountOut := d.Excess
	var available *big.Int
	if d.TokenAIn {
		available = reserveB
	} else {
		available = reserveA
	}

	delta := newDelta(constants.BigZero, d.TokenAIn)
	delta.DeltaOutErc = min(amountOut, available)

	var price, endSqrtPrice *big.Int
	if d.TokenAIn {
		price = d.SqrtPrice
		endSqrtPrice = inv(d.SqrtPrice)
	} else {
		price = inv(d.SqrtPrice)
		endSqrtPrice = new(big.Int).Set(d.SqrtPrice)
	}
	endSqrtPrice = endSqrtPrice.Sub(endSqrtPrice, div(delta.DeltaOutErc, liquidity))
	binAmountIn := mulDiv(delta.DeltaOutErc, price, endSqrtPrice, true)
	delta.EndSqrtPrice = endSqrtPrice
	if d.TokenAIn {
		delta.EndSqrtPrice = inv(delta.EndSqrtPrice)
	}

	feeBasis := mulDiv(binAmountIn, s.Fee, new(big.Int).Sub(One, s.Fee), true)
	delta.DeltaInErc = binAmountIn.Add(binAmountIn, feeBasis)
	delta.DeltaInBinInternal = amountToBin(new(big.Int).SetUint64(s.ProtocolFeeRatio), delta.DeltaInErc, feeBasis)
	if available.Cmp(amountOut) <= 0 {
		delta.Excess = clip(amountOut, delta.DeltaOutErc)
	}
	return delta
}

func (s *maverickV2State) currentTickLiquidity(activeTick *big.Int) (reserveA, reserveB, sqrtPrice, liquidity *big.Int, bins map[string]*bin) {
	reserveA = constants.BigZero
	reserveB = constants.BigZero
	bins = make(map[string]*bin)
	kind := s.BinMap.getKindAtTick(activeTick)
	four := big.NewInt(4)

	for i := new(big.Int); i.Cmp(four) < 0; i.Add(i, constants.BigOne) {
		if new(big.Int).And(kind, new(big.Int).Lsh(constants.BigOne, uint(i.Int64()))).Cmp(constants.BigZero) > 0 {
			var bid *big.Int
			if position, ok := s.BinPositions[activeTick.String()]; ok {
				bid = position[i.String()]
			}
			if bid != nil && bid.Cmp(constants.BigZero) > 0 {
				var bin = s.Bins[bid.String()]
				reserveA = new(big.Int).Add(reserveA, bin.ReserveA)
				reserveB = new(big.Int).Add(reserveB, bin.ReserveB)
				bins[bid.String()] = &bin
			}
		}
	}

	sqrtLowerTickPrice := tickPrice(s.TickSpacing, activeTick)
	sqrtUpperTickPrice := tickPrice(s.TickSpacing, new(big.Int).Add(activeTick, constants.BigOne))
	sqrtPrice, liquidity = getTickSqrtPriceAndL(reserveA, reserveB, sqrtLowerTickPrice, sqrtUpperTickPrice)
	return
}

func (s *maverickV2State) clone() *maverickV2State {
	c := &maverickV2State{
		ActiveTick:       s.ActiveTick,
		Status:           s.Status,
		BinCounter:       s.BinCounter,
		ProtocolFeeRatio: s.ProtocolFeeRatio,
		TickSpacing:      s.TickSpacing,
		Fee:              s.Fee,
		Bins:             make(map[string]bin),
		BinPositions:     make(map[string]map[string]*big.Int),
		BinMap:           make(binMap),
		MinBinMapIndex:   s.MinBinMapIndex,
		MaxBinMapIndex:   s.MaxBinMapIndex,
		BalanceA:         s.BalanceA,
		BalanceB:         s.BalanceB,
	}

	for k, v := range s.Bins {
		c.Bins[k] = v
	}
	for k, position := range s.BinPositions {
		c.BinPositions[k] = make(map[string]*big.Int)
		for kind, id := range position {
			c.BinPositions[k][kind] = new(big.Int).Set(id)
		}
	}
	for k, v := range s.BinMap {
		c.BinMap[k] = new(big.Int).Set(v)
	}
	return c
}

func (s *maverickV2State) onAddLiquidity(event *maverick.MaverickPoolAddLiquidity) (*maverickV2State, error) {
	c := s.clone()
	for _, d := range event.BinDeltas {
		bid := d.BinId.String()
		if b, ok := c.Bins[bid]; ok {
			b.ReserveA = new(big.Int).Add(b.ReserveA, max(d.DeltaA, constants.BigZero))
			b.ReserveB = new(big.Int).Add(b.ReserveB, max(d.DeltaB, constants.BigZero))
			c.Bins[bid] = b
		} else {
			c.BinCounter = new(big.Int).Add(c.BinCounter, constants.BigOne)
			c.Bins[bid] = bin{
				ReserveA:  max(d.DeltaA, constants.BigZero),
				ReserveB:  max(d.DeltaB, constants.BigZero),
				LowerTick: big.NewInt(int64(d.LowerTick)),
				Kind:      big.NewInt(int64(d.Kind)),
				MergeId:   constants.BigZero,
			}

			position, ok := c.BinPositions[strconv.Itoa(int(d.LowerTick))]
			if !ok {
				position = make(map[string]*big.Int)
				c.BinPositions[strconv.Itoa(int(d.LowerTick))] = position
			}
			position[strconv.Itoa(int(d.Kind))] = d.BinId

			c.BinMap.putKindAtTick(c.Bins[bid].LowerTick, c.Bins[bid].Kind)
		}
	}
	return c, nil
}

func (s *maverickV2State) onRemoveLiquidity(event *maverick.MaverickPoolRemoveLiquidity) (*maverickV2State, error) {
	c := s.clone()
	for _, d := range event.BinDeltas {
		bid := d.BinId.String()
		b, ok := c.Bins[bid]
		if !ok {
			return nil, state.ErrInvalidLogReceived
		}

		if b.MergeId.Cmp(constants.BigZero) == 0 {
			deltaA, deltaB := constants.BigZero, constants.BigZero
			if d.DeltaA.Cmp(constants.BigZero) > 0 {
				deltaA = new(big.Int).Add(d.DeltaA, constants.BigOne)
			}
			if d.DeltaB.Cmp(constants.BigZero) > 0 {
				deltaB = new(big.Int).Add(d.DeltaB, constants.BigOne)
			}
			b.ReserveA = new(big.Int).Sub(b.ReserveA, deltaA)
			b.ReserveB = new(big.Int).Sub(b.ReserveB, deltaB)
			c.Bins[bid] = b
		} else {
			mergeId := c.Bins[bid].MergeId
			current := constants.BigZero.String()
			for mergeId.Cmp(constants.BigZero) != 0 {
				current = mergeId.String()
				mergeId = c.Bins[current].MergeId
			}

			b, ok = c.Bins[current]
			if !ok {
				return nil, state.ErrInvalidLogReceived
			}
			deltaA, deltaB := d.DeltaA, d.DeltaB
			if d.DeltaA.Cmp(constants.BigZero) > 0 {
				deltaA = new(big.Int).Add(d.DeltaA, constants.BigOne)
			}
			if d.DeltaB.Cmp(constants.BigZero) > 0 {
				deltaB = new(big.Int).Add(d.DeltaB, constants.BigOne)
			}
			b.ReserveA = max(new(big.Int).Sub(b.ReserveA, deltaA), constants.BigZero)
			b.ReserveB = max(new(big.Int).Sub(b.ReserveB, deltaB), constants.BigZero)
			c.Bins[current] = b
		}

		// remove bin
		if !d.IsActive && b.MergeId.Cmp(constants.BigZero) == 0 {
			delete(c.Bins, bid)
			delete(c.BinPositions[b.LowerTick.String()], b.Kind.String())
			if len(c.BinPositions[b.LowerTick.String()]) == 0 {
				delete(c.BinPositions, b.LowerTick.String())
			}
			c.BinMap = c.BinMap.removeKindAtTick(b.LowerTick, b.Kind)
		}
	}
	return c, nil
}

func (s *maverickV2State) onBinMerged(event *maverick.MaverickPoolBinMerged) (*maverickV2State, error) {
	c := s.clone()

	bid := event.BinId.String()
	b, ok := c.Bins[bid]
	if !ok {
		return nil, state.ErrInvalidLogReceived
	}
	b.MergeId = event.MergeId
	c.Bins[bid] = b

	delete(c.BinPositions[b.LowerTick.String()], b.Kind.String())
	if len(c.BinPositions[b.LowerTick.String()]) == 0 {
		delete(c.BinPositions, b.LowerTick.String())
	}
	c.BinMap = c.BinMap.removeKindAtTick(b.LowerTick, b.Kind)

	mid := event.MergeId.String()
	merge, ok := c.Bins[mid]
	if !ok {
		return nil, state.ErrInvalidLogReceived
	}
	merge.ReserveA = new(big.Int).Add(merge.ReserveA, max(event.ReserveA, constants.BigZero))
	merge.ReserveB = new(big.Int).Add(merge.ReserveB, max(event.ReserveB, constants.BigZero))
	c.Bins[mid] = merge

	return c, nil
}

func (s *maverickV2State) onBinMoved(event *maverick.MaverickPoolBinMoved) (*maverickV2State, error) {
	c := s.clone()

	bid := event.BinId.String()
	b, ok := c.Bins[bid]
	if !ok || b.LowerTick.Cmp(event.PreviousTick) != 0 {
		return nil, state.ErrInvalidLogReceived
	}
	delete(c.BinPositions[b.LowerTick.String()], b.Kind.String())
	if len(c.BinPositions[b.LowerTick.String()]) == 0 {
		delete(c.BinPositions, b.LowerTick.String())
	}
	c.BinMap = c.BinMap.removeKindAtTick(b.LowerTick, b.Kind)

	b.LowerTick = event.NewTick
	c.Bins[bid] = b
	position, ok := c.BinPositions[b.LowerTick.String()]
	if !ok {
		position = make(map[string]*big.Int)
		c.BinPositions[b.LowerTick.String()] = position
	}
	position[b.Kind.String()] = event.BinId
	c.BinMap.putKindAtTick(b.LowerTick, b.Kind)

	return c, nil
}

func (s *maverickV2State) onSwap(event *maverick.MaverickPoolSwap, tokenA, tokenB token.Token) (*maverickV2State, error) {
	c := s.clone()

	var amount *big.Int
	var from token.Token
	if event.ExactOutput {
		amount = event.AmountOut
		if event.TokenAIn {
			from = tokenB
		} else {
			from = tokenA
		}
	} else {
		amount = event.AmountIn
		if event.TokenAIn {
			from = tokenA
		} else {
			from = tokenB
		}
	}
	input := scaleFrom(amount, from.Decimals())
	output := c.getAmountOut(input, event.TokenAIn, event)
	if output.Cmp(constants.BigNegOne) == 0 {
		return nil, state.ErrInvalidLogReceived
	}
	c.ActiveTick = event.ActiveTick

	return c, nil
}
