package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var polygonZkTokens = map[string]token.Token{
	"usdc": token.NewPartialToken(chain.PolygonZk, common.HexToAddress("0xA8CE8aee21bC2A48a5EF670afCc9274C7bbbC035"), 6),
	"usdt": token.NewPartialToken(chain.PolygonZk, common.HexToAddress("0x1E4a5963aBFD975d8c9021ce480b42188849D41d"), 6),
	"dai":  token.NewPartialToken(chain.PolygonZk, common.HexToAddress("0xC5015b9d9161Dca7e18e32f6f25C4aD850731Fd4"), 18),
}

func registerPolygonZkFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethPolygonZk, nil))

	// QuickSwapV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.QuickSwapV3PolygonZk,
		common.HexToAddress("0x4B9f4d2435Ef65559567e5DbFC1BbB37abC43B57"),
		algebra.Config{
			Variant:        variant.QuickswapV3,
			StateMulticall: common.HexToAddress("0xb5D99A61a5d34E3EDfEea052483f49F7a922e248"),
		},
	))

	// DoveSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.DoveSwapV3,
			common.HexToAddress("0xdE474Db1Fa59898BC91314328D29507AcD0D593c"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.DoveSwapV3,
				StateMulticall: common.HexToAddress("0x573d43b31F7E937117b319a4A9f098c0bf72AE05"),
			},
		),
	)

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3PolygonZk,
			common.HexToAddress("0x1b02dA8Cb0d097eB8D57A175b88c7D8b47997506"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x573d43b31F7E937117b319a4A9f098c0bf72AE05"),
			},
		),
	)

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2PolygonZk,
		common.HexToAddress("0x02a84c1b3BBD7401a5f7fa98a384EBC70bB5749E"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3PolygonZk,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x1aA298Ae7c53D8DAFA200ED49608649BFA76a446"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		).Disable(
			common.HexToAddress("0x462f40F6426F90993caC0E240E7980c9Ef8b32B0"),
		),
	)

	// MantisSwap
	// ctx.MustRegisterFactory(
	// 	mantis.NewMantisProtocolFactory(
	// 		ctx,
	// 		name.MantisSwapPolygonZk,
	// 		common.HexToAddress("0x12d41b6DF938C739F00c392575e3FD9292d98215"),
	// 		polygonZkTokens["dai"], polygonZkTokens["usdc"], polygonZkTokens["usdt"],
	// 	),
	// )

	// BalancerV2
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2PolygonZk,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		"https://api.studio.thegraph.com/query/24660/balancer-polygon-zk-v2/version/latest",
		nil,
	))

	// QuickSwapPerp
	// ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
	// 	ctx,
	// 	name.QuickSwapPerp,
	// 	common.HexToAddress("0x99B31498B0a1Dae01fc3433e3Cb60F095340935C"),
	// 	gambit.V1VariantQuick,
	// 	token.EtherOnChain(ctx.ChainId()).Wrapped(),
	// 	polygonZkTokens["usdc"],
	// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xEA034fb02eB1808C2cc3adbC15f447B93CbE08e1"), 8),  // WBTC
	// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xa2036f0538221a77A3937F1379699f44945018d0"), 18), // MATIC
	// 	polygonZkTokens["usdt"],
	// 	polygonZkTokens["dai"],
	// ))

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3PolygonZk,
			common.HexToAddress("0xff83c3c800Fec21de45C5Ec30B69ddd5Ee60DFC2"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x573d43b31F7E937117b319a4A9f098c0bf72AE05"),
			},
		),
	)
}
