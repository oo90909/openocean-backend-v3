package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerTelosFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wtlos, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapTelos,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// WagyuSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.WagyuSwap,
		common.HexToAddress("0x0FDa64Df803a75dbA856706A1eCfE76D3bC9E65A"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SwapSicle
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SwapSicle,
		common.HexToAddress("0xB630F53DF13645BFF0Ef55eB44a8a490a7DD4514"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
}
