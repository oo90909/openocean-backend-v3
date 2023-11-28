package uniswap

import (
	"math/big"

	"backend.v3/protocol/uniswap/entities"
)

type uniswapV3State struct {
	Pool     *entities.PoolState `json:"pool"`
	Balance0 *big.Int            `json:"b0"`
	Balance1 *big.Int            `json:"b1"`
}
