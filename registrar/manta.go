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

func registerMantaFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethManta, nil))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiManta,
		common.HexToAddress("0x8c7d3063579BdB0b90997e18A770eaE32E1eBb08"),
		common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
		izumi.ExtendedFees,
	))

	// Aperture
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Aperture,
			common.HexToAddress("0x5bd1F6735B80e58aAC88B8A94836854d3068a13a"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Aperture,
				StateMulticall: common.HexToAddress("0xB45373129B4220160b92bd2320869f44d48eCd01"),
			},
		),
	)

	// QuickSwap
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.QuickSwapManta,
			common.HexToAddress("0x56c2162254b0E4417288786eE402c2B41d4e181e"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.QuickSwap,
				StateMulticall: common.HexToAddress("0xB45373129B4220160b92bd2320869f44d48eCd01"),
			},
		),
	)

	// Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OkuManta,
			common.HexToAddress("0x06D830e15081f65923674268121FF57Cc54e4e23"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Oku,
				StateMulticall: common.HexToAddress("0xB45373129B4220160b92bd2320869f44d48eCd01"),
			},
		),
	)
}
