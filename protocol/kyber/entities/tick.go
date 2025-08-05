package entities

import (
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/protocol/uniswap/math"
	"github.com/holiman/uint256"
)

const (
	MaxTickDistance = 480
)

type Tick struct {
	Index          *big.Int `json:"idx"`
	LiquidityNet   *big.Int `json:"liqN"`
	LiquidityGross *big.Int `json:"liqG"`
}

type Ticks []Tick

func (ticks Ticks) Normalize() Ticks {
	if len(ticks) > 2 {
		if ticks[0].Index.Int64() == math.MinTick && ticks[1].Index.Int64() == math.MinTick {
			return ticks[1:]
		}
		if ticks[len(ticks)-2].Index.Int64() == math.MaxTick && ticks[len(ticks)-1].Index.Int64() == math.MaxTick {
			return ticks[:len(ticks)-1]
		}
	}
	return ticks
}

func (ticks Ticks) OutOfRange(tick int) bool {
	return tick < int(ticks[0].Index.Int64()) || tick > int(ticks[len(ticks)-1].Index.Int64())
}

func (ticks Ticks) Update(tick int, liquidityDelta *big.Int, lower bool) Ticks {
	i, ok := slices.BinarySearchFunc(ticks, tick, func(t Tick, index int) int {
		return int(t.Index.Int64()) - index
	})

	var cloned Ticks
	if ok {
		cloned = append(make(Ticks, 0, len(ticks)), ticks...)
	} else {
		cloned = make(Ticks, 0, len(ticks)+1)
		for j := range ticks {
			if j == i {
				cloned = append(cloned, Tick{Index: big.NewInt(int64(tick))}, ticks[j])
			} else {
				cloned = append(cloned, ticks[j])
			}
		}
		if i == len(ticks) {
			cloned = append(cloned, Tick{Index: big.NewInt(int64(tick))})
		}
	}

	current := &cloned[i]
	if !ok {
		current.LiquidityGross = new(big.Int)
		current.LiquidityNet = new(big.Int)
	}

	liquidityGrossBefore := current.LiquidityGross
	liquidityGrossAfter := new(big.Int).Add(liquidityGrossBefore, liquidityDelta)
	current.LiquidityGross = liquidityGrossAfter
	if lower {
		current.LiquidityNet = new(big.Int).Add(current.LiquidityNet, liquidityDelta)
	} else {
		current.LiquidityNet = new(big.Int).Sub(current.LiquidityNet, liquidityDelta)
	}

	if liquidityGrossAfter.Cmp(constants.BigZero) == 0 && liquidityGrossBefore.Cmp(constants.BigZero) > 0 {
		cloned = slices.Delete(cloned, i, i+1)
	}

	return cloned
}

func (ticks Ticks) Empty() bool {
	return len(ticks) == 0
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

func (ticks Ticks) NextInitializedTickWithinOneWord(tick int, tickSpacing int, lte bool) (next int, initialized bool, err error) {
	compressed := tick / tickSpacing
	if tick < 0 && tick%tickSpacing != 0 {
		compressed--
	}

	if lte {
		wordPos := compressed >> 8
		minimum := (wordPos << 8) * tickSpacing
		if tick < int(ticks[0].Index.Int64()) {
			return minimum, false, nil
		}
		nextTick := ticks.nextInitializedTick(tick, lte)
		if nextTick >= minimum {
			return nextTick, true, nil
		} else {
			return minimum, false, nil
		}
	} else {
		wordPos := (compressed + 1) >> 8
		maximum := ((wordPos+1)<<8)*tickSpacing - 1
		if tick >= int(ticks[len(ticks)-1].Index.Int64()) {
			return maximum, false, nil
		}
		nextTick := ticks.nextInitializedTick(tick, lte)
		if nextTick <= maximum {
			return nextTick, true, nil
		} else {
			return maximum, false, nil
		}
	}
}

func (ticks Ticks) GetTick(tick int) (*abis.Uint256, bool) {
	if i, ok := slices.BinarySearchFunc(ticks, tick, func(t Tick, v int) int { return int(t.Index.Int64()) - v }); ok {
		return uint256.MustFromBig(ticks[i].LiquidityNet), true
	}
	return nil, false
}

func (ticks Ticks) nextInitializedTick(tick int, lte bool) (nextTick int) {
	i, _ := slices.BinarySearchFunc(ticks, tick, func(t Tick, v int) int { return int(t.Index.Int64()) - v })
	if lte {
		if i == 0 {
			nextTick = int(ticks[0].Index.Int64())
		} else {
			nextTick = int(ticks[i-1].Index.Int64())
		}
	} else {
		if i >= len(ticks)-1 {
			nextTick = int(ticks[len(ticks)-1].Index.Int64())
		} else {
			nextTick = int(ticks[i+1].Index.Int64())
		}
	}
	return
}
