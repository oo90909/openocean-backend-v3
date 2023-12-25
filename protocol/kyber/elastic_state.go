package kyber

import (
	"math/big"

	"backend.v3/protocol/kyber/entities"
	"backend.v3/token"
)

type elasticState struct {
	SqrtP              *big.Int       `json:"sqrtP"`
	CurrentTick        *big.Int       `json:"ctick"`
	NearestCurrentTick *big.Int       `json:"nctick"`
	Locked             bool           `json:"locked"`
	BaseLiquidity      *big.Int       `json:"baseL"`
	ReinvestLiquidity  *big.Int       `json:"reinvestL"`
	TickDistance       *big.Int       `json:"tickDist"`
	Ticks              entities.Ticks `json:"ticks"`
	Balance0           *big.Int       `json:"b0"`
	Balance1           *big.Int       `json:"b1"`
}

func (s *elasticState) NewPool(token0, token1 token.Token, fee uint64) *entities.Pool {
	return entities.NewPool(token0, token1, fee, s.SqrtP, s.BaseLiquidity, s.ReinvestLiquidity, int(s.CurrentTick.Int64()), s.Ticks)
}
