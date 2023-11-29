package entities

import (
	"math/big"

	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type Slot0 struct {
	SqrtPriceX96               *big.Int `json:"sqrtX96"`
	Tick                       *big.Int `json:"tick"`
	ObservationIndex           uint16   `json:"obIdx"`
	ObservationCardinality     uint16   `json:"obCard"`
	ObservationCardinalityNext uint16   `json:"obCardNext"`
	FeeProtocol                uint32   `json:"fee"` // big enough to hold all variants
	Unlocked                   bool     `json:"unlocked"`
}

type Observation struct {
	BlockTimestamp                    uint32   `json:"blockTs"`
	TickCumulative                    *big.Int `json:"tickCum"`
	SecondsPerLiquidityCumulativeX128 *big.Int `json:"secPerLiqCum"`
	Initialized                       bool     `json:"initialized"`
}

type PoolState struct {
	Pool                common.Address `json:"pool"`
	BlockTimestamp      *big.Int       `json:"blockTs"`
	Slot0               Slot0          `json:"slot0"`
	Liquidity           *big.Int       `json:"liq"`
	TickSpacing         *big.Int       `json:"tickSpacing"`
	MaxLiquidityPerTick *big.Int       `json:"maxLiqPerTick"`
	Observation         Observation    `json:"ob"`
	TickBitmap          TickBitmap     `json:"tickBitmap"`
	Ticks               Ticks          `json:"ticks"`
}

func (p *PoolState) NewPool(token0, token1 token.Token, fee uint64) *Pool {
	return NewPool(token0, token1, fee, p.Slot0.SqrtPriceX96, p.Liquidity, int(p.Slot0.Tick.Int64()), int(p.TickSpacing.Int64()), p.Ticks, p.TickBitmap)
}
