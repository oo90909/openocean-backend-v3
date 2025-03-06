package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var ftmTokens = map[string]token.Token{
	"btc":   token.NewPartialToken(chain.Fantom, common.HexToAddress("0x321162Cd933E2Be498Cd2267a90534A804051b11"), 8),
	"eth":   token.NewPartialToken(chain.Fantom, common.HexToAddress("0x74b23882a30290451a17c44f4f05243b6b58c76d"), 18),
	"weth":  token.NewPartialToken(chain.Fantom, common.HexToAddress("0x695921034f0387eAc4e11620EE91b1b15A6A09fE"), 18),
	"usdc":  token.NewPartialToken(chain.Fantom, common.HexToAddress("0x04068da6c83afcfa0e13ba15a6696662335d5b75"), 6),
	"dai":   token.NewPartialToken(chain.Fantom, common.HexToAddress("0x8d11ec38a3eb5e956b052f67da8bdc9bef8abf3e"), 18),
	"fusdt": token.NewPartialToken(chain.Fantom, common.HexToAddress("0x049d68029688eabf473097a2fc38ef61633a3c7a"), 6),
	"mim":   token.NewPartialToken(chain.Fantom, common.HexToAddress("0x82f0B8B456c1A451378467398982d4834b6829c1"), 18),
}

func registerFantomFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wftm, nil))

	// SpiritSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SpiritSwap,
		common.HexToAddress("0xEF45d134b73241eDa7703fa787148D9C9F4950b0"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SpookySwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SpookySwap,
		common.HexToAddress("0x152eE697f2E276fA89E96742e9bB9aB1F2E61bE3"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapFtm,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// JetSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.JetSwapFtm,
		common.HexToAddress("0xf6488205957f0b4497053d6422F49e27944eE3Dd"),
		&uniswap.Fee{Numerator: 1, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// HyperJump
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.HyperJumpFtm,
		common.HexToAddress("0x991152411A7B5A14A8CF0cDDE8439435328070dF"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PaintSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PaintSwap,
		common.HexToAddress("0x733A9D1585f2d14c77b49d39BC7d7dd14CdA4aa5"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// WigoSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.WigoSwap,
		common.HexToAddress("0xC831A5cBfb4aC2Da5ed5B194385DFD9bF5bFcBa7"),
		&uniswap.Fee{Numerator: 19, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Yoshi
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Yoshi,
		common.HexToAddress("0xc5bc174cb6382fbab17771d05e6a918441deceea"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// DarkKnight
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DarkKnight,
		common.HexToAddress("0x7d82F56ea0820A9d42b01C3C28F1997721732218"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SoulSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SoulSwap,
		common.HexToAddress("0x1120e150dA9def6Fe930f4fEDeD18ef57c0CA7eF"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Excalibur
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Excalibur,
		common.HexToAddress("0x08b3CCa975a82cFA6f912E0eeDdE53A629770D3f"),
		&uniswap.Fee{
			Numerator:   150,
			Denominator: 100000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return mc.Call("feeAmount")
			},
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Tomb
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Tomb,
		common.HexToAddress("0xE236f6890F1824fa0a7ffc39b1597A5A6077Cfe9"),
		&uniswap.Fee{Numerator: 5, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Frax
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.FraxFtm,
		common.HexToAddress("0xf55c563148ca0c0f1626834ec1b8651844d76792"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Solidly
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.SolidlyFtm,
			common.HexToAddress("0x3fAaB499b519fdC5819e3D7ed0C26111904cbc28"),
			&solidly.Fee{},
			solidly.SolidlyFactoryAbi,
		),
	)

	// SpiritSwapV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.SpiritSwapV2,
			common.HexToAddress("0x9d3591719038752db0c8bEEe2040FfcC3B2c6B9c"),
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

	// Equalizer
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Equalizer,
			common.HexToAddress("0xc6366EFD0AF1d09171fe0EBF32c7943BB310832a"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xc6366EFD0AF1d09171fe0EBF32c7943BB310832a"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getRealFee", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// FVM
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Fvm,
			common.HexToAddress("0x472f3C3c9608fe0aE8d702f3f8A2d12c410C881A"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x472f3C3c9608fe0aE8d702f3f8A2d12c410C881A"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee0", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// KyberSwap
	ctx.MustRegisterFactory(kyber.NewKyberSwapProtocolFactory(
		ctx,
		name.KyberSwapFtm,
		common.HexToAddress("0x78df70615ffc8066cc0887917f2cd72092c86409"),
	))

	// E3
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.E3Ftm,
		common.HexToAddress("0x8597dB3ba8dE6BAAdEDa8cBa4dAC653E24a0e57B"),
		common.HexToAddress("0xfF4a06e3eb9561f4605E5274EA25c13060e60C37"),
		[]uint64{1, 2, 5, 10, 15, 20, 25},
	))

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Ftm,
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			3,
		),
	)

	// Geist
	// ctx.MustRegisterFactory(
	// 	wrapper.NewAaveProtocolFactory(
	// 		ctx,
	// 		name.Geist,
	// 		common.HexToAddress("0x9FAD24f572045c7869117160A571B2e50b10d068"),
	// 		2,
	// 	),
	// )

	// Skeleton
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Skeleton,
			common.HexToAddress("0x650b8F4869B57Ba90E107ff6a33aE97D4bC2Fdb2"),
			append(uniswap.DefaultV3Fees, 2500, 50000, 100000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Skeleton,
				StateMulticall:      common.HexToAddress("0x6d8e9bd8f845f51a224e216b6dd25d5e593d8dd3"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Thick
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Thick,
			common.HexToAddress("0xE6dA85feb3B4E0d6AEd95c41a125fba859bB9d24"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Thick,
				StateMulticall:      common.HexToAddress("0x6d8e9bd8f845f51a224e216b6dd25d5e593d8dd3"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// BeethovenX
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BeethovenX,
		common.HexToAddress("0x20dd72Ed959b6147912C2e529F0a0C651c33c9ce"),
		"https://gateway.thegraph.com/api/46d94493a192947117e93d4b5d4fe562/subgraphs/id/4XKeW12D2RAhqefPYT3MLoT64p1JnT5TBLnYaNeSLA8k",
		nil,
	))

	// SpiritSwapV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SpiritSwapV3,
		common.HexToAddress("0xb860200BD68dc39cEAfd6ebb82883f189f4CdA76"),
		algebra.Config{
			Variant:             variant.SpiritSwapV3,
			StateMulticall:      common.HexToAddress("0x1742e72F2e08827F73F3ce98d6c5D72BfC62C5aD"),
			StateMulticallAbi:   algebra.SpiritV3StateMultciallAbi,
			StatePoolNormalizer: algebra.SpiritV3StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// SolidlyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SolidlyV3Ftm,
			common.HexToAddress("0x70Fe4a44EA505cFa3A57b95cF2862D4fd5F0f687"),
			[]uint64{1, 10, 50, 100},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.NoVariant,
				StateMulticall: common.HexToAddress("0x01Ec93c289cB003e741f621cDD4FE837243f8905"),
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

	// SpookyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SpookyV3,
			common.HexToAddress("0x7928a2c48754501f3a8064765ECaE541daE5c3E6"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SpookyV3,
				StateMulticall: common.HexToAddress("0x6d8e9bd8f845f51a224e216b6dd25d5e593d8dd3"),
			},
		),
	)

	registerFantomGambits(ctx)
	registerFantomCurves(ctx)

	// MemeBox
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MemeBoxFtm,
		common.HexToAddress("0x079463f811e6EB2E226908E79144CDDB59a7fB71"),
		&uniswap.Fee{
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("poolFee")
			},
		},
		uniswap.UniswapV2FactoryAbi,
	))
}

func registerFantomGambits(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Fantom)

	// Mummy
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Mummy,
		common.HexToAddress("0xA6D7D0e650aa40FFa42d845A354c12c2bc0aB15f"),
		gambit.V1VariantDefault,
		ftmTokens["btc"],
		ftmTokens["eth"],
		ftmTokens["usdc"],
		ftmTokens["fusdt"],
		ftmTokens["dai"],
		token.EtherOnChain(chain.Fantom).Wrapped(),
	))

	// Morphex
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Morphex,
		common.HexToAddress("0x245cD6d33578de9aF75a3C0c636c726b1A8cbdAa"),
		gambit.V1VariantDefault,
		token.EtherOnChain(chain.Fantom).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x28a92dde19D9989F39A49905d7C9C2FAc7799bDf"), 6),  // USDC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf1648C50d2863f780c57849D812b4B7686031A3D"), 8),  // WBTC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x695921034f0387eAc4e11620EE91b1b15A6A09fE"), 18), // WETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcc1b99dDAc1a33c201a742A1851662E87BC7f22C"), 6),  // USDT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1B6382DBDEa11d97f24495C9A90b7c88469134a4"), 6),  // axlUSDC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd226392C23fb3476274ED6759D4a478db3197d82"), 6),  // axlUSDT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2F733095B80A04b38b0D10cC884524a3d09b836a"), 6),  // USDC.e
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfe7eDa5F2c56160d406869A8aA4B2F365d544C7B"), 18), // axlETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x448d59B4302aB5d2dadf9611bED9457491926c8e"), 8),  // axlWBTC
	))

	// Lif3
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Lif3Ftm,
		common.HexToAddress("0x58e3018B9991aBB9075776537f192669D69cA930"),
		gambit.V1VariantDefault,
		ftmTokens["btc"],
		ftmTokens["eth"],
		ftmTokens["usdc"],
		token.EtherOnChain(chain.Fantom).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x841FAD6EAe12c286d1Fd18d1d525DFfA75C7EFFE"), 18), // BOO
	))

	// MummyV2
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.MummyV2,
		common.HexToAddress("0x7e9E9d925846B110B025041cfdF9942f2C401F4F"),
		gambit.V1VariantDefault,
		token.EtherOnChain(chain.Fantom).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcc1b99dDAc1a33c201a742A1851662E87BC7f22C"), 6),  // USDT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x28a92dde19D9989F39A49905d7C9C2FAc7799bDf"), 6),  // USDC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x695921034f0387eAc4e11620EE91b1b15A6A09fE"), 18), // WETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf1648C50d2863f780c57849D812b4B7686031A3D"), 8),  // WBTC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x91a40C733c97a6e1BF876EaF9ed8c08102eB491f"), 18), // DAI
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1B6382DBDEa11d97f24495C9A90b7c88469134a4"), 6),  // axlUSDC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd226392C23fb3476274ED6759D4a478db3197d82"), 6),  // axlUSDT
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2F733095B80A04b38b0D10cC884524a3d09b836a"), 6),  // USDC.e
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfe7eDa5F2c56160d406869A8aA4B2F365d544C7B"), 18), // axlETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x448d59B4302aB5d2dadf9611bED9457491926c8e"), 8),  // axlWBTC
	))

	// Equity
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Equity,
		common.HexToAddress("0x0Fb84ADB9c16D28b92c09c382CaadbDdD8e354c4"),
		gambit.V1VariantEquity,
		token.EtherOnChain(chain.Fantom).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x28a92dde19D9989F39A49905d7C9C2FAc7799bDf"), 6), // USDC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1B6382DBDEa11d97f24495C9A90b7c88469134a4"), 6), // axlUSDC
	))
}

func registerFantomCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Fantom)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveFtm,
			common.HexToAddress("0x686d67265703D1f124c45E33d47d794c566889Ba"),
		).Add(
			common.HexToAddress("0x2dd7C9371965472E5A5fD28fbE165007c61439E1"),
			ftmTokens["mim"], ftmTokens["fusdt"], ftmTokens["usdc"],
		).AddWithPoolToken(
			common.HexToAddress("0x3ef6a01a0f81d6046290f3e2a8c5b843e738e604"),
			[]token.Token{
				ftmTokens["btc"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdbf31df14b66535af65aac99c32e9ea844e14501"), 8), // renBTC
			},
			common.HexToAddress("0x5B5CFE992AdAC0C9D48E05854B2d91C73a003858"),
		).Add(
			common.HexToAddress("0xa58f16498c288c357e28ee899873ff2b55d7c437"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfB98B335551a418cD0737375a2ea0ded62Ea213b"), 18), // miMATIC
			ftmTokens["fusdt"], ftmTokens["usdc"],
		).Add(
			common.HexToAddress("0x9dc516a18775d492c9f061211C8a3FDCd476558d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdc301622e621166BD8E82f2cA0A26c13Ad0BE355"), 18), // FRAX
			ftmTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x846e4D51d7E2043C1a87E0Ab7490B93FB940357b"), 6), // UST
			ftmTokens["fusdt"],
		).Add(
			common.HexToAddress("0xad71Fc10Fca8Ce6a98843A64b95E0C63516CA7F3"),
			ftmTokens["fusdt"], ftmTokens["usdc"], ftmTokens["dai"], ftmTokens["mim"],
		).Add(
			common.HexToAddress("0x6e6c999e1893dc2e68b4193108bec307b6c42f96"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5f0456F728E2D59028b4f5B8Ad8C604100724C6A"), 18), // L3USD
			ftmTokens["fusdt"], ftmTokens["usdc"],
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Ftm,
			common.HexToAddress("0xE5De15A9C9bBedb4F5EC13B131E61245f2983A69"),
		).AddWithConfig(
			common.HexToAddress("0x3a1659Ddcf2339Be3aeA159cA010979FB49155FF"),
			[]token.Token{ftmTokens["fusdt"], ftmTokens["btc"], ftmTokens["eth"]},
			curve.V2Config{Gas: 375_000},
		).AddWithConfig(
			common.HexToAddress("0xC0B78F2e96De56d08C7608697680e935FE47295B"),
			[]token.Token{
				ftmTokens["usdc"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x13082681E8CE9bd0aF505912d306403592490Fc7"), 18), // PAR
			},
			curve.V2Config{Gas: 440_000},
		),
	)
}
