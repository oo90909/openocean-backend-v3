package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/ankr"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/elfomo"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/rfq/bebop"
	"backend.v3/protocol/rfq/hashflow"
	"backend.v3/protocol/rfq/native"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/hooks"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/usdx"
	"backend.v3/protocol/venus"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var bscTokens = map[string]token.Token{
	"busd":   token.NewPartialToken(chain.Bsc, common.HexToAddress("0xe9e7cea3dedca5984780bafc599bd69add087d56"), 18),
	"usdt":   token.NewPartialToken(chain.Bsc, common.HexToAddress("0x55d398326f99059fF775485246999027B3197955"), 18),
	"dai":    token.NewPartialToken(chain.Bsc, common.HexToAddress("0x1af3f329e8be154074d8769d1ffa4ee058b1dbc3"), 18),
	"usdc":   token.NewPartialToken(chain.Bsc, common.HexToAddress("0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d"), 18),
	"nusd":   token.NewPartialToken(chain.Bsc, common.HexToAddress("0x23b891e5C62E0955ae2bD185990103928Ab817b3"), 18),
	"btcb":   token.NewPartialToken(chain.Bsc, common.HexToAddress("0x7130d2a12b9bcbfae4f2634d864a1ee1ce3ead9c"), 18),
	"renbtc": token.NewPartialToken(chain.Bsc, common.HexToAddress("0xfce146bf3146100cfe5db4129cf6c82b0ef4ad8c"), 8),
	"pbtc":   token.NewPartialToken(chain.Bsc, common.HexToAddress("0xeD28A457A5A76596ac48d87C0f577020F6Ea1c4C"), 18),
	"ust":    token.NewPartialToken(chain.Bsc, common.HexToAddress("0x23396cF899Ca06c4472205fC903bDB4de249D6fC"), 18),
	"eth":    token.NewPartialToken(chain.Bsc, common.HexToAddress("0x2170ed0880ac9a755fd29b2688956bd959f933f8"), 18),
}

func registerBscFactories(ctx protocol.Context) {
	// WBNB
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wbnb, nil))

	// Pancake
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Pancake,
		common.HexToAddress("0xBCfCcbde45cE874adCB698cC183deBcF17952812"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2,
		common.HexToAddress("0xcA143Ce32Fe78f1f7019d7d551a6402fC5350c73"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Bakery
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Bakery,
		common.HexToAddress("0x01bF7C66c6BD861915CdaaE475042d3c4BaE16A7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// HyperJump
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.HyperJump,
		common.HexToAddress("0xaC653cE27E04C6ac565FD87F18128aD33ca03Ba2"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Impossible
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Impossible,
		common.HexToAddress("0x918d7e714243F7d9d463C37e106235dCde294ffC"),
		&uniswap.Fee{Numerator: 6, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Julswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Julswap,
		common.HexToAddress("0x553990F2CBA90272390f62C5BDb1681fFc899675"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Apeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Apeswap,
		common.HexToAddress("0x0841BD0B734E4F5853f0dD8d7Ea041c241fb0Da6"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// MDex
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MDexBsc,
		common.HexToAddress("0x3CD1C46068dAEa5Ebb0d3f55F6915B10648062B8"),
		&uniswap.Fee{Numerator: 30, Denominator: 10000, NumeratorCall: func(pool common.Address) *multicall.ContractCall {
			c := multicall.NewContract(common.HexToAddress("0x3CD1C46068dAEa5Ebb0d3f55F6915B10648062B8"), uniswap.FeeFactoryAbi)
			return c.Call("getPairFees", pool)
		}},
		uniswap.UniswapV2FactoryAbi,
	))

	// Cafeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Cafeswap,
		common.HexToAddress("0x3e708FdbE3ADA63fc94F8F61811196f1302137AD"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PantherSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PantherSwap,
		common.HexToAddress("0x670f55c6284c629c23baE99F585e3f17E8b9FC31"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Waultswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Waultswap,
		common.HexToAddress("0xB42E3FE71b7E0673335b3331B3e1053BD9822570"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Babyswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Babyswap,
		common.HexToAddress("0x86407bEa2078ea5f5EB5A52B2caA963bC1F889Da"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Biswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Biswap,
		common.HexToAddress("0x858E3312ed3A876947EA49d572A7C42DE08af7EE"),
		&uniswap.Fee{
			Numerator:   1,
			Denominator: 1000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// OpenOcean
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Innoswap,
		common.HexToAddress("0xd76d8C2A7CA0a1609Aea0b9b5017B3F7782891bf"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// JetSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.JetSwap,
		common.HexToAddress("0x0eb58E5c8aA63314ff5547289185cC4583DfCBD5"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// KnightSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.KnightSwap,
		common.HexToAddress("0xf0bc2E21a76513aa7CC2730C7A1D6deE0790751f"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	//.AutoShark
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.AutoShark,
		common.HexToAddress("0xe759Dd4B9f99392Be64f1050a6A8018f73B53a13"),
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

	// Thena
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Thena,
			common.HexToAddress("0xafd89d21bdb66d00817d4153e055830b1c2b3970"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xafd89d21bdb66d00817d4153e055830b1c2b3970"), solidly.FeeFactoryAbi)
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

	// Usdfi
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Usdfi,
			common.HexToAddress("0xB3863573d9f25e6a84895d4685a408db7a488416"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, solidly.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("fee")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{solidly.DefaultFeeNumerator}, result[0].(*big.Int)
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Bsc,
			common.HexToAddress("0xdB1d10011AD0Ff90774D0C6Bb92e5C5c8b4461F7"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0xa8F8296f4053fd65e89b245d6c7F983a70234C8b"),
			},
		),
	)

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x817B08b9a8b091088ccDf286117Bf23084207D73"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// ApeswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ApeswapV3,
			common.HexToAddress("0x7Bc382DdC5928964D7af60e7e2f6299A1eA6F48d"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.ApeswapV3,
				StateMulticall: common.HexToAddress("0xa8F8296f4053fd65e89b245d6c7F983a70234C8b"),
			},
		),
	)

	// Lif3V2
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV2LikeProtocolFactory(
			ctx,
			name.Lif3V2Bsc,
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

	// TraderJoe
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.TraderJoeV21Bsc,
		common.HexToAddress("0x8e42f2F4101563bF679975178e880FD87d3eFd4e"),
		common.HexToAddress("0xE506D93B4f37d6b6efCe050bc610b116693DeE6d"),
		traderjoe.DefaultBinSteps,
	))

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Bsc,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0xAA9c15cd603428cA8ddD45e933F8EfE3Afbcc173"),
	))

	// Nomiswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Nomiswap,
		common.HexToAddress("0xd6715a8be3944ec72738f0bfdc739d48c3c29349"),
		&uniswap.Fee{
			Numerator:   1,
			Denominator: 1000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBsc,
			common.HexToAddress("0x5A8EEe279096052588DfCc4e8b466180490DB821"),
			bscTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe80772Eaf6e2E18B651F160Bc9158b2A5caFCA65"), 6),
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBsc,
			common.HexToAddress("0xd3F827C0b1D224aeBCD69c449602bBCb427Cb708"),
			bscTokens["usdt"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5335E87930b410b8C5BB4D43c3360ACa15ec0C8C"), 18),
		),
	)

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiBsc,
		common.HexToAddress("0xd7de110Bd452AAB96608ac3750c3730A17993DE0"),
		common.HexToAddress("0x71C2BD5163A377Ef12E1E1Cfc8f31FB859d6E1D2"),
		izumi.DefaultFees,
	))
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiNewBsc,
		common.HexToAddress("0x93BB94a0d5269cb437A1F71FF3a77AB753844422"),
		common.HexToAddress("0x71C2BD5163A377Ef12E1E1Cfc8f31FB859d6E1D2"),
		izumi.DefaultFees,
	))

	// DodoV1
	ctx.MustRegisterFactory(
		dodo.NewDodoV1ProtocolFactory(
			ctx,
			name.DodoV1Bsc,
			common.HexToAddress("0xCA459456a45e300AA7EF447DBB60F87CCcb42828"),
		),
	)

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Bsc,
			common.HexToAddress("0x0fb9815938Ad069Bf90E14FE6C596c514BEDe767"), // DSP factory
			common.HexToAddress("0xe5e9b0Cab984b58b7e7AE17707d633295d5a4C4d"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Bsc,
			common.HexToAddress("0x790B4A80Fb1094589A3c0eFC8740aA9b0C1733fB"), // DVM factory
			common.HexToAddress("0xe5e9b0Cab984b58b7e7AE17707d633295d5a4C4d"),
		).Exclude(
			common.HexToAddress("0x0aB58740A864d4ffFdefFa39C24Bf2845CdE9a09"),
		),
	)
	// ctx.MustRegisterFactory(
	// 	dodo.NewDodoV2ProtocolFactory(
	// 		ctx,
	// 		name.DodoV2Bsc,
	// 		common.HexToAddress("0xd9CAc3D964327e47399aebd8e1e6dCC4c251DaAE"), // DPP factory
	// 		common.HexToAddress("0xe5e9b0Cab984b58b7e7AE17707d633295d5a4C4d"),
	// 	),
	// )

	// ThenaFusion
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.ThenaFusion,
		common.HexToAddress("0x306F06C147f064A010530292A1EB6737c3e378e4"),
		algebra.Config{
			Variant:        variant.ThenaFusion,
			StateMulticall: common.HexToAddress("0xE90c17b18e31b71D0c56807BDd7638F2700F500b"),
		},
	))

	// Maverick
	ctx.MustRegisterFactory(
		maverick.NewMaverickV1ProtocolFactory(
			ctx,
			name.MaverickV1Bsc,
			common.HexToAddress("0x76311728FF86054Ad4Ac52D2E9Ca005BC702f589"),
			common.HexToAddress("0x9e10c5Ab6DCcD5F709D223EE60Ca912c2C2dbC56"),
			config.TheGraphUrl("7VEqwcqpDbjGtJ3Ej2KEbrrGJVoRihY4pjiTtkAcH3uz"),
		),
	)

	// SmarDex
	ctx.MustRegisterFactory(uniswap.NewSmarProtocolFactory(
		ctx,
		name.SmarDexBsc,
		common.HexToAddress("0xA8EF6FEa013034E62E2C4A9Ec1CDb059fE23Af33"),
		common.HexToAddress("0x391BeCc8DAaf32b9ba8e602e9527Bf9DA04C8deb"),
	))

	// HashflowV3
	ctx.MustRegisterFactory(hashflow.NewHashflowV3ProtocolFactory(
		ctx,
		name.HashflowV3Bsc,
		common.HexToAddress("0x55084eE0fEf03f14a305cd24286359A35D735151"),
		"https://api.hashflow.com",
		"f1c17c5d-5b40-412d-9b08-1091df8658fe",
	))

	// Native
	// ctx.MustRegisterFactory(native.NewNativeRfqProtocolFactory(
	// 	ctx,
	// 	name.NativeBsc,
	// 	common.HexToAddress("0xEAd050515E10fDB3540ccD6f8236C46790508A76"),
	// 	"https://newapi.native.org",
	// 	"589a9336226d9847a2e798314245cb11a030746d",
	// ))

	// NativeV2
	ctx.MustRegisterFactory(native.NewNativeV2RfqProtocolFactory(
		ctx,
		name.NativeV2Bsc,
		common.HexToAddress("0x0f9f2366C6157F2aCD3C2bFA45Cd9031c152D2Cf"),
		"https://v2.api.native.org/swap-api-v2",
		"81e543a6372bd31f1d26f2babe19ca34f3f5b77f",
	))

	// Lif3
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Lif3Bsc,
		common.HexToAddress("0x089Bd994241db63a5dc5C256481d1722B23EF8d0"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		bscTokens["busd"],
		bscTokens["eth"],
		bscTokens["usdt"],
		bscTokens["btcb"],
	))

	// KyberSwap
	ctx.MustRegisterFactory(
		kyber.NewKyberSwapProtocolFactory(
			ctx,
			name.KyberSwapBsc,
			common.HexToAddress("0x878dFE971d44e9122048308301F540910Bbd934c"),
		),
	)

	// BabyDoge
	ctx.MustRegisterFactory(uniswap.NewRestrictedUniswapV2LikeProtocolFactory(
		ctx,
		name.BabyDoge,
		common.HexToAddress("0x4693B62E5fc9c0a45F89D62e6300a03C85f43137"),
		common.HexToAddress("0xC9a0F685F39d05D835c369036251ee3aEaaF3c47"),
		&uniswap.Fee{
			Numerator:   3000,
			Denominator: 1000000,
			NumeratorCallTokens: func(token0, token1 token.Token) *multicall.ContractCall {
				mc := multicall.NewContract(common.HexToAddress("0xC9a0F685F39d05D835c369036251ee3aEaaF3c47"), uniswap.FeeFactoryAbi)
				return mc.Call("transactionFee", token0.Address(), token1.Address(), common.HexToAddress("0x6352a56caadC4F1E25CD6c75970Fa768A3304e64"))
			},
			Normalizer: func(fee any) *big.Int {
				return new(big.Int).Sub(big.NewInt(1000000), fee.(*big.Int))
			},
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Ankr
	ctx.MustRegisterFactory(ankr.NewAnkrStakingProtocolFactory(
		ctx,
		name.AnkrBsc,
		common.HexToAddress("0x9e347Af362059bf2E55839002c699F7A5BaFE86E"),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x52F24a5e03aee338Da5fd9Df68D2b6FAe1178827"), 18),
	))

	// Acsi
	// ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
	// 	ctx,
	// 	name.Acsi,
	// 	common.HexToAddress("0xa82f327BBbF0667356D2935C6532d164b06cEced"),
	// 	"https://api.thegraph.com/subgraphs/name/acryptosx/balancer-v2",
	// 	nil,
	// ))

	// Fraxswap
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV2LikeProtocolFactory(
			ctx,
			name.Fraxswap,
			common.HexToAddress("0xf89e6CA06121B6d4370f4B196Ae458e8b969A011"),
			&uniswap.Fee{
				Numerator:   30,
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
		),
	)

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkBsc,
		common.HexToAddress("0x31aFfd875e9f68cd6Cd12Cee8943566c9A4bBA13"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// sUSDX
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.UsdxBsc,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf3527ef8dE265eAa3716FB312c12847bFBA66Cef"), 18), // USDX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7788A3538C5fc7F9c7C8A74EAC4c898fC8d87d92"), 18), // sUSDX
		),
	)
	// USDX
	ctx.MustRegisterFactory(
		usdx.NewUsdxProtocolFactory(
			ctx,
			name.UsdxBsc,
			common.HexToAddress("0xb45c42fbf8af8df5a1fa080a351e9b2f8e0a56d1"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf3527ef8dE265eAa3716FB312c12847bFBA66Cef"), 18), // USDX
		),
	)

	// PancakeV4
	ctx.MustRegisterFactory(uniswap.NewPancakeV4CLProtocolFactoryWithQuery(
		ctx,
		name.PancakeV4CL,
		common.HexToAddress("0xa0FfB9c1CE1Fe56963B0321B32E7A0302114058b"),
		common.HexToAddress("0xd9c500dff816a1da21a48a732d3498bf09dc9aeb"),
		common.HexToAddress("0x437F64649600E302f4335BE1130F665394015437"),
		config.TheGraphUrl("8jFYxwKP8tNGSDisucpHRK1ojUchZd7ELd8zh2ugHGDN"),
		nil,
	))
	ctx.MustRegisterFactory(uniswap.NewPancakeV4CLProtocolFactoryWithHooksBuilder(
		ctx,
		name.PancakeV4CL,
		common.HexToAddress("0xa0FfB9c1CE1Fe56963B0321B32E7A0302114058b"),
		common.HexToAddress("0xd9c500dff816a1da21a48a732d3498bf09dc9aeb"),
		common.HexToAddress("0x437F64649600E302f4335BE1130F665394015437"),
		hooks.NewAlphaBuilder(ctx, common.HexToAddress("0x72e09eBd9b24F47730b651889a4eD984CBa53d90")),
	))
	ctx.MustRegisterFactory(traderjoe.NewPancakeV4BinProtocolFactoryWithQuery(
		ctx,
		name.PancakeV4Bin,
		common.HexToAddress("0xC697d2898e0D09264376196696c51D7aBbbAA4a9"),
		common.HexToAddress("0xd9c500dff816a1da21a48a732d3498bf09dc9aeb"),
		common.HexToAddress("0x7461Bd2FA6BaAb2E5d87cf9e8DEdcc9ceF0971d4"),
		config.TheGraphUrl("DWQjGnKp3fp7iktHFCYmcepwt7Uv7ZEYgbg714QFS8hY"),
		nil,
	))

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithLens(
		ctx,
		name.UniswapV4Bsc,
		common.HexToAddress("0x28e2Ea090877bF75740558f6BFB36A5ffeE9e9dF"),
		common.HexToAddress("0xd13Dd3D6E93f276FAfc9Db9E6BB47C1180aeE0c4"),
		common.HexToAddress("0x1906c1d672b88cD1B9aC7593301cA990F94Eae07"),
		config.TheGraphUrl("2qQpC8inZPZL4tYfRQPFGZhsE8mYzE67n5z3Yf5uuKMu"),
		nil,
		common.HexToAddress("0x2e39aF5D3FFc2Da5A833749E0dA44450aFB72357"),
	))

	// Bebop
	ctx.MustRegisterFactory(bebop.NewBebopRfqProtocolFactory(
		ctx,
		name.BebopBsc,
		common.HexToAddress("0xbbbbbBB520d69a9775E85b458C58c648259FAD5F"),
		"https://api.bebop.xyz",
		"wss://api.bebop.xyz",
		config.Global().BebopApiAuth,
		config.Global().BebopWsAuth,
	))

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleBsc,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// Ring Exchange
	ctx.MustRegisterFactory(
		uniswap.NewRingV2ProtocolFactory(
			ctx,
			name.RingExchangeBsc,
			common.HexToAddress("0x4De602A30Ad7fEf8223dcf67A9fB704324C4dd9B"),
			common.HexToAddress("0x20504f37A95eF80e3FC7476c4801fb39AaE6bAd0"),
			common.HexToAddress("0xEeE400Eabfba8F60f4e6B351D8577394BeB972CD"),
			&uniswap.Fee{Numerator: 3, Denominator: 1000},
		),
	)

	// TheNa
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.ThenaV3,
		common.HexToAddress("0x30055F87716d3DFD0E5198C27024481099fB4A98"),
		algebra.Config{
			Variant:        variant.ThenaV3,
			StateMulticall: common.HexToAddress("0x319bb0dF80Fe19405AC78BF591Ef1e4F17a2F8AE"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	// Omni
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Omni,
		common.HexToAddress("0x7d9D51267f7e9e6b46a48E0A75c0086F46777087"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))
	// OmniV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OmniV3,
			common.HexToAddress("0xd6Ab0566e7E60B67c50AC73ddFf4e3DdcB829EC2"),
			append(uniswap.DefaultV3Fees, 50, 80),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Omni,
				StateMulticall:      common.HexToAddress("0x817B08b9a8b091088ccDf286117Bf23084207D73"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// SquadSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SquadSwapV2,
		common.HexToAddress("0x918Adf1f2C03b244823Cd712E010B6e3CD653DbA"),
		&uniswap.Fee{
			Numerator:   2000,
			Denominator: 1000000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("getFee")
			},
			Normalizer: func(fee any) *big.Int { return fee.(*big.Int) },
		},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SquadSwapV3,
			common.HexToAddress("0x10d8612D9D8269e322AB551C18a307cB4D6BC07B"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.SquadSwap,
				StateMulticall:      common.HexToAddress("0x817B08b9a8b091088ccDf286117Bf23084207D73"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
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

	// UnchainX
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UnchainX,
			common.HexToAddress("0x82fA7b2Ce2A76C7888A9D3B0a81E0b2ecfd8d40c"),
			append(uniswap.DefaultV3Fees, 2500, 5000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UnchainX,
				StateMulticall: common.HexToAddress("0xa8F8296f4053fd65e89b245d6c7F983a70234C8b"),
			},
		),
	)

	// CoinHain
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.CoinHain,
		common.HexToAddress("0xdA3F3BF29d8e43E88cb60ED549C24E44EFDb9b40"),
		common.HexToAddress("0xb61cb1E8EF4BB1b74bB858B8B60d82d79488F13D"),
		common.HexToAddress("0xBdf45255f34B9DD3d2F9aDacc7AeB482059f1C54"),
		common.HexToAddress("0xbb1e149Cb91867303d6224B4e735415c115D1fe2"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.CoinHain,
		balancer.PoolTypeReClamm,
		common.HexToAddress("0x4AB15e142D80D9D61736CaD67D2cf82b2583AA7d"),
		common.HexToAddress("0xb61cb1E8EF4BB1b74bB858B8B60d82d79488F13D"),
		common.HexToAddress("0xBdf45255f34B9DD3d2F9aDacc7AeB482059f1C54"),
	))

	// DNA
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.DNA,
			common.HexToAddress("0xafc43faE32302D725fC4d448525c44c522a9a1B9"),
		),
	)

	// ElfomoFi
	ctx.MustRegisterFactory(
		elfomo.NewElfomoProtocolFactory(
			ctx,
			name.ElfomoBsc,
			common.HexToAddress("0xf0f0F0F0FB0d738452EfD03A28e8be14C76d5f73"),
		),
	)

	registerBscVenus(ctx)
	registerBscNerves(ctx)
	registerBscCurves(ctx)
}

func registerBscVenus(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Bsc)

	// Venus
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.VenusBsc,
		token.NewCachedToken(ctx.ChainId(), common.HexToAddress("0xcF6BB5389c92Bdda8a3747Ddb454cB7a64626C63"), 18, "XVS", "Venus"),
		common.HexToAddress("0xd5b9AE835F4C59272032B3B954417179573331E0"),
		common.HexToAddress("0x6592b5DE802159F3E74B2486b091D11a8256ab8A"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.VenusBsc,
		bscTokens["usdt"],
		common.HexToAddress("0xD9f101AA67F3D72662609a2703387242452078C3"),
		common.HexToAddress("0x6592b5DE802159F3E74B2486b091D11a8256ab8A"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.VenusBsc,
		bscTokens["usdc"],
		common.HexToAddress("0xa758c9C215B6c4198F0a0e3FA46395Fa15Db691b"),
		common.HexToAddress("0x6592b5DE802159F3E74B2486b091D11a8256ab8A"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.VenusBsc,
		bscTokens["eth"],
		common.HexToAddress("0xca430B8A97Ea918fF634162acb0b731445B8195E"),
		common.HexToAddress("0x6592b5DE802159F3E74B2486b091D11a8256ab8A"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.VenusBsc,
		bscTokens["btcb"],
		common.HexToAddress("0xE8CeAa79f082768f99266dFd208d665d2Dd18f53"),
		common.HexToAddress("0x6592b5DE802159F3E74B2486b091D11a8256ab8A"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.VenusBsc,
		bscTokens["usdt"],
		common.HexToAddress("0xA5622D276CcbB8d9BBE3D1ffd1BB11a0032E53F0"),
		common.HexToAddress("0x6592b5DE802159F3E74B2486b091D11a8256ab8A"),
	))
}

func registerBscNerves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Bsc)

	// Nerve
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.Nerve,
			common.HexToAddress("0xD94Ac9fB78dD9B3FEB0eC39F38d86D2Ee5BA6B06"), // Nerve pool owner
			nerve.NerveAbi,
		).Add(
			common.HexToAddress("0x1B3771a66ee31180906972580adE9b81AFc5fCDc"),
			common.HexToAddress("0xf2511b5E4FB0e5E2d123004b672BA14850478C14"),
			bscTokens["busd"], bscTokens["usdt"], bscTokens["usdc"],
		),
	)

	// Synapse
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.Synapse,
			common.HexToAddress("0x37f9aE2e0Ea6742b9CAD5AbCfB6bBC3475b3862B"), // SwapDeployer
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x28ec0B36F0819ecB5005cAB836F4ED5a2eCa4D13"),
			common.HexToAddress("0xa4b7Bc06EC817785170C2DbC1dD3ff86CDcdcc4C"),
			bscTokens["nusd"], bscTokens["busd"], bscTokens["usdc"], bscTokens["usdt"],
		).Add(
			common.HexToAddress("0x938aFAFB36E8B1AB3347427eb44537f543475cF9"),
			common.HexToAddress("0xF0b8B631145d393a767b4387d08Aa09969b2dFed"),
			bscTokens["busd"], bscTokens["usdc"], bscTokens["usdt"],
		),
	)
}

func registerBscCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Bsc)

	lisUsd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0782b6d8c4551B9760e74c0545a9bCD90bdc41E5"), 18)
	bnbx := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1bdd3Cf7F79cfB8EdbB955f20ad99211551BA275"), 18)
	usdf := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5A110fC00474038f6c02E89C707D638602EA44B5"), 18)
	asusdf := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x917AF46B3C3c6e1Bb7286B9F59637Fb7C65851Fb"), 18)
	cake := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0E09FaBB73Bd3Ade0a17ECC321fD13a19e81cE82"), 18)
	ascake := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9817F4c9f968a553fF6caEf1a2ef6cF1386F16F7"), 18)
	mcake := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x581FA684D0Ec11ccb46B1d92F1F24C8A3F95C0CA"), 18)
	sdcake := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6a1c1447F97B27dA23dC52802F5f1435b5aC821A"), 18)
	cusdc0 := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x64748ea3E31d0B7916F0fF91b017B9f404DED8eF"), 18)
	mpendle := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0465aad9da170798433F4aB7fa7Ec8b9b9bf0Bb1"), 18)
	pendle := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb3Ed0A426155B79B898849803E3B36552f7ED507"), 18)
	mdlp := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x11727E5b7Fa33FF4D380F3E7E877F19876c25b97"), 18)
	dlp := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x346575fC7f07E6994D76199E41D13dC1575322E1"), 18)
	usd1 := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8d0D000Ee44948FC98c9B98A4FA4921476f08B0d"), 18)
	mwbeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7dC91cBD6CB5A3E6A95EED713Aa6bF1d987146c8"), 18)
	wbeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xa2E3356610840701BDf5611a53974510Ae27E2e1"), 18)
	usdx := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf3527ef8dE265eAa3716FB312c12847bFBA66Cef"), 18)
	unibtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6B2a01A5f79dEb4c2f3c0eDa7b01DF456FbD726a"), 8)
	// Acryptos
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.Acryptos,
			common.HexToAddress("0xB9a81e121d8C9D619682bB9dDB6823439178F2f8"),
		).AddWithPoolToken(
			common.HexToAddress("0xb3F0C9ea1F05e312093Fdb031E789A756659B0AC"),
			[]token.Token{bscTokens["busd"], bscTokens["usdt"], bscTokens["dai"], bscTokens["usdc"]},
			common.HexToAddress("0x83D69Ef5c9837E21E2389D47d791714F5771F29b"),
		).AddWithPoolToken(
			common.HexToAddress("0xbE7CAa236544d1B9A0E7F91e94B9f5Bfd3B5ca81"),
			[]token.Token{bscTokens["btcb"], bscTokens["renbtc"], bscTokens["pbtc"]},
			common.HexToAddress("0x2d00C55b93a03830D19eb97A5e48F77aCaac2D63"),
		).AddMetaWithConfig(
			common.HexToAddress("0x99c92765EfC472a9709Ced86310D64C4573c4b77"),
			[]token.Token{
				bscTokens["ust"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x83D69Ef5c9837E21E2389D47d791714F5771F29b"), 18),
			},
			curve.V1Config{CacheVirtualPrice: true, LegacyMetaPool: true},
		),
	)

	// Ellipsis
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.Ellipsis,
			common.HexToAddress("0xABc00210a691cE0F3D7D0602d7d84aEa4D91cdfd"),
		).AddWithPoolToken(
			common.HexToAddress("0x160CAed03795365F3A589f10C379FfA7d75d4E76"),
			[]token.Token{bscTokens["busd"], bscTokens["usdc"], bscTokens["usdt"]},
			common.HexToAddress("0xaF4dE8E872131AE328Ce21D909C74705d3Aaf452"),
		).AddMetaWithConfig(
			common.HexToAddress("0x5A7d2F9595eA00938F3B5BA1f97a85274f20b96c"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1dDcaa4Ed761428ae348BEfC6718BCb12e63bFaa"), 6), // deUSDC
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaF4dE8E872131AE328Ce21D909C74705d3Aaf452"), 18),
			},
			curve.V1Config{Gas: 220_000},
		).AddWithPoolToken(
			common.HexToAddress("0x2477fB288c5b4118315714ad3c7Fd7CC69b00bf9"),
			[]token.Token{bscTokens["btcb"], bscTokens["renbtc"]},
			common.HexToAddress("0x2a435Ecb3fcC0E316492Dc1cdd62d0F189be5640"),
		).AddWithPoolToken(
			common.HexToAddress("0xB82849C0Bc8bE685eFACB882183b3688E69524eF"),
			[]token.Token{lisUsd, bscTokens["busd"]},
			common.HexToAddress("0x305A3c22170065003a9BC9ea17fF95999102E785"),
		),
	)

	// Annex
	// ctx.MustRegisterFactory(
	// 	curve.NewStaticCurveV1ProtocolFactory(
	// 		ctx,
	// 		name.AnnexBsc,
	// 		common.HexToAddress("0x50086caf6a8b4aEF941D6512aD0d2a25c48469A9"),
	// 	).AddWithPoolToken(
	// 		common.HexToAddress("0x860822cac26fb7e74e2cfad2642bc8a14d512270"),
	// 		[]token.Token{
	// 			bscTokens["usdc"], bscTokens["usdt"], bscTokens["busd"], token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x14016E85a25aeb13065688cAFB43044C2ef86784"), 18), bscTokens["dai"],
	// 		},
	// 		common.HexToAddress("0x9Eb4B992486cBfe84C90f17323E6BA73cbd42B59"),
	// 	),
	// )

	// PancakeStableSwap
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.PancakeStableSwap,
			common.HexToAddress("0x36bBb126e75351C0DfB651e39b38fe0BC436FFD2"),
		).AddWithPoolToken(
			common.HexToAddress("0x3EFebC418efB585248A0D2140cfb87aFcc2C63DD"),
			[]token.Token{bscTokens["usdt"], bscTokens["usdc"]},
			common.HexToAddress("0xee1bcc9F1692E81A281b3a302a4b67890BA4be76"),
		).AddWithPoolToken(
			common.HexToAddress("0xc2F5B9a3d9138ab2B74d581fC11346219eBf43Fe"),
			[]token.Token{bscTokens["usdc"], bscTokens["busd"]},
			common.HexToAddress("0x1A77C359D0019cD8F4d36b7CDf5a88043D801072"),
		).AddWithPoolToken(
			common.HexToAddress("0x169F653A54ACD441aB34B73dA9946e2C451787EF"),
			[]token.Token{bscTokens["usdt"], bscTokens["busd"]},
			common.HexToAddress("0x36842F8fb99D55477C0Da638aF5ceb6bBf86aA98"),
		).AddWithPoolToken(
			common.HexToAddress("0x49079D07ef47449aF808A4f36c2a8dEC975594eC"),
			[]token.Token{lisUsd, bscTokens["busd"]},
			common.HexToAddress("0xB6040A9F294477dDAdf5543a24E5463B8F2423Ae"),
		).AddWithPoolToken(
			common.HexToAddress("0x6D8fba276ec6F1EDa2344DA48565AdbCA7e4FFa5"),
			[]token.Token{token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4268B8F0B87b6Eae5d897996E6b845ddbD99Adf3"), 6), bscTokens["usdt"]},
			common.HexToAddress("0x1c7e5a3A72b6D94DE5Ec20812E3e68713978a584"),
		).AddWithPoolToken(
			common.HexToAddress("0x0b03e3d6Ec0c5e5bBf993dED8D947C6fb6eEc18D"),
			[]token.Token{
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xc2E9d07F66A89c44062459A47a0D2Dc038E4fb16"), 18), // stkBNB
			},
			common.HexToAddress("0x9976f5c8BEfDee650226d5571d5F5551e8722b75"),
		).AddWithPoolToken(
			common.HexToAddress("0x9c138bE1D76ee4C5162E0fe9D4eEA5542a23D1bD"),
			[]token.Token{bnbx, token.EtherOnChain(ctx.ChainId()).Wrapped()},
			common.HexToAddress("0x92357Ab9003CA881E08e32CDAE59B10B3161b05C"),
		).AddWithPoolToken(
			common.HexToAddress("0xb1Da7D2C257c5700612BdE35C8d7187dc80d79f1"),
			[]token.Token{lisUsd, bscTokens["usdt"]},
			common.HexToAddress("0xB2Aa63f363196caba3154D4187949283F085a488"),
		).AddWithPoolToken(
			common.HexToAddress("0x85259443fad3dc9EcfaFE62f043A020992f0E4FC"),
			[]token.Token{bscTokens["usdt"], asusdf},
			common.HexToAddress("0x632B5F306b842Fb93cf38f8636251E6E6219D80b"),
		).AddWithPoolToken(
			common.HexToAddress("0x176f274335c8B5fD5Ec5e8274d0cf36b08E44A57"),
			[]token.Token{bscTokens["usdt"], usdf},
			common.HexToAddress("0x841A2AEBeA57a2E7dd0B9C9909492B9AddeC7672"),
		).AddWithPoolToken(
			common.HexToAddress("0xd791Be03A4E0E4B9be62adAc8a5Cd4aE2813A2d6"),
			[]token.Token{usdf, asusdf},
			common.HexToAddress("0x1e3b0F2c5C6749c32626d94c8157fFD8A9130D70"),
		).AddWithPoolToken(
			common.HexToAddress("0xb337e78c4ac4F811A0E47f61f4aBA58dA8e51103"),
			[]token.Token{cake, ascake},
			common.HexToAddress("0x4981C35CF9eA9C578E79b0586E7e92A5aea0Aa8F"),
		).AddWithPoolToken(
			common.HexToAddress("0xc54d35a8Cfd9f6dAe50945Df27A91C9911A03ab1"),
			[]token.Token{cake, mcake},
			common.HexToAddress("0xb9dC6396AcFFD24E0f69Dfd3231fDaeB31514D02"),
		).AddWithPoolToken(
			common.HexToAddress("0xb8204D31379A9B317CD61C833406C972F58ecCbC"),
			[]token.Token{cake, sdcake},
			common.HexToAddress("0xB1D54d76E2cB9425Ec9c018538cc531440b55dbB"),
		).AddWithPoolToken(
			common.HexToAddress("0x54d5935cD89EA8dF2022bbf2FE2f398490b47f67"),
			[]token.Token{cusdc0, bscTokens["usdc"]},
			common.HexToAddress("0x890f6d9CEf28c5464908233676e0eb78d2d7dd92"),
		).AddWithPoolToken(
			common.HexToAddress("0x4D7b3f461519BaC5436e50B9b9b9A9dc061De6a4"),
			[]token.Token{bscTokens["usdt"], cusdc0},
			common.HexToAddress("0xB3cebCf70b1Da6E013977187E7Aecf52Bf0d6309"),
		).AddWithPoolToken(
			common.HexToAddress("0xD8CB82059da7215b1a9604E845d49D3e78d0f95A"),
			[]token.Token{mpendle, pendle},
			common.HexToAddress("0x183F325b33d190597D80d1B46D865d0250fD9BF2"),
		).AddWithPoolToken(
			common.HexToAddress("0x25d0eD3b1cE5aF0F3Ac7da4b39B46FC409bF67e2"),
			[]token.Token{mdlp, dlp},
			common.HexToAddress("0xA2915ae3bc8C6C03f59496B6Dd26aa6a4335b788"),
		).AddWithPoolToken(
			common.HexToAddress("0x7c762fa6393df0a43730f004c868b93af696ae1e"),
			[]token.Token{bscTokens["usdt"], usd1},
			common.HexToAddress("0xC89153D1363480413a3553352F688e8960558636"),
		).AddWithPoolToken(
			common.HexToAddress("0x7a47b084fA37b88d4DdA182F8BA4449963dD34bC"),
			[]token.Token{bscTokens["usdc"], usd1},
			common.HexToAddress("0xdFcd42C2ADa1e4305469A5b17577b7b433CBd929"),
		).AddWithPoolToken(
			common.HexToAddress("0xfF5Ce4846A3708EA9befa6c3Ab145e63f65DC045"),
			[]token.Token{mwbeth, wbeth},
			common.HexToAddress("0x4cBEa76B4A1c42C356B4c52B0314A98313fFE9df"),
		).AddWithPoolToken(
			common.HexToAddress("0xe1CF7B307D1136E12Dc5C21aa790648E3b512F56"),
			[]token.Token{bscTokens["usdt"], usdx},
			common.HexToAddress("0xB98b1b4E41AaaDDb90e903eb3b1BcbbE6645d0AE"),
		).AddWithPoolToken(
			common.HexToAddress("0xd68BaF485e4635ec6B9821036cAD05Cb53140160"),
			[]token.Token{unibtc, bscTokens["btcb"]},
			common.HexToAddress("0x36D99f82fbF7cf07377F041F69B5F4C5f9c2F5d5"),
		),
	)

	// EllipsisV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.EllipsisV2,
			common.HexToAddress("0x41871A4c63d8Fae4855848cd1790ed237454A5C4"),
		).AddWithConfig(
			common.HexToAddress("0xFD4afeAc39DA03a05f61844095A75c4fB7D766DA"),
			[]token.Token{bnbx, token.EtherOnChain(ctx.ChainId())},
			curve.V2Config{Gas: 200_000},
		).AddWithConfig(
			common.HexToAddress("0x440bA409d402e25b95aC852E386445aF12E802a0"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x52F24a5e03aee338Da5fd9Df68D2b6FAe1178827"), 18), // ankrBNB
				token.EtherOnChain(ctx.ChainId()),
			},
			curve.V2Config{Gas: 200_000},
		).Add(
			common.HexToAddress("0xE53A43eCFC7Eb56C021ECebDEE482BDB303A93e9"),
			[]token.Token{bscTokens["busd"], token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x772F317ec695ce20290b56466b3f48501ba81352"), 18)},
		).AddWithConfig(
			common.HexToAddress("0x9f494C121A932F9Ed575c6c96F885E51Ec6B367b"),
			[]token.Token{bscTokens["busd"], token.EtherOnChain(ctx.ChainId())},
			curve.V2Config{Gas: 200_000},
		).Add(
			common.HexToAddress("0x1447787533cf2f4cf41ee667f6e8662cde68c3ba"),
			[]token.Token{bscTokens["eth"], token.EtherOnChain(ctx.ChainId())},
		),
	)
}
