package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerTelosFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wtlos, nil))

	// SushiSwap
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.SushiSwapTelos,
	// 	common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
	// 	&uniswap.Fee{Numerator: 3, Denominator: 1000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// WagyuSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.WagyuSwap,
		common.HexToAddress("0x0FDa64Df803a75dbA856706A1eCfE76D3bC9E65A"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// VelocoreVolatile
	// ctx.MustRegisterFactory(velocore.NewVelocoreVolatileFactory(
	// 	ctx,
	// 	name.VelocoreVolatileTelos,
	// 	common.HexToAddress("0x92791129124e78097874E9a465beA205cf3598D7"),
	// 	common.HexToAddress("0x0117A9094c29e5A3D24ae608264Ce63B15b631d9"),
	// ))

	// VelocoreStable
	// ctx.MustRegisterFactory(
	// 	velocore.NewVelocoreStableProtocolFactory(
	// 		ctx,
	// 		name.VelocoreStableTelos,
	// 		common.HexToAddress("0x0117A9094c29e5A3D24ae608264Ce63B15b631d9"),
	// 		common.HexToAddress("0x5123EE9A02b7435988D4B120633d045EF6a0159B"),
	// 	).Add(
	// 		common.HexToAddress("0x3c82fA372DD51cBfDD929dCb4f1b92fe752f0d56"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8D97Cea50351Fb4329d591682b148D43a0C3611b"), 6), // USDC
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x975ed13fa16857e83e7c493c7741d556eaad4a3f"), 6), // USDT
	// 	),
	// )

	// Symmetric
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.Symmetric,
		common.HexToAddress("0xbccc4b4c6530F82FE309c5E845E50b5E9C89f2AD"),
		"https://thegraph.telos.net/subgraphs/name/symmetric-telos/symmetric-telos-graph",
		nil,
	))

	// SwapSicleV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SwapSicleV3Telos,
		common.HexToAddress("0xA09BAbf9A48003ae9b9333966a8Bda94d820D0d9"),
		algebra.Config{
			Variant:             variant.SwapSicle,
			StateMulticall:      common.HexToAddress("0xA9f983a0D33a6Fa782ddD29C93649F7D65dF4DD9"),
			StatePoolNormalizer: algebra.AlgebraStatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// VelocimeterCarbon
	// ctx.MustRegisterFactory(
	// 	bancor.NewBancorCarbonProtocolFactory(
	// 		ctx,
	// 		name.VelocimeterCarbon,
	// 		common.HexToAddress("0xb4A4f26eC3A4Fd405468A610ba811720Ecd9E4d4"),
	// 	),
	// )

	// Meridian
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Meridian,
		common.HexToAddress("0x1F2542D8F784565D526eeaDC9F1ca8Fbb75e5996"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkTelos,
		common.HexToAddress("0x47c3163e691966f8c1b93B308A236DDB3C1C592d"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Telos,
			common.HexToAddress("0xcb2436774C3e191c85056d248EF4260ce5f27A9D"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x4E6b18217AC75A779262c20B3Cc07050cBe7282B"),
			},
		),
	)
}
