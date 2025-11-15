package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/clober"
	"backend.v3/protocol/name"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerMonadFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wmonad, nil))

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2Monad,
		common.HexToAddress("0x02a84c1b3BBD7401a5f7fa98a384EBC70bB5749E"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3Monad,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// PurpsExchange
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PurpsExchangeMonad,
		common.HexToAddress("0xAfE4d3eB898591ACe6285176b26f0F5BEb894447"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// CloberV2
	ctx.MustRegisterFactory(
		clober.NewCloberV2ProtocolFactory(
			ctx,
			name.CloberV2Monad,
			common.HexToAddress("0x19b68a2b909d96c05b623050c276fbd457de8e83"),
			common.HexToAddress("0x6657d192273731c3cac646cc82d5f28d0cbe8ccc"),
			common.HexToAddress("0xe424c211e2ed8a5b6d1c57fa493c41715568d238"),
			"https://subgraph.clober.io/subgraphs/name/v2-subgraph-monad-mainnet",
			true,
			100,
		),
	)

	// BeanV2
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.BeanV2Monad,
		common.HexToAddress("0x8Bb9727Ca742C146563DccBAFb9308A234e1d242"),
		common.HexToAddress("0xfF4a06e3eb9561f4605E5274EA25c13060e60C37"),
		traderjoe.DefaultBinSteps,
	))

	// OctoSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Octo,
		common.HexToAddress("0xCe104732685B9D7b2F07A09d828F6b19786cdA32"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OctoV2,
			common.HexToAddress("0x30Db57A29ACf3641dfc3885AF2e5f1F5A408D9CB"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Octo,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
			},
		),
	)

}
