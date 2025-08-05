package entities

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/token"
	"github.com/holiman/uint256"
)

type Slot0 struct {
	SqrtPriceX96 *big.Int `json:"sqrtX96"`
	Tick         *big.Int `json:"tick"`
}

type PoolState struct {
	Slot0       Slot0      `json:"slot0"`
	Liquidity   *big.Int   `json:"liq"`
	TickSpacing *big.Int   `json:"tickSpacing"`
	TickBitmap  TickBitmap `json:"tickBitmap"`
	Ticks       Ticks      `json:"ticks"`
	FlatTicks   bool       `json:"flat"` // algebra v1.9 pools have uncompressed tickBitmap

	LowestTick  int `json:"lt"`
	HighestTick int `json:"ht"`
}

func (ps *PoolState) Ensure(bitmapQueryRange int16) *PoolState {
	tick := int(ps.Slot0.Tick.Int64())
	tickSpacing := int(ps.TickSpacing.Int64())
	var startBitmap int16
	if ps.FlatTicks {
		startBitmap, _ = ps.TickBitmap.position(tick)
		ps.LowestTick = max(math.MinTick, int(startBitmap-bitmapQueryRange)<<8)
		ps.HighestTick = min(math.MaxTick, (int(startBitmap+bitmapQueryRange)<<8)+255)
	} else {
		startBitmap, _ = ps.TickBitmap.position(tick / tickSpacing)
		ps.LowestTick = max(math.MinTick, (int(startBitmap-bitmapQueryRange)<<8)*tickSpacing)
		ps.HighestTick = min(math.MaxTick, ((int(startBitmap+bitmapQueryRange)<<8)+255)*tickSpacing)
	}
	return ps
}

func (ps *PoolState) NewPool(token0, token1 token.Token, fee uint64) *Pool {
	return NewPool(
		token0,
		token1,
		fee,
		uint256.MustFromBig(ps.Slot0.SqrtPriceX96),
		uint256.MustFromBig(ps.Liquidity),
		int(ps.Slot0.Tick.Int64()),
		int(ps.TickSpacing.Int64()),
		ps.Ticks,
		ps.TickBitmap,
		ps.FlatTicks,
	)
}

func (ps *PoolState) ModifyPosition(tickLower, tickUpper int, liquidityDelta *big.Int) (*PoolState, error) {
	if tickLower < ps.LowestTick || tickLower > ps.HighestTick || tickUpper < ps.LowestTick || tickUpper > ps.HighestTick {
		return nil, math.ErrInvalidTick
	}
	c := ps.clone()
	c.updatePosition(tickLower, tickUpper, liquidityDelta)
	tick := int(c.Slot0.Tick.Int64())
	if tick > tickLower && tick < tickUpper {
		c.Liquidity = c.Liquidity.Add(c.Liquidity, liquidityDelta)
	}
	return c, nil
}

func (ps *PoolState) Swap(sqrtPriceX96, tick, liquidity *big.Int) (*PoolState, error) {
	newTick := int(tick.Int64())
	if newTick <= ps.LowestTick || newTick >= ps.HighestTick {
		return nil, math.ErrInvalidTick
	}
	c := ps.clone()
	c.Slot0.SqrtPriceX96 = sqrtPriceX96
	c.Slot0.Tick = tick
	c.Liquidity = liquidity
	return c, nil
}

func (ps *PoolState) clone() *PoolState {
	return &PoolState{
		Slot0:       ps.Slot0,
		Liquidity:   new(big.Int).Set(ps.Liquidity),
		TickSpacing: ps.TickSpacing,
		TickBitmap:  ps.TickBitmap,
		Ticks:       ps.Ticks,
		FlatTicks:   ps.FlatTicks,
		LowestTick:  ps.LowestTick,
		HighestTick: ps.HighestTick,
	}
}

func (ps *PoolState) updatePosition(tickLower, tickUpper int, liquidityDelta *big.Int) {
	var flippedLower bool
	var flipperUpper bool

	if liquidityDelta.Cmp(constants.BigZero) != 0 {
		ps.Ticks, flippedLower = ps.Ticks.update(tickLower, liquidityDelta, false)
		ps.Ticks, flipperUpper = ps.Ticks.update(tickUpper, liquidityDelta, true)
		tickSpacing := int(ps.TickSpacing.Int64())
		if flippedLower {
			ps.TickBitmap = ps.TickBitmap.flipTick(tickLower, tickSpacing, ps.FlatTicks)
		}
		if flipperUpper {
			ps.TickBitmap = ps.TickBitmap.flipTick(tickUpper, tickSpacing, ps.FlatTicks)
		}
	}

	if liquidityDelta.Cmp(constants.BigZero) < 0 {
		if flippedLower {
			ps.Ticks.clear(tickLower)
		}
		if flipperUpper {
			ps.Ticks.clear(tickUpper)
		}
	}
}

func (ps *PoolState) MaxBitmapQueryRange() int32 {
	tick := int32(ps.Slot0.Tick.Int64())
	if tick < 0 {
		tick = -tick
	}
	tick += math.MaxTick
	if ps.FlatTicks {
		return min(math.MaxFlatBitmapQueryRange, tick>>8)
	}
	tickSpacing := int32(ps.TickSpacing.Int64())
	return min(math.MaxBitmapQueryRange, (tick>>8)/tickSpacing)
}

func (ps *PoolState) RequireAmplifyBitmapQueryRange(br int32) bool {
	if len(ps.Ticks) <= 1 {
		return true
	}
	tick := ps.Slot0.Tick.Int64()
	if ps.LowestTick > math.MinTick && tick <= ps.Ticks[0].Index.Int64() {
		return true
	}
	if ps.HighestTick < math.MaxTick && tick >= ps.Ticks[len(ps.Ticks)-1].Index.Int64() {
		return true
	}
	return false
}
