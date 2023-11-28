package entities

import "math/big"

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

type TickMapping struct {
	Index *big.Int `json:"idx"`
	Value Tick     `json:"v"`
}

type Ticks []TickMapping

type TickBitmap []TickBitmapMapping
