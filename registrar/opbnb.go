package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerOpBnbFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WbnbOp, nil))

	// BinarySwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.BinarySwap,
		common.HexToAddress("0xd50aaE6C73E2486B0Da718D23F35Dcf5aad25911"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// LuigiSwap
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.LuigiSwap,
	// 	common.HexToAddress("0x0dAe6d22182c20AB9150a4DCB3160591Dc41027a"),
	// 	&uniswap.Fee{Numerator: 25, Denominator: 10000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// CubiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.CubiSwap,
		common.HexToAddress("0xE6c8488a3078f474D0B75E4ac06a369e3Fb39d76"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
}
