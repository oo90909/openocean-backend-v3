package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/fluid"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/psm"
	"backend.v3/protocol/rfq/bebop"
	"backend.v3/protocol/rfq/clipper"
	"backend.v3/protocol/rfq/dexalot"
	"backend.v3/protocol/rfq/hashflow"
	"backend.v3/protocol/rfq/swaap"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/sushi"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/usdx"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var arbTokens = map[string]token.Token{
	"usdt":   token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9"), 6),
	"usdc.e": token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8"), 6),
	"usdc":   token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xaf88d065e77c8cC2239327C5EDb3A432268e5831"), 6),
	"dai":    token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1"), 18),
	"wbtc":   token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x2f2a2543B76A4166549F7aaB2e75Bef0aefC5B0f"), 8),
	"frax":   token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x17FC002b466eEc40DaE837Fc4bE5c67993ddBd6F"), 18),
	"link":   token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xf97f4df75117a78c1A5a0DBb814Af92458539FB4"), 18),
	"uni":    token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFa7F8980b0f1E64A2062791cc3b0871572f1F7f0"), 18),
	"arb":    token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x912CE59144191C1204E64559FE8253a0e49E6548"), 18),
	"mim":    token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFEa7a6a0B346362BF88A9e4A88416B77a57D6c2A"), 18),
	"wsteth": token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x5979D7b546E38E414F7E9822514be443A4800529"), 18),
}

func registerArbitrumFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethArb, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapArb,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Arb,
			common.HexToAddress("0x1F98431c8aD98523631AE4a59f267346ea31F984"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x2e39aF5D3FFc2Da5A833749E0dA44450aFB72357"),
			},
		),
	)

	// DodoV1
	ctx.MustRegisterFactory(
		dodo.NewDodoV1ProtocolFactory(
			ctx,
			name.DodoV1Arb,
			common.HexToAddress("0xBcC3401E16C25EaF4d3FeD632ce3288503883B1f"),
		),
	)
	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Arb,
			common.HexToAddress("0xC8fE2440744dcd733246a4dB14093664DEFD5A53"), // DSP factory
			common.HexToAddress("0x6C4E795f3f844010096563449AcbcCD8681A5E45"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Arb,
			common.HexToAddress("0xDa4c4411c55B0785e501332354A036c04833B72b"), // DVM factory
			common.HexToAddress("0x6C4E795f3f844010096563449AcbcCD8681A5E45"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Arb,
			common.HexToAddress("0xa6Cf3d163358aF376ec5e8B7Cc5e102a05FdE63D"), // DPP factory
			common.HexToAddress("0x6C4E795f3f844010096563449AcbcCD8681A5E45"),
		),
	)

	// Swapr
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SwaprArb,
		common.HexToAddress("0x359F20Ad0F42D75a5077e65F30274cABe6f4F01a"),
		&uniswap.Fee{
			Numerator:   25,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// KyberSwap
	ctx.MustRegisterFactory(
		kyber.NewKyberSwapProtocolFactory(
			ctx,
			name.KyberSwapArb,
			common.HexToAddress("0x51e8d106c646ca58caf32a47812e95887c071a62"),
		),
	)

	// Frax
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV2LikeProtocolFactory(
			ctx,
			name.FraxArb,
			common.HexToAddress("0x5Ca135cB8527d76e932f34B5145575F9d8cbE08E"),
			&uniswap.Fee{Numerator: 3, Denominator: 1000},
			uniswap.UniswapV2FactoryAbi,
		),
	)

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Arb,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x28D2B949024FE50627f1EbC5f0Ca3Ca721148E40"),
	))

	// Camelot
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.CamelotArb,
		common.HexToAddress("0x6EcCab422D763aC031210895C81787E87B43A652"),
		solidly.CamelotFactoryAbi,
	))

	// // ClipperRfq
	// ctx.MustRegisterFactory(
	// 	clipper.NewClipperRfqProtocolFactory(
	// 		ctx,
	// 		name.ClipperRfqArb,
	// 		common.HexToAddress("0x769728b5298445BA2828c0f3F5384227fbF590C5"),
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

	// SwapFish
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SwapFish,
		common.HexToAddress("0x71539D09D3890195dDa87A6198B98B75211b72F3"),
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

	// ZyberSwapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ZyberSwapV2,
		common.HexToAddress("0xaC2ee06A14c52570Ef3B9812Ed240BCe359772e7"),
		&uniswap.Fee{
			Numerator:   25,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Sterling
	ctx.MustRegisterFactory(solidly.NewSolidlyLikeProtocolFactory(
		ctx,
		name.Sterling,
		common.HexToAddress("0xF7A23B9A9dCB8d0aff67012565C5844C20C11AFC"),
		&solidly.Fee{
			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
				mc := multicall.NewContract(pool, solidly.FeePoolAbi)
				return []*multicall.ContractCall{mc.Call("swapFeeChosen")}
			},
			Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
				return []*big.Int{solidly.DefaultFeeNumerator}, result[0].(*big.Int)
			},
		},
		solidly.SolidlyFactoryAbi,
	))

	// SolidLizard
	ctx.MustRegisterFactory(solidly.NewSolidlyLikeProtocolFactory(
		ctx,
		name.SolidLizard,
		common.HexToAddress("0x734d84631f00dC0d3FCD18b04b6cf42BFd407074"),
		&solidly.Fee{
			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
				mc := multicall.NewContract(pool, solidly.FeePoolAbi)
				return []*multicall.ContractCall{mc.Call("swapFee")}
			},
			Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
				return []*big.Int{solidly.DefaultFeeNumerator}, result[0].(*big.Int)
			},
		},
		solidly.SolidlyFactoryAbi,
	))

	// MMFinanceV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MmfV2Arb,
		common.HexToAddress("0xfe3699303D3Eb460638e8aDA2bf1cFf092C33F22"),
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

	// MMFinanceV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.MmfV3Arb,
			common.HexToAddress("0x947bc57CEFDd22420C9a6d61387FE4D4cf8A090d"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.MMFinanceV3,
				StateMulticall:      common.HexToAddress("0x1911c4fD8CcCc5931ab39E66779EA4B5A851827A"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// ArbiDex
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ArbiDex,
		common.HexToAddress("0x1C6E968f2E6c9DEC61DB874E28589fd5CE3E1f2c"),
		&uniswap.Fee{
			Numerator:   25,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// ArbiDexV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ArbiDexV3,
			common.HexToAddress("0x855F2c70cf5cb1D56C15ed309a4DfEfb88ED909E"),
			[]uint64{80, 450, 2500, 10000},
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.ArbiDexV3,
				StateMulticall: common.HexToAddress("0x2e39aF5D3FFc2Da5A833749E0dA44450aFB72357"),
			},
		),
	)

	// Chronos
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Chronos,
			common.HexToAddress("0xCe9240869391928253Ed9cc9Bcb8cb98CB5B0722"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xCe9240869391928253Ed9cc9Bcb8cb98CB5B0722"), solidly.FeeFactoryAbi)
					if stable {
						return []*multicall.ContractCall{mc.Call("stableFee")}
					} else {
						return []*multicall.ContractCall{mc.Call("volatileFee")}
					}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// Apeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ApeswapArb,
		common.HexToAddress("0xCf083Be4164828f00cAE704EC15a36D711491284"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Ramses
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Ramses,
			common.HexToAddress("0xAAA20D08e59F6561f242b08513D36266C5A29415"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xAAA20D08e59F6561f242b08513D36266C5A29415"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("pairFee", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// SpartaDex
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SpartaDex,
		common.HexToAddress("0xFe8EC10Fe07A6a6f4A2584f8cD9FE232930eAF55"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SmarDex
	ctx.MustRegisterFactory(uniswap.NewSmarProtocolFactory(
		ctx,
		name.SmarDexArb,
		common.HexToAddress("0x41A00e3FbE7F479A99bA6822704d9c5dEB611F22"),
		common.HexToAddress("0xdd4536dD9636564D891c919416880a3e250f975A"),
	))

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2Arb,
		common.HexToAddress("0x02a84c1b3BBD7401a5f7fa98a384EBC70bB5749E"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3Arb,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x1911c4fD8CcCc5931ab39E66779EA4B5A851827A"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// ChronosV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ChronosV3,
			common.HexToAddress("0x4Db9D624F67E00dbF8ef7AE0e0e8eE54aF1dee49"),
			append([]uint64{20000}, uniswap.DefaultV3Fees...),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.ChronosV3,
				StateMulticall: common.HexToAddress("0x2e39aF5D3FFc2Da5A833749E0dA44450aFB72357"),
			},
		),
	)

	// Magic
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Magic,
		common.HexToAddress("0x015e379Ce0Ff195228b3A9eBDFA13F9afC155Dd7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// HashflowV3
	ctx.MustRegisterFactory(hashflow.NewHashflowV3ProtocolFactory(
		ctx,
		name.HashflowV3Arb,
		common.HexToAddress("0x55084eE0fEf03f14a305cd24286359A35D735151"),
		"https://api.hashflow.com",
		"f1c17c5d-5b40-412d-9b08-1091df8658fe",
	))

	// Arbswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Arbswap,
		common.HexToAddress("0xd394e9cc20f43d2651293756f8d320668e850f1b"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Innoswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.InnoswapArb,
		common.HexToAddress("0x01Ec93c289cB003e741f621cDD4FE837243f8905"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// TraderJoe
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV2ProtocolFactory(
		ctx,
		name.TraderJoeV2Arb,
		common.HexToAddress("0x1886D09C9Ade0c5DB822D85D21678Db67B6c2982"),
		common.HexToAddress("0x573d43b31F7E937117b319a4A9f098c0bf72AE05"),
		traderjoe.DefaultBinSteps,
	))
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.TraderJoeV21Arb,
		common.HexToAddress("0x8e42f2F4101563bF679975178e880FD87d3eFd4e"),
		common.HexToAddress("0xa16a5F6c828FcCD012D8A7E26Bb0c1B5ACddf5CD"),
		traderjoe.DefaultBinSteps,
	))
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.TraderJoeV22Arb,
		common.HexToAddress("0xb43120c4745967fa9b93E79C149E66B0f2D6Fe0c"),
		common.HexToAddress("0xa16a5F6c828FcCD012D8A7E26Bb0c1B5ACddf5CD"),
		traderjoe.DefaultBinSteps,
	))

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Arb,
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			3,
		),
	)

	// ZyberSwapV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.ZyberSwapV3,
		common.HexToAddress("0x9C2ABD632771b433E5E7507BcaA41cA3b25D8544"),
		algebra.Config{
			Variant:        variant.ZyberswapV3,
			StateMulticall: common.HexToAddress("0xA2fB58dd5c9aF18C1195120d0Da54D3b50237953"),
		},
	))

	// SushiTrident
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiTridentArb,
		common.HexToAddress("0xc79Ae87E9f55761c08e346B98dDdf070C9872787"),
		common.HexToAddress("0xf0E1f962e3e6D8E2aF8190B2798c1b4f018fE48D"),
		common.HexToAddress("0x74c764D41B77DBbb4fe771daB1939B00b146894A"),
		false,
	))
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiStableArb,
		common.HexToAddress("0xc2fB256ABa36852DCcEA92181eC6b355f09A0288"),
		common.HexToAddress("0xf0E1f962e3e6D8E2aF8190B2798c1b4f018fE48D"),
		common.HexToAddress("0x74c764D41B77DBbb4fe771daB1939B00b146894A"),
		true,
	))

	// Horiza
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Horiza,
			common.HexToAddress("0x5b1C257B88537d1Ce2AF55a1760336288CcD28B6"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Horiza,
				StateMulticall: common.HexToAddress("0x2e39aF5D3FFc2Da5A833749E0dA44450aFB72357"),
			},
		),
	)

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiNewArb,
		common.HexToAddress("0xCFD8A067e1fa03474e79Be646c5f6b6A27847399"),
		common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
		izumi.DefaultFees,
	))

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightArb,
			common.HexToAddress("0x73cb180bf0521828d8849bc8CF2B920918e23032"),
			arbTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe80772Eaf6e2E18B651F160Bc9158b2A5caFCA65"), 6),
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightArb,
			common.HexToAddress("0xc8261DC93428F0D2dC04D675b7852CdCdC19d4fd"),
			arbTokens["dai"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xeb8E93A0c7504Bffd8A8fFa56CD754c63aAeBFe8"), 18),
		),
	)

	// Native
	// ctx.MustRegisterFactory(native.NewNativeRfqProtocolFactory(
	// 	ctx,
	// 	name.NativeArb,
	// 	common.HexToAddress("0xEAd050515E10fDB3540ccD6f8236C46790508A76"),
	// 	"https://newapi.native.org",
	// 	"589a9336226d9847a2e798314245cb11a030746d",
	// ))

	// Swaap
	ctx.MustRegisterFactory(swaap.NewSwaapRfqProtocolFactory(
		ctx,
		name.SwaapV2Arb,
		common.HexToAddress("0xd315a9C38eC871068FEC378E4Ce78AF528C76293"),
		"https://api.swaap.finance",
		"AIzaSyB5DLDN5jv_3C0eJVMoPonYmYcJNmUWbSc",
	))

	// CamelotV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.CamelotV3Arb,
		common.HexToAddress("0x1a3c9B1d2F0529D97f2afC5136Cc23e58f1FD35B"),
		algebra.Config{
			Variant:             variant.CamelotV3,
			StateMulticall:      common.HexToAddress("0x1dc8146786FE2B9233a5588Bf41c4c143715431B"),
			StateMulticallAbi:   algebra.V19StateMulticallAbi,
			StatePoolNormalizer: algebra.AlgebraV19StatePoolNormalizer,
			FlatTicks:           true,
			FullState:           true,
		},
	))

	// RamsesCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.RamsesCL,
			common.HexToAddress("0xAA2cd7477c451E703f3B9Ba5663334914763edF8"),
			append(uniswap.DefaultV3Fees, 50, 250),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.RamsesV2,
				StateMulticall: common.HexToAddress("0x2C90Bc7fFdC8462Bb169DE43378E7F707Cc5D1f3"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
						return mc.Call("currentFee")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// Synapse
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.SynapseArb,
			common.HexToAddress("0x9695FA23b27022c7DD752B7d64bB5900677ECC21"), // SwapDeployer
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0xa067668661C84476aFcDc6fA5D758C4c01C34352"),
			common.HexToAddress("0xD70A52248e546A3B260849386410C7170c7BD1E9"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3ea9B0ab55F34Fb188824Ee288CeaEfC63cf908e"), 18), // nETH
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
		).Add(
			common.HexToAddress("0x0Db3FE3B770c95A0B99D1Ed6F2627933466c0Dd8"),
			common.HexToAddress("0xADeac0343C2Ac62DFE5A5f51E896AefFF5Ab513E"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2913E812Cf0dcCA30FB28E6Cac3d2DCFF4497688"), 18), // nUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFEa7a6a0B346362BF88A9e4A88416B77a57D6c2A"), 18), // MIM
			arbTokens["usdc.e"], arbTokens["usdt"],
		),
	)

	// ZyberSwap
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.ZyberSwap,
			common.HexToAddress("0xc25E230aFb1B67162350cD405adD199a002c6aBd"), // SwapDeployer
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x969f7699fbb9c79d8b61315630cdeed95977cfb8"),
			common.HexToAddress("0x1A90A043751A364447110FF95CCa05AE752d85BE"),
			arbTokens["usdc.e"], arbTokens["usdt"], arbTokens["dai"],
		),
	)

	// CrowdSwap
	ctx.MustRegisterFactory(uniswap.NewRestrictedUniswapV2LikeProtocolFactory(
		ctx,
		name.CrowdSwapArb,
		common.HexToAddress("0xd61B1c7974DFBC4eD60ea5625f0Ba08E7C80D99a"),
		common.HexToAddress("0xc6CEcB48f22E4E94580c521050635E2A961e431C"),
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
		name.BalancerV2Arb,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("98cQDy6tufTJtshDCuhh9z2kWXsQWBHVh2bqnLHsGAeS"),
		nil,
	))

	// SolidlyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SolidlyV3Arb,
			common.HexToAddress("0x70Fe4a44EA505cFa3A57b95cF2862D4fd5F0f687"),
			[]uint64{1, 10, 50, 100},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.NoVariant,
				StateMulticall: common.HexToAddress("0x2B25DE946dA2F0C07F40bb01003C43f70Fa4E563"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.SolidlyV3PoolAbi)
						return mc.Call("slot0")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.([]any)[2].(*big.Int)
					},
				},
			},
		),
	)

	// MaverickV2
	ctx.MustRegisterFactory(maverick.NewMaverickV2ProtocolFactory(
		ctx,
		name.MaverickV2Arb,
		common.HexToAddress("0x0A7e848Aca42d879EF06507Fca0E7b33A0a63c1e"),
		common.HexToAddress("0x6A9EB38DE5D349Fe751E0aDb4c0D9D391f94cc8D"),
	))

	// GmxV2
	ctx.MustRegisterFactory(gambit.NewGmxV2ProtocolFactory(
		ctx,
		name.GmxV2Arb,
		common.HexToAddress("0x87d66368cD08a7Ca42252f5ab44B2fb6d1Fb8d15"),
		common.HexToAddress("0x65A6CC451BAfF7e7B4FDAb4157763aB4b6b44D0E"),
		common.HexToAddress("0xFD70de6b91282D8017aA4E741e9Ae325CAb992d8"),
		common.HexToAddress("0x31ef83a530fde1b38ee9a18093a333d8bbbc40d5"),
		common.HexToAddress("0x7452c558d45f8afC8c83dAe62C3f8A5BE19c71f6"),
		"https://arbitrum-api.gmxinfra.io/prices",
	))

	// WUSDM
	ctx.MustRegisterFactory(
		staking.NewUsdmWrapperFactory(
			ctx,
			name.WusdmArb,
			token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x59d9356e565ab3a36dd77763fc0d87feaf85508c"), 18), // USDM
			token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x57F5E098CaD7A3D1Eed53991D4d66C45C9AF7812"), 18), // WUSDM
		),
	)

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkArb,
		common.HexToAddress("0xA59B2044EAFD15ee4deF138D410d764c9023E1F0"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// sUSDX
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.UsdxArb,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf3527ef8dE265eAa3716FB312c12847bFBA66Cef"), 18), // USDX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7788A3538C5fc7F9c7C8A74EAC4c898fC8d87d92"), 18), // sUSDX
		),
	)
	// USDX
	ctx.MustRegisterFactory(
		usdx.NewUsdxProtocolFactory(
			ctx,
			name.UsdxArb,
			common.HexToAddress("0xb45c42fbf8af8df5a1fa080a351e9b2f8e0a56d1"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf3527ef8dE265eAa3716FB312c12847bFBA66Cef"), 18), // USDX
		),
	)

	// Spark PSM
	ctx.MustRegisterFactory(psm.NewSparkPsmProtocolFactory(
		ctx,
		name.SparkPSMArb,
		common.HexToAddress("0x2B05F8e1cACC6974fD79A673a341Fe1f58d27266"),
		common.HexToAddress("0xEE2816c1E1eed14d444552654Ed3027abC033A36"),
		[]token.Token{
			arbTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6491c05A82219b8D1479057361ff1654749b876b"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdDb46999F8891663a8F2828d25298f70416d7610"), 18),
		},
	))

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableArb,
		balancer.PoolTypeStable,
		common.HexToAddress("0x44d33798dddCdAbc93Fe6a40C80588033Dc502d3"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableArb,
		common.HexToAddress("0x86e67E115f96DF37239E0479441303De0de7bc2b"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
		common.HexToAddress("0x0Fa0f9990D7969a7aE6f9961d663E4A201Ed6417"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedArb,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0xD961E30156C2E0D0d925A0De45f931CB7815e970"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	))
	// ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
	// 	ctx,
	// 	name.BalancerV3Gyro2Arb,
	// 	balancer.PoolTypeGyro2,
	// 	common.HexToAddress("0x65A22Ec32c37835Ad5E77Eb6f7452Ac59E113a9F"),
	// 	common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
	// 	common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	// ))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroEArb,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0x88ED12A90142fDBFe2a28f7d5b48927254C7e760"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3ReClammArb,
		balancer.PoolTypeReClamm,
		common.HexToAddress("0x355bD33F0033066BB3DE396a6d069be57353AD95"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableArb,
		common.HexToAddress("0x201efd508c8DfE9DE1a13c2452863A78CB2a86Cc"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
		common.HexToAddress("0x7c1b7A97BfAcD39975dE53e989A16c7BC4C78275"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableArb,
		balancer.PoolTypeStable,
		common.HexToAddress("0xEB1eeaBF0126d813589C3D2CfeFFE410D9aE3863"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedArb,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x83bf399FA3DC49Af8fb5c34031a50c7C93F56129"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableArb,
		common.HexToAddress("0x8A8B9f35765899B3a0291700141470D79EA2eA88"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xaD89051bEd8d96f045E8912aE1672c6C0bF8a85E"),
		common.HexToAddress("0x7c1b7A97BfAcD39975dE53e989A16c7BC4C78275"),
	))

	// Aave stata
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataArb,
			common.HexToAddress("0x411D79b8cC43384FDE66CaBf9b6a17180c842511"),
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			1,
		),
	)
	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataV2Arb,
			common.HexToAddress("0xd85922fFF51ba4130cEC7c499db4Ac3Eb9981EaD"),
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			2,
		),
	)

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactory(
		ctx,
		name.UniswapV4Arb,
		common.HexToAddress("0x360E68faCcca8cA495c1B759Fd9EEe466db9FB32"),
		common.HexToAddress("0x76Fd297e2D437cd7f76d50F01AfE6160f86e9990"),
		common.HexToAddress("0xA51afAFe0263b40EdaEf0Df8781eA9aa03E381a3"),
		config.TheGraphUrl("G5TsTKNi8yhPSV7kycaE23oWbqv9zzNqR49FoEQjzq1r"),
		nil,
	))

	// Fluid
	ctx.MustRegisterFactory(fluid.NewFluidDexProtocolFactory(
		ctx,
		name.FluidDexArb,
		common.HexToAddress("0x666A400b8cDA0Dc9b59D61706B0F982dDdAF2d98"),
	))

	// Bebop
	ctx.MustRegisterFactory(bebop.NewBebopRfqProtocolFactory(
		ctx,
		name.BebopArb,
		common.HexToAddress("0xbbbbbBB520d69a9775E85b458C58c648259FAD5F"),
		"https://api.bebop.xyz",
		"wss://api.bebop.xyz",
		config.Global().BebopApiAuth,
		config.Global().BebopWsAuth,
	))

	// Dexalot
	ctx.MustRegisterFactory(
		dexalot.NewDexalotRfqProtocolFactory(
			ctx,
			name.DexalotArb,
			common.HexToAddress("0x000000000000000000000000000000000000dEaD"), // Burn Address
			common.HexToAddress("0x3D3E4F0523500f95039D0Fe600ACf2ADE4b06eB9"),
			"https://api.dexalot.com",
			"c269538f-1451-4e7e-baf6-2c5857063984",
		),
	)

	// Abracadabra MIMSwap
	ctx.MustRegisterFactory(
		dodo.NewAbracadabraMIMProtocolFactory(
			ctx,
			name.MIMSwapArb,
			common.HexToAddress("0x8D0Cd3eEf1794F59F2B3a664Ef07fCAD401FEc73"), // MIM Factory
			common.HexToAddress("0x648360914629694165780F38AE3629b336768155"),
		),
	)

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleArb,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// Omni
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.OmniArb,
		common.HexToAddress("0x7d9D51267f7e9e6b46a48E0A75c0086F46777087"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))
	// OmniV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OmniV3Arb,
			common.HexToAddress("0xd6Ab0566e7E60B67c50AC73ddFf4e3DdcB829EC2"),
			append(uniswap.DefaultV3Fees, 50, 80),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Omni,
				StateMulticall:      common.HexToAddress("0x1911c4fD8CcCc5931ab39E66779EA4B5A851827A"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	//renzo
	ctx.MustRegisterFactory(
		staking.NewrenzoArbProtocolFactory(
			ctx,
			name.RenzoArb,
			token.EtherOnChain(ctx.ChainId()),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x5979D7b546E38E414F7E9822514be443A4800529"), 18), //wsteth
			token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x2416092f143378750bb29b79eD961ab195CcEea5"), 18), //ezeth
			common.HexToAddress("0x4807E102fE87D8D8d16691d38e41e3AeC5cdED62"),                                            //oracleWeth
			common.HexToAddress("0xB1552C5e96B312d0Bf8b554186F846C40614a540"),                                            //oracleWstETH
			common.HexToAddress("0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33"),                                            //proxy
		),
	)

	registerArbGambits(ctx)
	registerArbCurves(ctx)
}

func registerArbGambits(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Arbitrum)

	// Gmx
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.GmxArb,
		common.HexToAddress("0x489ee077994B6658eAfA855C308275EAd8097C4A"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		arbTokens["usdc.e"],
		arbTokens["wbtc"],
		arbTokens["dai"],
		arbTokens["usdt"],
		arbTokens["usdc"],
		arbTokens["frax"],
		arbTokens["link"],
		arbTokens["uni"],
	))

	// Mycelium
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Mycelium,
		common.HexToAddress("0xDfbA8AD57d2c62F61F0a60B2C508bCdeb182f855"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		arbTokens["usdc.e"],
		arbTokens["wbtc"],
		arbTokens["dai"],
		arbTokens["usdt"],
		arbTokens["link"],
	))

	// Mummy
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.MummyArb,
		common.HexToAddress("0x304951d7172bCAdA54ccAC1E4674862b3d5b3d5b"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		arbTokens["usdc.e"],
		arbTokens["wbtc"],
		arbTokens["dai"],
		arbTokens["usdt"],
		arbTokens["link"],
		arbTokens["arb"],
	))
}

func registerArbCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Arbitrum)

	crv2 := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7f90122BF0700F9E7e1F688fe926940E8839F353"), 18)
	pendle := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0c880f6761F1af8d9Aa9C466984b80DAb9a8c9e8"), 18)
	mpendle := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB688BA096b7Bb75d7841e47163Cd12D18B36A5bF"), 18)
	dlp := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x32dF62dc3aEd2cD6224193052Ce665DC18165841"), 18)
	mdlp := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfe14F790DA92971131544d915c4ADa6F1abce3Bd"), 18)
	mbtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2172fAD929E857dDfD7dDC31E24904438434cB0B"), 8)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveArb,
			common.HexToAddress("0xb17b674d9c5cb2e441f8e196a2f048a81355d031"),
		).Add(
			common.HexToAddress("0x7f90122BF0700F9E7e1F688fe926940E8839F353"),
			arbTokens["usdc.e"], arbTokens["usdt"],
		).AddNg(
			common.HexToAddress("0x4bD135524897333bec344e50ddD85126554E58B4"),
			arbTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x59D9356E565Ab3A36dD77763Fc0d87fEaf85508C"), 18),
		).AddNg(
			common.HexToAddress("0x1446999B0b0E4f7aDA6Ee73f2Ae12a2cfdc5D9E7"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe80772Eaf6e2E18B651F160Bc9158b2A5caFCA65"), 6),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb1084db8D3C05CEbd5FA9335dF95EE4b8a0edc30"), 18),
		).Add(
			common.HexToAddress("0xC9B8a3FDECB9D5b218d02555a8Baf332E5B740d5"),
			arbTokens["frax"], arbTokens["usdc.e"],
		).AddNg(
			common.HexToAddress("0x186cF879186986A20aADFb7eAD50e3C20cb26CeC"),
			arbTokens["wbtc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6c84a8f1c29108F47a79964b5Fe888D4f4D0dE40"), 18),
		).AddNg(
			common.HexToAddress("0x096A8865367686290639bc50bF8D85C0110d9Fea"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5d3a1Ff2b6BAb83b63cd9AD0787074081a52ef34"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb2F30A7C980f052f02563fb518dcc39e6bf38175"), 18),
		).AddNg(
			common.HexToAddress("0x52a5B1A832A16C9275571E4bCdBe9B886853a90e"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0A1a1A107E45b7Ced86833863f482BC5f4ed82EF"), 18), // USDai
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaf88d065e77c8cC2239327C5EDb3A432268e5831"), 6),  // USDC
		).AddNg(
			common.HexToAddress("0xa7CF5543a27BaDC3a74d51EA0A02E84799140E4E"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0B2b2B2076d95dda7817e785989fE353fe955ef9"), 18), // sUSDai
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaf88d065e77c8cC2239327C5EDb3A432268e5831"), 6),  // USDC
		).AddMetaWithConfig(
			common.HexToAddress("0x30dF229cefa463e991e29D42DB0bae2e122B2AC7"),
			[]token.Token{arbTokens["mim"], crv2},
			curve.V1Config{Gas: 300_000},
		// ).AddWithPoolToken(
		// 	common.HexToAddress("0x6eB2dc694eB516B16Dc9FBc678C60052BbdD7d80"),
		// 	[]token.Token{token.EtherOnChain(ctx.ChainId()), arbTokens["wsteth"]},
		// 	common.HexToAddress("0xDbcD16e622c95AcB2650b38eC799f76BFC557a0b"),
		),
	)

	// ArbswapStable
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.ArbswapStable,
			common.HexToAddress("0x3a52e9200ed7403d9d21664fdee540c2d02c099d"),
		).AddWithPoolToken(
			common.HexToAddress("0x3c3d5D32c7B0c61Aab03177dA5Cf1360AA43d0Aa"),
			[]token.Token{arbTokens["frax"], arbTokens["usdc"]},
			common.HexToAddress("0xb05CFFF3748B778023BdD83CafC1d66808a909C4"),
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Arb,
			common.HexToAddress("0xbC0797015fcFc47d9C1856639CaE50D0e69FbEE8"),
		).AddWithConfig(
			common.HexToAddress("0x82670f35306253222f8a165869b28c64739ac62e"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x498Bf2B1e120FeD3ad3D42EA2165E9b73f99C1e5"), 18), // crvUSD
				arbTokens["wbtc"],
				token.EtherOnChain(ctx.ChainId()),
			},
			curve.V2Config{Gas: 270_000, PoolToken: common.HexToAddress("0x82670f35306253222f8a165869b28c64739ac62e")},
		).AddWithConfig(
			common.HexToAddress("0x845C8bc94610807fCbaB5dd2bc7aC9DAbaFf3c55"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x498Bf2B1e120FeD3ad3D42EA2165E9b73f99C1e5"), 18), // crvUSD
				arbTokens["arb"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x11cDb42B0EB46D95f990BeDD4695A6e3fA034978"), 18), // CRV
			},
			curve.V2Config{Gas: 270_000, PoolToken: common.HexToAddress("0x845C8bc94610807fCbaB5dd2bc7aC9DAbaFf3c55")},
		).AddWithConfig(
			common.HexToAddress("0x960ea3e3C7FB317332d990873d354E18d7645590"),
			[]token.Token{arbTokens["usdt"], arbTokens["wbtc"], token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 350_000, PoolToken: common.HexToAddress("0x8e0B8c8BB9db49a46697F3a5Bb8A308e744821D2")},
		),
	)

	// PancakeStableSwap
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.PancakeStableSwapArb,
			common.HexToAddress("0xD09971D8ed6C6a5e57581e90d593ee5B94e348D4"),
		).AddWithPoolToken(
			common.HexToAddress("0x73ed25e04Aa673ddf7411441098fC5ae19976CE0"),
			[]token.Token{pendle, mpendle},
			common.HexToAddress("0x1A2329546f11e4fE55b853D98Bba2c4678E3105A"),
		).AddWithPoolToken(
			common.HexToAddress("0xd0f0be815a76eFE677c92b07b39a5e972BAf22bD"),
			[]token.Token{dlp, mdlp},
			common.HexToAddress("0x0db5e247ab73FBaE16d9301f2977f974EC0AA336"),
		).AddWithPoolToken(
			common.HexToAddress("0xE80bD6fE6CB209E5546153AF19F151a3e651FA57"),
			[]token.Token{mbtc, arbTokens["wbtc"]},
			common.HexToAddress("0x893c6d8b83726df868C1426f71c46Ba479ba3cC8"),
		),
	)
}
