package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerBeraTestFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wbera, nil))

	// kodiakV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.KodiakV2,
		common.HexToAddress("0xb08Bfed214ba87d5d5D07B7DA573010016C44488"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// kodiakV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.KodiakV3,
			common.HexToAddress("0x217Cd80795EfCa5025d47023da5c03a24fA95356"),
			append(uniswap.DefaultV3Fees, 20000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Kodiak,
				StateMulticall:      common.HexToAddress("0xa2A2E36C1B21623B43D71224A57b38f20B5ccF68"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)
	// Izumi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiBeraTest,
		common.HexToAddress("0x64c2F1306b4ED3183E7B345158fd01c19C0d8c5E"),
		common.HexToAddress("0x6c6575814375b6BbD550E3cb85141d2ADB106319"),
		izumi.ExtendedFees,
	))

	// Memeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MemeSwap,
		common.HexToAddress("0xF9Bd34d8e9927D8352e79DBee1992ff3e515D4D5"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	//Honeypot
	// ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
	// 	ctx,
	// 	name.Honeypot,
	// 	common.HexToAddress("0xB21b59d368e04b6a55ca7Fb78DEaF0c82fD289cC"),
	// 	algebra.Config{
	// 		Variant:             variant.Honeypot,
	// 		StateMulticall:      common.HexToAddress("0x7F727EB80183D5dE9bdd11dF6b8C402bab1DF147"),
	// 		StateMulticallAbi:   algebra.SpiritV3StateMultciallAbi,
	// 		StatePoolNormalizer: algebra.SpiritV3StatePoolNormalizer,
	// 		FlatTicks:           true,
	// 	},
	// ))
}
