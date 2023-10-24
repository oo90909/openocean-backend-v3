package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerBscFactories(ctx protocol.Context) {
	// WBNB
	ctx.RegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WBNB, nil))

	// PancakeV2
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2,
		common.HexToAddress(""),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		nil,
	))
}
