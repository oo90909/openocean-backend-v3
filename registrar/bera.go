package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/name"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerBeraFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wbera, nil))

	// kodiakV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.KodiakV2,
		common.HexToAddress("0x5e705e184d233ff2a7cb1553793464a9d0c3028f"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// kodiakV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.KodiakV3,
			common.HexToAddress("0xD84CBf0B02636E7f53dB9E5e45A616E05d710990"),
			append(uniswap.DefaultV3Fees, 20000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Kodiak,
				StateMulticall:      common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Bulla
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Bulla,
		common.HexToAddress("0x79164EA9C1AA75d19DDFc71eBEAEA8092D1e71CE"),
		algebra.Config{
			Variant:        variant.Bulla,
			StateMulticall: common.HexToAddress("0x12cfe671e9B186f21d9852D69BDBfe3F8Ac9Ecb1"),
			FlatTicks:      true,
		},
	))

	// HoneySwap
	ctx.MustRegisterFactory(staking.NewHoneyProtocolFactory(
		ctx,
		name.HoneySwap,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x549943e04f40284185054145c6e4e9568c1d3241"), 6),  // USDC.e
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfcbd14dc51f0a4d49d5e53c2e0950e0bc26d0dce"), 18), // Honey
		common.HexToAddress("0xA4aFef880F5cE1f63c9fb48F661E27F8B4216401"),
	))

	// BeraSwap
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BeraSwap,
		common.HexToAddress("0x4Be03f781C497A489E3cB0287833452cA9B9E80B"),
		"https://chgbtcc9ffu7rbdw2kmu4urwy.stellate.sh/",
		balancer.BeraSwapPoolQuery,
	))

	// burrbear
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.Burrbear,
		common.HexToAddress("0xBE09E71BDc7b8a50A05F7291920590505e3C7744"),
		"https://api.goldsky.com/api/public/project_cluukfpdrw61a01xag6yihcuy/subgraphs/berachain/prod/gn",
		nil,
	))

	// Memeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MemeSwap,
		common.HexToAddress("0x80DA434B49b4d3481aF81D58Eaa3817c888377d4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// yBera
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.YBera,
			token.EtherOnChain(ctx.ChainId()).Wrapped(),                                                                 // Bera
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x982940eBfC5caa2F5b5a82AAc2Dfa99F18BB7dA4"), 18), // yBera
		),
	)
	// yHONEY
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.YHoney,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFCBD14DC51f0A4d49d5E53C2E0950e0bC26d0Dce"), 18), // Honey
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xC82971BcFF09171e16Ac08AEE9f4EA3fB16C3BDC"), 18), // yHoney
		),
	)

	// Beradrome
	ctx.MustRegisterFactory(staking.NewBeroProtocolFactory(
		ctx,
		name.Beradrome,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFCBD14DC51f0A4d49d5E53C2E0950e0bC26d0Dce"), 18), // Honey
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7838CEc5B11298Ff6a9513Fa385621B765C74174"), 18), // Bero
		common.HexToAddress("0x7838CEc5B11298Ff6a9513Fa385621B765C74174"),
	))

}
