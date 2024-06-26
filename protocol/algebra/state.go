package algebra

import (
	"math/big"

	"backend.v3/abis/generated/algebra"
	"backend.v3/constants"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/state"
)

type poolState struct {
	*entities.PoolState

	Fees []uint64 `json:"fees"`
}

func (ps *poolState) Ensure(bitmapQueryRange int16) *poolState {
	ps.PoolState = ps.PoolState.Ensure(bitmapQueryRange)
	return ps
}

func (ps *poolState) ModifyPosition(tickLower, tickUpper int, liquidityDelta *big.Int) (*poolState, error) {
	pool, err := ps.PoolState.ModifyPosition(tickLower, tickUpper, liquidityDelta)
	if err != nil {
		return nil, err
	}
	return &poolState{PoolState: pool, Fees: ps.Fees}, err
}

func (ps *poolState) Swap(sqrtPriceX96, tick, liquidity *big.Int) (*poolState, error) {
	pool, err := ps.PoolState.Swap(sqrtPriceX96, tick, liquidity)
	if err != nil {
		return nil, err
	}
	return &poolState{PoolState: pool, Fees: ps.Fees}, err
}

type algebraState struct {
	Pool        *poolState `json:"pool"`
	Balance0    *big.Int   `json:"b0"`
	Balance1    *big.Int   `json:"b1"`
	BitmapRange int32      `json:"br"`
}

func (s *algebraState) onMint(event *algebra.AlgebraPoolMint) (*algebraState, error) {
	tickLower := event.BottomTick.Int64()
	tickUpper := event.TopTick.Int64()
	liquidityDelta := event.LiquidityAmount
	pool, err := s.Pool.ModifyPosition(int(tickLower), int(tickUpper), liquidityDelta)
	if err != nil {
		return nil, err
	}
	return &algebraState{
		Pool:        pool,
		Balance0:    new(big.Int).Add(s.Balance0, event.Amount0),
		Balance1:    new(big.Int).Add(s.Balance1, event.Amount1),
		BitmapRange: s.BitmapRange,
	}, nil
}

func (s *algebraState) onBurn(event *algebra.AlgebraPoolBurn) (*algebraState, error) {
	tickLower := event.BottomTick.Int64()
	tickUpper := event.TopTick.Int64()
	liquidityDelta := new(big.Int).Neg(event.LiquidityAmount)
	pool, err := s.Pool.ModifyPosition(int(tickLower), int(tickUpper), liquidityDelta)
	if err != nil {
		return nil, err
	}
	return &algebraState{
		Pool:        pool,
		Balance0:    s.Balance0,
		Balance1:    s.Balance1,
		BitmapRange: s.BitmapRange,
	}, nil
}

func (s *algebraState) onFlash(event *algebra.AlgebraPoolFlash) (*algebraState, error) {
	return &algebraState{
		Pool:        s.Pool,
		Balance0:    new(big.Int).Add(s.Balance0, event.Paid0),
		Balance1:    new(big.Int).Add(s.Balance1, event.Paid1),
		BitmapRange: s.BitmapRange,
	}, nil
}

func (s *algebraState) onCollect(event *algebra.AlgebraPoolCollect) (*algebraState, error) {
	return &algebraState{
		Pool:        s.Pool,
		Balance0:    new(big.Int).Sub(s.Balance0, event.Amount0),
		Balance1:    new(big.Int).Sub(s.Balance1, event.Amount1),
		BitmapRange: s.BitmapRange,
	}, nil
}

func (s *algebraState) onTickSpacing(event *algebra.AlgebraPoolTickSpacing) (*algebraState, error) {
	state := &algebraState{
		Pool: &poolState{
			PoolState: &entities.PoolState{
				Slot0:       s.Pool.Slot0,
				Liquidity:   s.Pool.Liquidity,
				TickSpacing: event.NewTickSpacing,
				TickBitmap:  s.Pool.TickBitmap,
				Ticks:       s.Pool.Ticks,
				LowestTick:  s.Pool.LowestTick,
				HighestTick: s.Pool.HighestTick,
			},
			Fees: s.Pool.Fees,
		},
		Balance0:    s.Balance0,
		Balance1:    s.Balance1,
		BitmapRange: s.BitmapRange,
	}
	return state, nil
}

func (s *algebraState) onFees(fees []uint64) (*algebraState, error) {
	return &algebraState{
		Pool: &poolState{
			PoolState: s.Pool.PoolState,
			Fees:      fees,
		},
		Balance0:    s.Balance0,
		Balance1:    s.Balance1,
		BitmapRange: s.BitmapRange,
	}, nil
}

func (s *algebraState) onSwap(event *algebra.AlgebraPoolSwap) (*algebraState, error) {
	amount0 := event.Amount0
	amount1 := event.Amount1
	if amount0.Cmp(constants.BigZero) < 0 && amount1.Cmp(constants.BigZero) < 0 { // could be possible?
		return nil, state.ErrInvalidLogReceived
	}
	pool, err := s.Pool.Swap(event.Price, event.Tick, event.Liquidity)
	if err != nil {
		return nil, err
	}
	return &algebraState{
		Pool:        pool,
		Balance0:    new(big.Int).Add(s.Balance0, amount0),
		Balance1:    new(big.Int).Add(s.Balance1, amount1),
		BitmapRange: s.BitmapRange,
	}, nil
}
