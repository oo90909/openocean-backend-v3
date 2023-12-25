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
