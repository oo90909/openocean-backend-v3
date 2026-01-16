package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/name"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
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
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x688e72142674041f8f6af4c808a4045ca1d6ac82"), 6),  // BYUSD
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

	// Arbera
	ctx.MustRegisterFactory(staking.NewArberaWrapperFactory(
		ctx,
		name.Arbera,
		common.HexToAddress("0xf4735ba574964B7754c2F165146911f03ec94D30"),
	))
	ctx.MustRegisterFactory(staking.NewArberaZapFactory(
		ctx,
		name.Arbera,
		common.HexToAddress("0xcEc42C8ddcC73065090d36DB1E17188D0767fcC6"),
		common.HexToAddress("0xdC06ec361CF28a610B2f0fC3D25854cF68141610"),                                           // brLBGT/brarBERO v2 pool
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBaadCC2962417C01Af99fb2B7C75706B9bd6Babe"), 18), // LBGT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFace73a169e2CA2934036C8Af9f464b5De9eF0ca"), 18), // stLBGT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x883899D0111d69f85Fdfd19e4B89E613F231B781"), 18), // brLBGT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFa7767BBB3d832217ABaa86e5f2654429B3BF29F"), 18), // arBERO
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0C1f965EB5221B8Daca960dAc1cCfdA5a97B7Dd7"), 18), // brarBERO
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3fd02eaDDb07080b8E2640aFb6D52F10D6396926"), 18), // starBERO
	))

	//sWBERA
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.SwBera,
			token.EtherOnChain(ctx.ChainId()).Wrapped(),                                                                 // wBera
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x118D2cEeE9785eaf70C15Cd74CD84c9f8c3EeC9a"), 18), // sWBERA
		),
	)

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleBera,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// WiBGT
	ctx.MustRegisterFactory(
		staking.NewWiBGTProtocolFactory(
			ctx,
			name.WiBGTBera,

			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xac03CABA51e17c86c921E1f6CBFBdC91F8BB2E6b"), 18), //
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4f3C10D2bC480638048Fa67a7D00237a33670C1B"), 18), //
		),
	)

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Bera,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x14B435b68e031226ACc4d328a69e294686C3176e"),
	))

}
