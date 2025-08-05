package kyber

import (
	"math/big"

	"backend.v3/abis/generated/kyber"
	"backend.v3/constants"
	"backend.v3/protocol/kyber/entities"
	ue "backend.v3/protocol/uniswap/entities"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/token"
	"github.com/holiman/uint256"
)

type elasticState struct {
	SqrtP             *big.Int       `json:"sqrtP"`
	CurrentTick       *big.Int       `json:"ctick"`
	BaseLiquidity     *big.Int       `json:"baseL"`
	ReinvestLiquidity *big.Int       `json:"reinvestL"`
	TickDistance      *big.Int       `json:"tickDist"`
	Ticks             entities.Ticks `json:"ticks"`
	Balance0          *big.Int       `json:"b0"`
	Balance1          *big.Int       `json:"b1"`
	TotalSupply       *big.Int       `json:"supply"`
}

func (s *elasticState) NewPool(token0, token1 token.Token, fee uint64) *entities.Pool {
	return entities.NewPool(token0, token1, fee, s.SqrtP, s.BaseLiquidity, s.ReinvestLiquidity, int(s.CurrentTick.Int64()), s.Ticks)
}

func (s *elasticState) NewUniswapPool(token0, token1 token.Token, fee uint64) *ue.Pool {
	return ue.NewPool(
		token0,
		token1,
		fee,
		uint256.MustFromBig(s.SqrtP),
		uint256.MustFromBig(s.BaseLiquidity),
		int(s.CurrentTick.Int64()),
		int(s.TickDistance.Int64()),
		s.Ticks,
		s.Ticks,
		false,
	)
}

func (s *elasticState) onMint(event *kyber.KyberElasticPoolMint) (*elasticState, error) {
	tickLower := int(event.TickLower.Int64())
	tickUpper := int(event.TickUpper.Int64())
	if s.Ticks.OutOfRange(tickLower) || s.Ticks.OutOfRange(tickUpper) {
		return nil, math.ErrInvalidTick
	}

	liquidityDelta := event.Qty
	ticks := s.Ticks
	ticks = ticks.Update(tickLower, liquidityDelta, true)
	ticks = ticks.Update(tickUpper, liquidityDelta, false)

	tick := int(s.CurrentTick.Int64())
	liquidity := s.BaseLiquidity
	if tick > tickLower && tick < tickUpper {
		liquidity = new(big.Int).Add(liquidity, liquidityDelta)
	}

	return &elasticState{
		SqrtP:             s.SqrtP,
		CurrentTick:       s.CurrentTick,
		BaseLiquidity:     liquidity,
		ReinvestLiquidity: s.ReinvestLiquidity,
		TickDistance:      s.TickDistance,
		Ticks:             ticks,
		Balance0:          new(big.Int).Add(s.Balance0, event.Qty0),
		Balance1:          new(big.Int).Add(s.Balance1, event.Qty1),
		TotalSupply:       s.TotalSupply,
	}, nil
}

func (s *elasticState) onBurn(event *kyber.KyberElasticPoolBurn) (*elasticState, error) {
	tickLower := int(event.TickLower.Int64())
	tickUpper := int(event.TickUpper.Int64())
	if s.Ticks.OutOfRange(tickLower) || s.Ticks.OutOfRange(tickUpper) {
		return nil, math.ErrInvalidTick
	}

	liquidityDelta := new(big.Int).Neg(event.Qty)
	ticks := s.Ticks
	ticks = ticks.Update(tickLower, liquidityDelta, true)
	ticks = ticks.Update(tickUpper, liquidityDelta, false)

	tick := int(s.CurrentTick.Int64())
	liquidity := s.BaseLiquidity
	if tick > tickLower && tick < tickUpper {
		liquidity = new(big.Int).Add(liquidity, liquidityDelta)
	}

	return &elasticState{
		SqrtP:             s.SqrtP,
		CurrentTick:       s.CurrentTick,
		BaseLiquidity:     liquidity,
		ReinvestLiquidity: s.ReinvestLiquidity,
		TickDistance:      s.TickDistance,
		Ticks:             ticks,
		Balance0:          new(big.Int).Sub(s.Balance0, event.Qty0),
		Balance1:          new(big.Int).Sub(s.Balance1, event.Qty1),
		TotalSupply:       s.TotalSupply,
	}, nil
}

func (s *elasticState) onBurnRTokens(event *kyber.KyberElasticPoolBurnRTokens) (*elasticState, error) {
	reinvestLiquidity := s.ReinvestLiquidity
	if event.Qty0.Cmp(constants.BigZero) > 0 || event.Qty1.Cmp(constants.BigZero) > 0 {
		deltaLiquidity := math.MulDivRoundingDown(event.Qty, reinvestLiquidity, s.TotalSupply)
		reinvestLiquidity = new(big.Int).Sub(reinvestLiquidity, deltaLiquidity)
	}

	return &elasticState{
		SqrtP:             s.SqrtP,
		CurrentTick:       s.CurrentTick,
		BaseLiquidity:     s.BaseLiquidity,
		ReinvestLiquidity: reinvestLiquidity,
		TickDistance:      s.TickDistance,
		Ticks:             s.Ticks,
		Balance0:          new(big.Int).Sub(s.Balance0, event.Qty0),
		Balance1:          new(big.Int).Sub(s.Balance1, event.Qty1),
		TotalSupply:       new(big.Int).Sub(s.TotalSupply, event.Qty),
	}, nil
}

func (s *elasticState) onSwap(event *kyber.KyberElasticPoolSwap) (*elasticState, error) {
	tick := int(event.CurrentTick.Int64())
	if s.Ticks.OutOfRange(tick) {
		return nil, math.ErrInvalidTick
	}
	return &elasticState{
		SqrtP:             event.SqrtP,
		CurrentTick:       event.CurrentTick,
		BaseLiquidity:     event.Liquidity,
		ReinvestLiquidity: s.ReinvestLiquidity,
		TickDistance:      s.TickDistance,
		Ticks:             s.Ticks,
		Balance0:          new(big.Int).Add(s.Balance0, event.DeltaQty0),
		Balance1:          new(big.Int).Add(s.Balance1, event.DeltaQty1),
		TotalSupply:       s.TotalSupply,
	}, nil
}
