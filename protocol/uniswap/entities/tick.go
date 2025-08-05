package entities

import (
	gomath "math"
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/protocol/uniswap/math"
	"github.com/holiman/uint256"
)

type UniswapTickBitmap interface {
	NextInitializedTickWithinOneWord(tick int, tickSpacing int, lte bool) (next int, initialized bool, err error)
}

type UniswapTicks interface {
	Empty() bool

	GetTick(tick int) (*abis.Uint256, bool)

	SqrtPriceX96Limit(zeroForOne bool) (*abis.Uint256, error)
}

type Tick struct {
	LiquidityGross *big.Int `json:"liqG"`
	LiquidityNet   *big.Int `json:"liqN"`

	// below fields are useless for computation, only convenient for fields conversion
	TickCumulativeOutside          *big.Int `json:"-"`
	SecondsPerLiquidityOutsideX128 *big.Int `json:"-"`
	SecondsOutside                 uint32   `json:"-"`
	Initialized                    bool     `json:"-"`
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
		if wordPos < bitmap[0].Index {
			err = math.ErrInvalidTick
			return
		}
		// (1 << bitPos) - 1 + (1 << bitPos)
		mask := new(big.Int).Lsh(constants.BigOne, uint(bitPos))
		mask = mask.Mul(mask, big.NewInt(2)).Sub(mask, constants.BigOne)
		masked := mask.And(bitmap.value(wordPos), mask)

		initialized = masked.Cmp(constants.BigZero) != 0
		if initialized {
			msb, _ := math.MostSignificantBit(uint256.MustFromBig(masked))
			next = (compressed - (int(bitPos) - int(msb))) * tickSpacing
		} else {
			next = (compressed - int(bitPos)) * tickSpacing
		}
	} else {
		wordPos, bitPos := bitmap.position(compressed + 1)
		if wordPos > bitmap[len(bitmap)-1].Index {
			err = math.ErrInvalidTick
			return
		}
		// ~((1 << bitPos) - 1)
		mask := new(big.Int).Lsh(constants.BigOne, uint(bitPos))
		mask = mask.Sub(mask, constants.BigOne).Not(mask)
		masked := mask.And(bitmap.value(wordPos), mask)

		initialized = masked.Cmp(constants.BigZero) != 0
		if initialized {
			lsb, _ := math.LeastSignificantBit(uint256.MustFromBig(masked))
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

func (bitmap TickBitmap) flipTick(tick int, tickSpacing int, flatTicks bool) TickBitmap {
	if !flatTicks {
		tick = tick / tickSpacing
	}
	wordPos, bitPos := bitmap.position(tick)
	i, ok := slices.BinarySearchFunc(bitmap, wordPos, func(m TickBitmapMapping, v int16) int {
		return int(m.Index - v)
	})

	var cloned TickBitmap
	if ok {
		cloned = append(make(TickBitmap, 0, len(bitmap)), bitmap...)
	} else {
		cloned = make(TickBitmap, 0, len(bitmap)+1)
		for j := range bitmap {
			if j == i {
				cloned = append(cloned, TickBitmapMapping{Index: wordPos, Value: new(big.Int)}, bitmap[j])
			} else {
				cloned = append(cloned, bitmap[j])
			}
		}
		if i == len(bitmap) {
			cloned = append(cloned, TickBitmapMapping{Index: wordPos, Value: new(big.Int)})
		}
	}

	mask := new(big.Int).Lsh(constants.BigOne, uint(bitPos))
	cloned[i].Value = cloned[i].Value.Xor(cloned[i].Value, mask)
	return cloned
}

type TickMapping struct {
	Index *big.Int `json:"idx"`
	Value Tick     `json:"v"`
}

type Ticks []TickMapping

func (ticks Ticks) Empty() bool {
	return len(ticks) == 0
}

func (ticks Ticks) GetTick(tick int) (*abis.Uint256, bool) {
	if i, ok := slices.BinarySearchFunc(ticks, tick, func(tm TickMapping, index int) int {
		return int(tm.Index.Int64()) - index
	}); ok {
		return uint256.MustFromBig(ticks[i].Value.LiquidityNet), true
	}
	return nil, false
}

func (ticks Ticks) SqrtPriceX96Limit(zeroForOne bool) (*abis.Uint256, error) {
	var tick int
	if zeroForOne {
		tick = int(ticks[0].Index.Int64())
	} else {
		tick = int(ticks[len(ticks)-1].Index.Int64())
	}
	ratio, err := math.GetSqrtRatioAtTickU256(tick)
	if err != nil {
		return nil, err
	}
	if ratio.Cmp(math.MinSqrtRatioU256) == 0 {
		return new(abis.Uint256).AddUint64(math.MinSqrtRatioU256, 1), nil
	} else if ratio.Cmp(math.MaxSqrtRatioU256) == 0 {
		return new(abis.Uint256).SubUint64(math.MaxSqrtRatioU256, 1), nil
	} else {
		return ratio, nil
	}
}

func (ticks Ticks) update(tick int, liquidityDelta *big.Int, upper bool) (Ticks, bool) {
	i, ok := slices.BinarySearchFunc(ticks, tick, func(tm TickMapping, index int) int {
		return int(tm.Index.Int64()) - index
	})

	var cloned Ticks
	if ok {
		cloned = append(make(Ticks, 0, len(ticks)), ticks...)
	} else {
		cloned = make(Ticks, 0, len(ticks)+1)
		for j := range ticks {
			if j == i {
				cloned = append(cloned, TickMapping{Index: big.NewInt(int64(tick))}, ticks[j])
			} else {
				cloned = append(cloned, ticks[j])
			}
		}
		if i == len(ticks) {
			cloned = append(cloned, TickMapping{Index: big.NewInt(int64(tick))})
		}
	}

	current := &cloned[i]
	if !ok {
		current.Value.LiquidityGross = new(big.Int)
		current.Value.LiquidityNet = new(big.Int)
	}

	liquidityGrossBefore := current.Value.LiquidityGross
	liquidityGrossAfter := new(big.Int).Add(liquidityGrossBefore, liquidityDelta)
	flipped := (liquidityGrossAfter.Cmp(constants.BigZero) == 0) != (liquidityGrossBefore.Cmp(constants.BigZero) == 0)

	if liquidityGrossBefore.Cmp(constants.BigZero) == 0 {
		current.Value.Initialized = true
	}
	current.Value.LiquidityGross = liquidityGrossAfter
	if upper {
		current.Value.LiquidityNet = new(big.Int).Sub(current.Value.LiquidityNet, liquidityDelta)
	} else {
		current.Value.LiquidityNet = new(big.Int).Add(current.Value.LiquidityNet, liquidityDelta)
	}

	return cloned, flipped
}

func (ticks Ticks) clear(tick int) {
	if i, ok := slices.BinarySearchFunc(ticks, tick, func(tm TickMapping, index int) int {
		return int(tm.Index.Int64()) - index
	}); ok {
		v := &ticks[i]
		v.Value.LiquidityGross = constants.BigZero
		v.Value.LiquidityNet = constants.BigZero
		v.Value.TickCumulativeOutside = constants.BigZero
		v.Value.SecondsPerLiquidityOutsideX128 = constants.BigZero
		v.Value.SecondsOutside = 0
		v.Value.Initialized = false
	}
}

func BitmapRangeError(err error) bool {
	return err == math.ErrInvalidTick
}

func ShrinkBitmapQueryRange(current int32) int32 {
	return current * 3 / 4
}
