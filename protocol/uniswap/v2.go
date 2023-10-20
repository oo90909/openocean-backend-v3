package uniswap

import (
	"math/big"

	"backend.v3/protocol"
)

type reserves struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
}

type UniswapV2LikeProtocolFactory struct {
	protocol.BaseFactory[reserves]
}
