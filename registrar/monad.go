package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/clober"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/kuru"
	"backend.v3/protocol/nadfun"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/something"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var monadTokens = map[string]token.Token{
	"ausd":  token.NewPartialToken(chain.Monad, common.HexToAddress("0x00000000eFE302BEAA2b3e6e1b18d08D69a9012a"), 6),
	"usdc":  token.NewPartialToken(chain.Monad, common.HexToAddress("0x754704Bc059F8C67012fEd69BC8A327a5aafb603"), 6),
	"usdt0": token.NewPartialToken(chain.Monad, common.HexToAddress("0xe7cd86e13AC4309349F30B3435a9d337750fC82D"), 6),
}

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
			"https://api.subgraph.ormilabs.com/api/public/27ad58eb-e12c-4b7b-8df8-0560d8e26b37/subgraphs/v2-subgraph-monad/latest/gn",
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

	// Capricorn
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Capricorn,
			common.HexToAddress("0x6B5F564339DbAD6b780249827f2198a841FEB7F3"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Capricorn,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
			},
		),
	)

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2Monad,
		common.HexToAddress("0x182a927119D56008d921126764bF884221b10f59"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Monad,
			common.HexToAddress("0x204FAca1764B154221e35c0d20aBb3c525710498"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
			},
		),
	)
	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithLens(
		ctx,
		name.UniswapV4Monad,
		common.HexToAddress("0x188d586Ddcf52439676Ca21A244753fA19F9Ea8e"),
		common.HexToAddress("0x77395F3b2E73aE90843717371294fa97cC419D64"),
		common.HexToAddress("0x0D97Dc33264bfC1c226207428A79b26757fb9dc3"),
		config.TheGraphUrl("3kaAG19ytkGfu8xD7YAAZ3qAQ3UDJRkmKH2kHUuyGHah"),
		nil,
		common.HexToAddress("0x2d6b88E2B1f8F69c039375fcea4DEB0f5CBe3A71"),
	))

	// LFJ V2.2
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.LfjV22Monad,
		common.HexToAddress("0xb43120c4745967fa9b93E79C149E66B0f2D6Fe0c"),
		common.HexToAddress("0x7E19B0d2d2D3A9C8dD05c72acE0EA5398c09d381"),
		traderjoe.DefaultBinSteps,
	))

	// LFJ
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.LfjV1Monad,
		common.HexToAddress("0xe32D45C2B1c17a0fE0De76f1ebFA7c44B7810034"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiMonad,
		common.HexToAddress("0x8c7d3063579BdB0b90997e18A770eaE32E1eBb08"),
		common.HexToAddress("0xCb1A2bf32759fF8214D8F96EE032db7624E59fb5"),
		izumi.ExtendedFees,
	))

	// MondayTrade
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.MondayTrade,
			common.HexToAddress("0xC1e98D0A2a58fB8aBd10ccc30a58efff4080Aa21"),
			append(uniswap.DefaultV3Fees, 300),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.MondayTrade,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
			},
		),
	)

	// Kuru
	ctx.MustRegisterFactory(kuru.NewKuruProtocolFactory(
		ctx,
		name.KuruMonad,
		common.HexToAddress("0xd651346d7c789536ebf06dc72aE3C8502cd695CC"),
		"https://api.kuru.io/",
	))

	// AethonSwap
	// ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
	// 	ctx,
	// 	name.AethonSwap,
	// 	common.HexToAddress("0x05aA1d36F78D1242C40b3680d38EB1feE7060c20"),
	// 	algebra.Config{
	// 		Variant:        variant.AethonSwap,
	// 		StateMulticall: common.HexToAddress("0x0659189848da6C3124Df1E3E56b08817F171F8Ab"),
	// 		FlatTicks:      true,
	// 	},
	// ))

	// ZkSwapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ZkSwapMonad,
		common.HexToAddress("0x0ff16867BcaC3C5fdc2dc73558e3F8e2ed89EEA2"),
		&uniswap.Fee{
			Numerator:   100,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(common.HexToAddress("0x0ff16867BcaC3C5fdc2dc73558e3F8e2ed89EEA2"), uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ZkSwapV3Monad,
			common.HexToAddress("0xf5Cf2b71B8B368c84C4C4903AF453E790d392285"),
			append(uniswap.DefaultV3Fees, 400, 1000, 2000, 5000, 20000, 30000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.ZkSwap,
				StateMulticall:      common.HexToAddress("0x804C44cec51b24E9f20447f8d21ba153403280d1"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	ctx.MustRegisterFactory(staking.NewaPrioriProtocolFactory(
		ctx,
		name.AprioriMonad,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0c65A0BC65a5D819235B71F554D210D3F80E0852"), 18), // aprMON
		token.EtherOnChain(ctx.ChainId()),
		common.HexToAddress("0x0c65A0BC65a5D819235B71F554D210D3F80E0852"), // aprMON
	))

	ctx.MustRegisterFactory(staking.NewGMonProtocolFactory(
		ctx,
		name.Magma,
		token.EtherOnChain(ctx.ChainId()),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8498312A6B3CbD158bf0c93AbdCF29E6e4F55081"), 18), // gMON
	))

	// Pinot
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PinotV2,
		common.HexToAddress("0x82A70cAbe732542996A57455AFfec578b4061322"),
		&uniswap.Fee{
			Numerator:   25,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("feeBP")
			},
			Normalizer: func(fee any) *big.Int { return fee.(*big.Int) },
		},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PinotV3,
			common.HexToAddress("0x7716F310d62Aee3d009fd94067c627fe7E2f2aA9"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Pinot,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
			},
		),
	)

	// Swyrl
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Swyrl,
			common.HexToAddress("0xD158CDfeC90E9429A290c3144Afeb72E8C23603a"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, solidly.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("fee")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					fn := result[0].(*big.Int)
					return []*big.Int{fn.Div(fn, big.NewInt(100))}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SwyrlV3,
			common.HexToAddress("0x02a898F85a6984213Ac6d2577ff3406394172abf"),
			[]uint64{1, 5, 10, 50, 100, 200},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Swyrl,
				StateMulticall: common.HexToAddress("0x455821F32C84586AE39A2C4A274B03AF86ff59Cf"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
						return mc.Call("fee")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Monad,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0xAeE024fAA57C4DB20ac0666a1D5297d5F1c95AfE"),
	))

	ctx.MustRegisterFactory(nadfun.NewNadFunProtocolFactory(
		ctx,
		name.NadFun,
		common.HexToAddress("0x6F6B8F1a20703309951a5127c45B49b1CD981A22"),
		common.HexToAddress("0x7e78A8DE94f21804F7a17F4E8BF9EC2c872187ea"),
		common.HexToAddress("0xA7283d07812a02AFB7C09B60f8896bCEA3F90aCE"),
	))

	// Atlantis
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.AtlantisMonad,
		common.HexToAddress("0x10253594A832f967994b44f33411940533302ACb"),
		algebra.Config{
			Variant:        variant.Atlantis,
			StateMulticall: common.HexToAddress("0x0659189848da6C3124Df1E3E56b08817F171F8Ab"),
			FlatTicks:      true,
		},
	))

	// Something
	ctx.MustRegisterFactory(something.NewCurveProtocolFactory(
		ctx,
		name.Something,
		common.HexToAddress("0x00F4353C69039b25c9338097FfF51099981E00ce"),
	))

	// SomeSwap
	ctx.MustRegisterFactory(uniswap.NewSomeProtoclFactory(
		ctx,
		name.SomeSwap,
		common.HexToAddress("0x00008A3c1077325Bb19cd93e5a0f1E95144700fa"),
		common.HexToAddress("0x000799B28aE9C3E9ca70B7Ff67b191519ab80fee"),
	))

	registerMonadCurves(ctx)

}

func registerMonadCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Monad)

	// CurveV1
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveMonad,
			common.HexToAddress("0x876420EE55cB0F155b48F4981ca9E2dCa0Be480c"),
		).AddNg(
			common.HexToAddress("0x2d84d79c852f6842abe0304b70bbaa1506add457"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4917a5ec9fCb5e10f47CBB197aBe6aB63be81fE8"), 18), // AZND
			monadTokens["ausd"],
		).AddNg(
			common.HexToAddress("0x942644106B073E30D72c2C5D7529D5C296ea91ab"),
			monadTokens["ausd"],
			monadTokens["usdc"],
			monadTokens["usdt0"],
		).AddNg(
			common.HexToAddress("0x269b47978f4348c96f521658ef452ff85906fcfe"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9c82eB49B51F7Dc61e22Ff347931CA32aDc6cd90"), 18), // loAZND
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4917a5ec9fCb5e10f47CBB197aBe6aB63be81fE8"), 18), // AZND
		).AddNg(
			common.HexToAddress("0x1E8D78e9b3f0152D54d32904B7933f1cFE439Df1"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x336D414754967C6682B5A665C7DAF6F1409E63e8"), 18), // MUBOND
			monadTokens["ausd"],
		),
	)
}
