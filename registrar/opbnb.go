package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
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

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2OpBnb,
		common.HexToAddress("0x02a84c1b3BBD7401a5f7fa98a384EBC70bB5749E"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3OpBnb,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x6dd434082EAB5Cd134B33719ec1FF05fE985B97b"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)
}
