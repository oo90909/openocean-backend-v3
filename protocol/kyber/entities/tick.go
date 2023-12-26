package entities

import (
	"math/big"
	"slices"

	"backend.v3/constants"
	"backend.v3/protocol/uniswap/math"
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
		current.LiquidityNet = current.LiquidityNet.Add(current.LiquidityNet, liquidityDelta)
	} else {
		current.LiquidityNet = current.LiquidityNet.Sub(current.LiquidityNet, liquidityDelta)
	}

	if liquidityGrossAfter.Cmp(constants.BigZero) == 0 && liquidityGrossBefore.Cmp(constants.BigZero) > 0 {
		cloned = slices.Delete(cloned, i, i+1)
	}

	return cloned
}

func (ticks Ticks) sqrtPriceX96Limit(zeroForOne bool) (*big.Int, error) {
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

func (ticks Ticks) nextTick(tick int, lte bool) (nextTick int) {
	i, _ := slices.BinarySearchFunc(ticks, tick, func(t Tick, v int) int { return int(t.Index.Int64()) - v })
	if lte {
		if i == 0 {
			nextTick = int(ticks[i].Index.Int64())
		} else {
			nextTick = int(ticks[i-1].Index.Int64())
		}
		if nextTick < math.MinTick {
			nextTick = math.MinTick
		}
	} else {
		if i >= len(ticks)-1 {
			nextTick = int(ticks[i].Index.Int64())
		} else {
			nextTick = int(ticks[i+1].Index.Int64())
		}
		if nextTick > math.MaxTick {
			nextTick = math.MaxTick
		}
	}
	return
}

func (ticks Ticks) getTick(tick int) (Tick, bool) {
	if i, ok := slices.BinarySearchFunc(ticks, tick, func(t Tick, v int) int { return int(t.Index.Int64()) - v }); ok {
		return ticks[i], true
	}
	return Tick{}, false
}
