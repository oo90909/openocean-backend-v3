package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/fluid"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/mantis"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/rfq/clipper"
	"backend.v3/protocol/rfq/hashflow"
	"backend.v3/protocol/rfq/swaap"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/stabull"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/sushi"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var polygonTokens = map[string]token.Token{
	"dai":     token.NewPartialToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18),
	"usdc.e":  token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6),
	"usdc":    token.NewPartialToken(chain.Polygon, common.HexToAddress("0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359"), 6),
	"usdt":    token.NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6),
	"wbtc":    token.NewPartialToken(chain.Polygon, common.HexToAddress("0x1BFD67037B42Cf73acF2047067bd4F2C47D9BfD6"), 8),
	"weth":    token.NewPartialToken(chain.Polygon, common.HexToAddress("0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619"), 18),
	"link":    token.NewPartialToken(chain.Polygon, common.HexToAddress("0xb0897686c545045aFc77CF20eC7A532E3120E0F1"), 18),
	"uni":     token.NewPartialToken(chain.Polygon, common.HexToAddress("0xb33EaAd8d922B1083446DC23f610c2567fB5180f"), 18),
	"aave":    token.NewPartialToken(chain.Polygon, common.HexToAddress("0xD6DF932A45C0f255f85145f286eA0b292B21C90B"), 18),
	"miMATIC": token.NewPartialToken(chain.Polygon, common.HexToAddress("0xa3Fa99A148fA48D14Ed51d610c367C61876997F1"), 18),
}

func registerPolygonFactories(ctx protocol.Context) {
	// WMATIC
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wmatic, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwap,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	).Disable(
		common.HexToAddress("0xe51d22f05984af2a5d3e354856ffef69d6409106"),
	))

	// Quickswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.QuickSwap,
		common.HexToAddress("0x5757371414417b8C6CAad45bAeF941aBc7d3Ab32"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Cometh
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Cometh,
		common.HexToAddress("0x800b052609c355cA8103E06F022aA30647eAd60a"),
		&uniswap.Fee{Numerator: 5, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Dfyn
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Dfyn,
		common.HexToAddress("0xE7Fb3e833eFE5F9c441105EB65Ef8b261266423B"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PolyZap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PolyZap,
		common.HexToAddress("0x34De5ce6c9a395dB5710119419A7a29baa435C88"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Apeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ApeswapPolygon,
		common.HexToAddress("0xCf083Be4164828f00cAE704EC15a36D711491284"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Waultswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.WaultswapPolygon,
		common.HexToAddress("0xa98ea6356A316b44Bf710D5f9b6b4eA0081409Ef"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// KyberSwap
	// ctx.MustRegisterFactory(
	// 	kyber.NewKyberSwapProtocolFactory(
	// 		ctx,
	// 		name.KyberSwapPolygon,
	// 		common.HexToAddress("0x5f1fe642060b5b9658c15721ea22e982643c095c"),
	// 	),
	// )

	// JetSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.JetSwapPolygon,
		common.HexToAddress("0x668ad0ed2622C62E24f0d5ab6B6Ac1b9D2cD4AC7"),
		&uniswap.Fee{Numerator: 1, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PolyCat
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PolyCat,
		common.HexToAddress("0x477Ce834Ae6b7aB003cCe4BC4d8697763FF456FA"),
		&uniswap.Fee{Numerator: 24, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PolyDex
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PolyDex,
		common.HexToAddress("0xEAA98F7b5f7BfbcD1aF14D0efAa9d9e68D82f640"),
		&uniswap.Fee{Numerator: 10, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Polygon,
			common.HexToAddress("0x1F98431c8aD98523631AE4a59f267346ea31F984"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x9915d29439f736C941594e0c35cF88F96Ab1d3be"),
			},
		),
	)

	// ClipperRfq
	// ctx.MustRegisterFactory(
	// 	clipper.NewClipperRfqProtocolFactory(
	// 		ctx,
	// 		name.ClipperRfqPolygon,
	// 		common.HexToAddress("0x6Bfce69d1Df30FD2B2C8e478EDEC9dAa643Ae3B8"),
	// 		"https://api.clipper.exchange",
	// 	),
	// )
	ctx.MustRegisterFactory(
		clipper.NewClipperRfqV2ProtocolFactory(
			ctx,
			name.ClipperRfqArb,
			common.HexToAddress("0x5a6A62EC6478e4Ee7397Ecd0710B876307Be6a12"),
			"https://blade-api.sushi.com",
		),
	)

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV2Polygon,
			common.HexToAddress("0x8dff5e27ea6b7ac08ebfdf9eb090f32ee9a30fcf"),
			2,
		),
	)
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Polygon,
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			3,
		),
	)

	// DinoSwap
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.DinoSwap,
	// 	common.HexToAddress("0x624Ccf581371F8A4493e6AbDE46412002555A1b6"),
	// 	&uniswap.Fee{Numerator: 18, Denominator: 10000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// Gravity
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Gravity,
		common.HexToAddress("0x3ed75AfF4094d2Aaa38FaFCa64EF1C152ec1Cf20"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Polygon,
			common.HexToAddress("0x79887f65f83bdf15Bcc8736b5e5BcDB48fb8fE13"), // DVM factory
			common.HexToAddress("0x67Df06D0a3c9ab146358C9CE97403C6b00B234d6"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Polygon,
			common.HexToAddress("0xd24153244066F0afA9415563bFC7Ba248bfB7a51"), // DPP factory
			common.HexToAddress("0x67Df06D0a3c9ab146358C9CE97403C6b00B234d6"),
		),
	)

	// Dystopia
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Dystopia,
			common.HexToAddress("0x1d21Db6cde1b18c7E47B0F7F42f4b3F68b9beeC9"),
			&solidly.Fee{
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{solidly.DefaultFeeNumerator}, big.NewInt(2000)
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// Frax
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.FraxPolygon,
		common.HexToAddress("0x54f454d747e037da288db568d4121117eab34e79"),
		&uniswap.Fee{
			Numerator:   100,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return mc.Call("fee")
			},
			Normalizer: func(fee any) *big.Int {
				return new(big.Int).Sub(big.NewInt(10000), fee.(*big.Int))
			},
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// KyberElastic
	// ctx.MustRegisterFactory(
	// 	kyber.NewKyberElasticProtocolFactory(
	// 		ctx,
	// 		name.KyberElasticPolygon,
	// 		common.HexToAddress("0xC7a590291e07B9fe9E64b86c58fD8fC764308C4A"),
	// 		common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
	// 		kyber.DefaultKyberElasticFees,
	// 	),
	// )

	// MMFinance
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MmfPolygon,
		common.HexToAddress("0x7cFB780010e9C861e03bCbC7AC12E013137D47A5"),
		&uniswap.Fee{
			Numerator:   17,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// DodoV1
	ctx.MustRegisterFactory(
		dodo.NewDodoV1ProtocolFactory(
			ctx,
			name.DodoV1Polygon,
			common.HexToAddress("0x357c5E9cfA8B834EDcef7C7aAbD8F9Db09119d11"),
		),
	)

	// Lif3V2
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV2LikeProtocolFactory(
			ctx,
			name.Lif3V2Polygon,
			common.HexToAddress("0x3FB1E7D5d9C974141A5B6E5fa4edab0a7Aa15C6A"),
			&uniswap.Fee{
				Numerator:   5,
				Denominator: 1000,
				NumeratorCall: func(pool common.Address) *multicall.ContractCall {
					c := multicall.NewContract(common.HexToAddress("0x3FB1E7D5d9C974141A5B6E5fa4edab0a7Aa15C6A"), uniswap.FeeFactoryAbi)
					return c.Call("swapFee", pool)
				},
			},
			uniswap.UniswapV2FactoryAbi,
		),
	)

	// Retro
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Retro,
			common.HexToAddress("0x91e1B99072f238352f59e58de875691e20Dc19c1"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Retro,
				StateMulticall: common.HexToAddress("0x9915d29439f736C941594e0c35cF88F96Ab1d3be"),
			},
		),
	)

	// ApeswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ApeswapV3Polygon,
			common.HexToAddress("0x7Bc382DdC5928964D7af60e7e2f6299A1eA6F48d"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.ApeswapV3,
				StateMulticall: common.HexToAddress("0x9915d29439f736C941594e0c35cF88F96Ab1d3be"),
			},
		),
	)

	// Pearl
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Pearl,
			common.HexToAddress("0xEaF188cdd22fEEBCb345DCb529Aa18CA9FcB4FBd"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xEaF188cdd22fEEBCb345DCb529Aa18CA9FcB4FBd"), solidly.FeeFactoryAbi)
					if stable {
						return []*multicall.ContractCall{mc.Call("stableFee")}
					} else {
						return []*multicall.ContractCall{mc.Call("volatileFee")}
					}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					numerator := new(big.Int).Set(result[0].(*big.Int))
					return []*big.Int{numerator.Div(numerator, constants.BigPows[13])}, constants.BigPows[5]
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// Metavault
	ctx.MustRegisterFactory(
		gambit.NewGambitV1ProtocolFactory(
			ctx,
			name.Metavault,
			common.HexToAddress("0x32848e2d3aecfa7364595609fb050a301050a6b4"),
			gambit.V1VariantMetavault,
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			polygonTokens["dai"],
			polygonTokens["usdc.e"],
			polygonTokens["usdt"],
			polygonTokens["wbtc"],
			polygonTokens["weth"],
			polygonTokens["link"],
			polygonTokens["uni"],
			polygonTokens["aave"],
		),
	)

	// MantisSwap
	ctx.MustRegisterFactory(
		mantis.NewMantisProtocolFactory(
			ctx,
			name.MantisSwap,
			common.HexToAddress("0x62Ba5e1AB1fa304687f132f67E35bFC5247166aD"),
			polygonTokens["dai"], polygonTokens["usdc.e"], polygonTokens["usdt"],
		),
	)

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Polygon,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x7Ba560eB735AbDCf9a3a5692272652A0cc81850d"),
	))

	// Native
	// ctx.MustRegisterFactory(native.NewNativeRfqProtocolFactory(
	// 	ctx,
	// 	name.NativePolygon,
	// 	common.HexToAddress("0x8C42Cf13fBEA2Ac15B0Fe5a5F3Cf35EeC65D7d7D"),
	// 	"https://newapi.native.org",
	// 	"589a9336226d9847a2e798314245cb11a030746d",
	// ))

	// Swaap
	ctx.MustRegisterFactory(swaap.NewSwaapRfqProtocolFactory(
		ctx,
		name.SwaapV2Polygon,
		common.HexToAddress("0xd315a9C38eC871068FEC378E4Ce78AF528C76293"),
		"https://api.swaap.finance",
		"AIzaSyB5DLDN5jv_3C0eJVMoPonYmYcJNmUWbSc",
	))

	// VirtuSwap
	ctx.MustRegisterFactory(uniswap.NewVirtuSwapProtocolFactory(
		ctx,
		name.VirtuSwapPolygon,
		common.HexToAddress("0xd4E3668A9C39ebB603f02A6987fC915dBC906B43"),
		common.HexToAddress("0x3E3d15ea98429E546f30215AEfBB69A4244A8Ea9"),
	))

	// HashflowV3
	ctx.MustRegisterFactory(hashflow.NewHashflowV3ProtocolFactory(
		ctx,
		name.HashflowV3Polygon,
		common.HexToAddress("0x55084eE0fEf03f14a305cd24286359A35D735151"),
		"https://api.hashflow.com",
		"f1c17c5d-5b40-412d-9b08-1091df8658fe",
	))

	// QuickSwapV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.QuickSwapV3,
		common.HexToAddress("0x411b0fAcC3489691f28ad58c47006AF5E3Ab3A28"),
		algebra.Config{
			Variant:        variant.QuickswapV3,
			StateMulticall: common.HexToAddress("0x6Ef7263a1c04e87d7A24C001e6E5B01B32FEDd08"),
		},
	).Disable(
		common.HexToAddress("0x5baAFFA2CB0f71aF28A1BD9dCfbb98c95b52fB20"),
		common.HexToAddress("0x4397ea03c0a65e04f6668bc8fa6d9cec87032898"),
	))

	// MeshSwap
	ctx.MustRegisterFactory(uniswap.NewMeshProtocolFactory(
		ctx,
		name.MeshSwap,
		common.HexToAddress("0x9f3044f7f9fc8bc9ed615d54845b4577b833282d"),
		common.HexToAddress("0x10f4A785F458Bc144e3706575924889954946639"),
	))

	// SushiTrident
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiTridentPolygon,
		common.HexToAddress("0x05689fCfeE31FCe4a67FbC7Cab13E74F80A4E288"),
		common.HexToAddress("0x351447fc9bd20A917783E159e61E86EDDA0b0187"),
		common.HexToAddress("0x0319000133d3AdA02600f0875d2cf03D442C3367"),
		false,
	))
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiStablePolygon,
		common.HexToAddress("0x2A0Caa28331bC6a18FF195f06694f90671dE70f2"),
		common.HexToAddress("0x2f28678432edF5243955054cC04a32B18ca63c97"),
		common.HexToAddress("0x0319000133d3AdA02600f0875d2cf03D442C3367"),
		true,
	))
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiTridentPolygon,
		common.HexToAddress("0x28890e3C0aA9B4b48b1a716f46C9abc9B12abfab"),
		common.HexToAddress("0x2f28678432edF5243955054cC04a32B18ca63c97"),
		common.HexToAddress("0x0319000133d3AdA02600f0875d2cf03D442C3367"),
		false,
	))

	// SmarDex
	ctx.MustRegisterFactory(uniswap.NewSmarProtocolFactory(
		ctx,
		name.SmarDexPolygon,
		common.HexToAddress("0x9A1e1681f6D59Ca051776410465AfAda6384398f"),
		common.HexToAddress("0xA8EF6FEa013034E62E2C4A9Ec1CDb059fE23Af33"),
	))

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightPolygon,
			common.HexToAddress("0x6B3712943A913EB9A22B71D4210DE6158c519970"),
			polygonTokens["usdc.e"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x236eeC6359fb44CCe8f97E99387aa7F8cd5cdE1f"), 6),
		),
	)

	// Synapse
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.SynapsePolygon,
			common.HexToAddress("0xBa1001B33bB8294880bE56323d9D8634827Bcb0f"), // SwapDeployer
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5"),
			common.HexToAddress("0x7479e1Bc2F2473f9e78c89B4210eb6d55d33b645"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB6c473756050dE474286bED418B77Aeac39B02aF"), 18), // nUSD
			polygonTokens["dai"], polygonTokens["usdc.e"], polygonTokens["usdt"],
		),
	)

	// CrowdSwap
	ctx.MustRegisterFactory(uniswap.NewRestrictedUniswapV2LikeProtocolFactory(
		ctx,
		name.CrowdSwap,
		common.HexToAddress("0x14Fb5ABeA0578B37D9E1A831Bb7e77Bd3d7684a6"),
		common.HexToAddress("0xd02667662e03EbC6bCD30ff89A737B18a30f7a70"),
		&uniswap.Fee{
			Numerator:   3,
			Denominator: 1000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// BalancerV2
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2Polygon,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("H9oPAbXnobBRq1cB3HDmbZ1E8MWQyJYQjT1QDJMrdbNp"),
		nil,
	))

	// WUSDM
	ctx.MustRegisterFactory(
		staking.NewUsdmWrapperFactory(
			ctx,
			name.WusdmPolygon,
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x59d9356e565ab3a36dd77763fc0d87feaf85508c"), 18), // USDM
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x57F5E098CaD7A3D1Eed53991D4d66C45C9AF7812"), 18), // WUSDM
		),
	)

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkPolygon,
		common.HexToAddress("0xE3BD06c7ac7E1CeB17BdD2E5BA83E40D1515AF2a"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactory(
		ctx,
		name.UniswapV4Polygon,
		common.HexToAddress("0x67366782805870060151383F4BbFF9daB53e5cD6"),
		common.HexToAddress("0x5eA1bD7974c8A611cBAB0bDCAFcB1D9CC9b3BA5a"),
		common.HexToAddress("0x1095692A6237d83C6a72F3F5eFEdb9A670C49223"),
		config.TheGraphUrl("CwpebM66AH5uqS5sreKij8yEkkPcHvmyEs7EwFtdM5ND"),
		nil,
	))

	// Fluid
	ctx.MustRegisterFactory(fluid.NewFluidDexProtocolFactory(
		ctx,
		name.FluidDexPolygon,
		common.HexToAddress("0x18DeDd1cF3Af3537D4e726D2Aa81004D65DA8581"),
	))

	// Stabull
	ctx.MustRegisterFactory(stabull.NewStabullProtocolFactory(
		ctx,
		name.StabullPolygon,
		common.HexToAddress("0x3c60234Db40e6e5b57504E401B1Cdc79D91Faf89"),
		common.HexToAddress("0xf40F8B2010EAB1F1F459956D13a2fF5091070e03"),
		polygonTokens["usdc"],
		[]token.Token{
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0xd2a530170D71a9Cfe1651Fb468E2B98F7Ed7456b"), 6),  // AUDF
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x4eD141110F6EeeAbA9A1df36d8c26f684d2475Dc"), 18), // BRZ
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x12050c705152931cFEe3DD56c52Fb09Dea816C23"), 18), // COPM
			polygonTokens["dai"],
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0xE111178A87A3BFf0c8d18DECBa5798827539Ae99"), 2),  // EURS
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0xFbBE4b730e1e77d02dC40fEdF9438E2802eab3B5"), 6),  // NZDS
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x9cFb3B1b217b41C4E748774368099Dd8Dd7E89A1"), 18), // OFD
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x553d3D295e0f695B9228246232eDF400ed3560B5"), 18), // PAXG
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x87a25dc121Db52369F4a9971F664Ae5e372CF69A"), 6),  // PHPC
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x4Fb71290Ac171E1d144F7221D882BECAc7196EB5"), 6),  // TRYB
			polygonTokens["usdt"],
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0xDC3326e71D45186F113a2F448984CA0e8D201995"), 6),  // XSGD
			token.NewPartialToken(chain.Polygon, common.HexToAddress("0x02567e4b14b25549331fCEe2B56c647A8bAB16FD"), 18), // ZCHF
		},
	))

	registerPolygonCurves(ctx)
}

func registerPolygonCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Polygon)

	//am3crv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE7a24EF0C5e95Ffb0f6684b813A78F2a3AD7D171"), 18)

	// CurveV1
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurvePolygon,
			common.HexToAddress("0x722272D36ef0Da72FF51c5A65Db7b870E2e8D4ee"),
		).AddNg(
			common.HexToAddress("0xd8001cE95A13168AA4F7D70b5298962b7cADf6Dd"),
			polygonTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x59D9356E565Ab3A36dD77763Fc0d87fEaf85508C"), 18),
		),
		// .AddWithConfig(
		// 	common.HexToAddress("0x445FE580eF8d70FF569aB36e80c647af338db351"),
		// 	[]token.Token{
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x27F8D03b3a2196956ED754baDc28D73be8830A6e"), 18),
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1a13F4Ca1d028320A707D99520AbFefca3998b7F"), 6),
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x60D55F02A771d515e077c9C2403a1ef324885CeC"), 6),
		// 	},
		// 	curve.V1Config{
		// 		PoolToken:     common.HexToAddress("0xE7a24EF0C5e95Ffb0f6684b813A78F2a3AD7D171"),
		// 		Underlyings:   []token.Token{polygonTokens["dai"], polygonTokens["usdc.e"], polygonTokens["usdt"]},
		// 		DynamicFee:    true,
		// 		Gas:           500_000,
		// 		PollingBlocks: ctx.ChainId().BlocksInDuration(30 * time.Second), // TODO using complicate aave events to replace polling
		// 	},
		// ).AddMetaWithConfig(
		// 	common.HexToAddress("0x447646e84498552e62ecf097cc305eabfff09308"),
		// 	[]token.Token{polygonTokens["miMATIC"], am3crv},
		// 	curve.V1Config{MetaExecutor: common.HexToAddress("0x5ab5c56b9db92ba45a0b46a207286cd83c15c939"), Gas: 800_000},
		// )
	)

	// CurveV2
	// ctx.MustRegisterFactory(
	// 	curve.NewStaticCurveV2ProtocolFactory(
	// 		ctx,
	// 		name.CurveV2Polygon,
	// 		common.HexToAddress("0xE5De15A9C9bBedb4F5EC13B131E61245f2983A69"),
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0x92215849c439e1f8612b6646060b4e3e5ef822cc"),
	// 		[]token.Token{am3crv, polygonTokens["wbtc"], polygonTokens["weth"]},
	// 		curve.V2Config{MetaExecutor: common.HexToAddress("0x1d8b86e3D88cDb2d34688e87E72F388Cb541B7C8"), Gas: 1_100_000},
	// 	),
	// )
}
