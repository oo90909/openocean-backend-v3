package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/name"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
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
			[]token.Token{bscTokens["ust"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x83D69Ef5c9837E21E2389D47d791714F5771F29b"), 18),
			},
			curve.V1Config{CacheVirtualPrice: true},
		),
	)

	// Nerve
	// ctx.MustRegisterFactory(
	// 	nerve.NewNerveProtocolFactory(
	// 		ctx,
	// 		name.Nerve,
	// 		common.HexToAddress("0x2EBe8CDbCB5fB8564bC45999DAb8DA264E31f24E"),
	// 		nerve.NerveAbi,
	// 	).Add(
	// 		common.HexToAddress("0x1B3771a66ee31180906972580adE9b81AFc5fCDc"), bscTokens["busd"], bscTokens["usdt"], bscTokens["usdc"],
	// 	),
	// )

	// Synapse
	// ctx.MustRegisterFactory(
	// 	nerve.NewNerveProtocolFactory(
	// 		ctx,
	// 		name.Synapse,
	// 		common.HexToAddress("0x0AF91FA049A7e1894F480bFE5bBa20142C6c29a9"),
	// 		nerve.SynapseAbi,
	// 	).Add(
	// 		common.HexToAddress("0x28ec0B36F0819ecB5005cAB836F4ED5a2eCa4D13"), bscTokens["nusd"], bscTokens["busd"], bscTokens["usdc"], bscTokens["usdt"],
	// 	),
	// )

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
		).AddWithConfig(
			common.HexToAddress("0x19EC9e3F7B21dd27598E7ad5aAe7dC0Db00A806d"),
			[]token.Token{bscTokens["busd"], bscTokens["usdc"], bscTokens["usdt"]},
			curve.V1Config{PoolToken: common.HexToAddress("0x5b5bD8913D766D005859CE002533D4838B0Ebbb5"), DynamicFee: true},
		),
	)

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
				StateMulticall: common.HexToAddress("0x593F39A4Ba26A9c8ed2128ac95D109E8e403C485"),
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
				StateMulticall:      common.HexToAddress("0x9DAd2ED7ADc6eaacf81589Cd043579c9684E5C81"),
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
				StateMulticall: common.HexToAddress("0x593F39A4Ba26A9c8ed2128ac95D109E8e403C485"),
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
		common.HexToAddress("0x59dE3B49314Bf5067719364A2Cb43e8525ab93FA"),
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

	// overnight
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
}
