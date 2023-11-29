package entities

import (
	gomath "math"
	"math/big"
	"slices"

	"backend.v3/constants"
	"backend.v3/protocol/uniswap/math"
)

type Tick struct {
	LiquidityGross                 *big.Int `json:"liqGross"`
	LiquidityNet                   *big.Int `json:"liqNet"`
	TickCumulativeOutside          *big.Int `json:"tickCumOut"`
	SecondsPerLiquidityOutsideX128 *big.Int `json:"secPerLiqOut"`
	SecondsOutside                 uint32   `json:"secOut"`
	Initialized                    bool     `json:"initialized"`
}

type TickBitmapMapping struct {
	Index int16    `json:"idx"`
	Value *big.Int `json:"v"`
}

type TickBitmap []TickBitmapMapping

func (bitmap TickBitmap) NextInitializedTickWithinOneWord(tick int, tickSpacing int, lte bool) (next int, initialized bool, err error) {
	compressed := tick / tickSpacing
	if tick < 0 && tick%tickSpacing != 0 {
		compressed--
	}

	if lte {
		wordPos, bitPos := bitmap.position(compressed)
		if wordPos < bitmap[0].Index || wordPos > bitmap[len(bitmap)-1].Index {
			err = math.ErrInvalidTick
			return
		}
		// (1 << bitPos) - 1 + (1 << bitPos)
		mask := new(big.Int).Lsh(constants.BigOne, uint(bitPos))
		mask = mask.Mul(mask, big.NewInt(2)).Sub(mask, constants.BigOne)
		masked := mask.And(bitmap.value(wordPos), mask)

		initialized = masked.Cmp(constants.BigZero) != 0
		if initialized {
			msb, _ := math.MostSignificantBit(masked)
			next = (compressed - (int(bitPos) - int(msb))) * tickSpacing
		} else {
			next = (compressed - int(bitPos)) * tickSpacing
		}
	} else {
		wordPos, bitPos := bitmap.position(compressed + 1)
		if wordPos < bitmap[0].Index || wordPos > bitmap[len(bitmap)-1].Index {
			err = math.ErrInvalidTick
			return
		}
		// ~((1 << bitPos) - 1)
		mask := new(big.Int).Lsh(constants.BigOne, uint(bitPos))
		mask = mask.Sub(mask, constants.BigOne).Not(mask)
		masked := mask.And(bitmap.value(wordPos), mask)

		initialized = masked.Cmp(constants.BigZero) != 0
		if initialized {
			lsb, _ := math.LeastSignificantBit(masked)
			next = (compressed + 1 + int(lsb) - int(bitPos)) * tickSpacing
		} else {
			next = (compressed + 1 + gomath.MaxUint8 - int(bitPos)) * tickSpacing
		}
	}

	return
}

func (bitmap TickBitmap) position(tick int) (int16, uint8) {
	return int16(tick >> 8), uint8(tick % 256)
}

func (bitmap TickBitmap) value(wordPos int16) *big.Int {
	if i, ok := slices.BinarySearchFunc(bitmap, wordPos, func(m TickBitmapMapping, v int16) int {
		return int(m.Index - v)
	}); ok {
		return bitmap[i].Value
	}
	return constants.BigZero
}

type TickMapping struct {
	Index *big.Int `json:"idx"`
	Value Tick     `json:"v"`
}

type Ticks []TickMapping

func (ticks Ticks) GetTick(tick int) (Tick, bool) {
	if i, ok := slices.BinarySearchFunc(ticks, tick, func(tm TickMapping, i int) int {
		return int(tm.Index.Int64()) - i
	}); ok {
		return ticks[i].Value, true
	}
	return Tick{}, false
}

func (ticks Ticks) SqrtPriceX96Limit(zeroForOne bool) (*big.Int, error) {
	var tick int
	if zeroForOne {
		tick = int(ticks[0].Index.Int64())
	} else {
		tick = int(ticks[len(ticks)-1].Index.Int64())
	}
	ratio, err := math.GetSqrtRatioAtTick(tick)
	if err != nil {
		return nil, err
	}
	if ratio.Cmp(math.MinSqrtRatio) == 0 {
		return new(big.Int).Add(math.MinSqrtRatio, constants.BigOne), nil
	} else if ratio.Cmp(math.MaxSqrtRatio) == 0 {
		return new(big.Int).Sub(math.MaxSqrtRatio, constants.BigOne), nil
	} else {
		return ratio, nil
	}
}
