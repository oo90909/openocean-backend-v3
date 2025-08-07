package entities

import (
	"encoding/json"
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

type TickBitmap struct {
	bitmaps []TickBitmapMapping
	mapping map[int16]int
}

func AsTickBitmap(bitmaps []TickBitmapMapping) *TickBitmap {
	bitmap := &TickBitmap{bitmaps: bitmaps}
	bitmap.mapping = make(map[int16]int)
	for i := range bitmaps {
		bitmap.mapping[bitmap.bitmaps[i].Index] = i
	}
	return bitmap
}

func (bitmap *TickBitmap) MarshalJSON() ([]byte, error) {
	return json.Marshal(bitmap.bitmaps)
}

func (bitmap *TickBitmap) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &bitmap.bitmaps); err != nil {
		return err
	}
	bitmap.mapping = make(map[int16]int)
	for i := range bitmap.bitmaps {
		bitmap.mapping[bitmap.bitmaps[i].Index] = i
	}
	return nil
}

func (bitmap TickBitmap) NextInitializedTickWithinOneWord(tick int, tickSpacing int, lte bool) (next int, initialized bool, err error) {
	compressed := tick / tickSpacing
	if tick < 0 && tick%tickSpacing != 0 {
		compressed--
	}

	bitmaps := bitmap.bitmaps
	if lte {
		wordPos, bitPos := bitmap.position(compressed)
		if wordPos < bitmaps[0].Index {
			err = math.ErrInvalidTick
			return
		}
		// (1 << bitPos) - 1 + (1 << bitPos)
		mask := new(abis.Uint256).Lsh(constants.U256One, uint(bitPos))
		mask = mask.Mul(mask, constants.U256Two).Sub(mask, constants.U256One)
		masked := mask.And(bitmap.value(wordPos), mask)

		initialized = masked.Sign() != 0
		if initialized {
			msb, _ := math.MostSignificantBit(masked)
			next = (compressed - (int(bitPos) - int(msb))) * tickSpacing
		} else {
			next = (compressed - int(bitPos)) * tickSpacing
		}
	} else {
		wordPos, bitPos := bitmap.position(compressed + 1)
		if wordPos > bitmaps[len(bitmaps)-1].Index {
			err = math.ErrInvalidTick
			return
		}
		// ~((1 << bitPos) - 1)
		mask := new(abis.Uint256).Lsh(constants.U256One, uint(bitPos))
		mask = mask.Sub(mask, constants.U256One).Not(mask)
		masked := mask.And(bitmap.value(wordPos), mask)

		initialized = masked.Sign() != 0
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

func (bitmap TickBitmap) value(wordPos int16) *abis.Uint256 {
	if i, ok := bitmap.mapping[wordPos]; ok {
		return uint256.MustFromBig(bitmap.bitmaps[i].Value)
	}
	return new(abis.Uint256)
}

func (bitmap TickBitmap) flipTick(tick int, tickSpacing int, flatTicks bool) *TickBitmap {
	if !flatTicks {
		tick = tick / tickSpacing
	}
	wordPos, bitPos := bitmap.position(tick)
	bitmaps := bitmap.bitmaps
	i, ok := slices.BinarySearchFunc(bitmaps, wordPos, func(m TickBitmapMapping, v int16) int {
		return int(m.Index - v)
	})

	var cloned []TickBitmapMapping
	if ok {
		cloned = append(make([]TickBitmapMapping, 0, len(bitmaps)), bitmaps...)
	} else {
		cloned = make([]TickBitmapMapping, 0, len(bitmaps)+1)
		for j := range bitmaps {
			if j == i {
				cloned = append(cloned, TickBitmapMapping{Index: wordPos, Value: new(big.Int)}, bitmaps[j])
			} else {
				cloned = append(cloned, bitmaps[j])
			}
		}
		if i == len(bitmaps) {
			cloned = append(cloned, TickBitmapMapping{Index: wordPos, Value: new(big.Int)})
		}
	}

	mask := new(big.Int).Lsh(constants.BigOne, uint(bitPos))
	cloned[i].Value = cloned[i].Value.Xor(cloned[i].Value, mask)
	return AsTickBitmap(cloned)
}

type TickMapping struct {
	Index *big.Int `json:"idx"`
	Value Tick     `json:"v"`
}

type Ticks struct {
	ticks   []TickMapping
	mapping map[int64]int
}

func AsTicks(ticks []TickMapping) *Ticks {
	t := &Ticks{ticks: ticks}
	t.mapping = make(map[int64]int)
	for i := range ticks {
		t.mapping[t.ticks[i].Index.Int64()] = i
	}
	return t
}

func (ticks *Ticks) MarshalJSON() ([]byte, error) {
	return json.Marshal(ticks.ticks)
}

func (ticks *Ticks) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &ticks.ticks); err != nil {
		return err
	}
	ticks.mapping = make(map[int64]int)
	for i := range ticks.ticks {
		ticks.mapping[ticks.ticks[i].Index.Int64()] = i
	}
	return nil
}

func (ticks Ticks) Empty() bool {
	return len(ticks.ticks) == 0
}

func (ticks Ticks) GetTick(tick int) (*abis.Uint256, bool) {
	if i, ok := ticks.mapping[int64(tick)]; ok {
		return uint256.MustFromBig(ticks.ticks[i].Value.LiquidityNet), true
	}
	return nil, false
}

func (ticks Ticks) SqrtPriceX96Limit(zeroForOne bool) (*abis.Uint256, error) {
	var tick int
	if zeroForOne {
		tick = int(ticks.ticks[0].Index.Int64())
	} else {
		tick = int(ticks.ticks[len(ticks.ticks)-1].Index.Int64())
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

func (t Ticks) update(tick int, liquidityDelta *big.Int, upper bool) (*Ticks, bool) {
	ticks := t.ticks
	i, ok := slices.BinarySearchFunc(ticks, tick, func(tm TickMapping, index int) int {
		return int(tm.Index.Int64()) - index
	})

	var cloned []TickMapping
	if ok {
		cloned = append(make([]TickMapping, 0, len(ticks)), ticks...)
	} else {
		cloned = make([]TickMapping, 0, len(ticks)+1)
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
	flipped := (liquidityGrossAfter.Sign() == 0) != (liquidityGrossBefore.Sign() == 0)

	if liquidityGrossBefore.Sign() == 0 {
		current.Value.Initialized = true
	}
	current.Value.LiquidityGross = liquidityGrossAfter
	if upper {
		current.Value.LiquidityNet = new(big.Int).Sub(current.Value.LiquidityNet, liquidityDelta)
	} else {
		current.Value.LiquidityNet = new(big.Int).Add(current.Value.LiquidityNet, liquidityDelta)
	}

	return AsTicks(cloned), flipped
}

func (ticks Ticks) clear(tick int) {
	if i, ok := ticks.mapping[int64(tick)]; ok {
		v := &ticks.ticks[i]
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
