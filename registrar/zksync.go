package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/syncswap"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var zkTokens = map[string]token.Token{
	"usdc": token.NewPartialToken(chain.Zksync, common.HexToAddress("0x3355df6D4c9C3035724Fd0e3914dE96A5a83aaf4"), 6),
}

func registerZksyncFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethZk, nil))

	// VelocoreVolatile
	// ctx.MustRegisterFactory(velocore.NewVelocoreVolatileFactory(
	// 	ctx,
	// 	name.VelocoreVolatileZk,
	// 	common.HexToAddress("0x544D7D954f7c8f3dF1b0ffCE0736647Eab6a5232"),
	// 	common.HexToAddress("0xf5E67261CB357eDb6C7719fEFAFaaB280cB5E2A6"),
	// ))

	// KoiFinance
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Koi,
			common.HexToAddress("0x40be1cBa6C5B47cDF9da7f963B6F761F4C60627D"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, solidly.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("pairFee")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Koi,
			common.HexToAddress("0x488A92576DA475f7429BC9dec9247045156144D3"),
			append(uniswap.DefaultV3Fees, 5000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Koi,
				StateMulticall: common.HexToAddress("0xEEbB50700E6F9749FD936e734698573eaf65709E"),
			},
		),
	)

	// SyncSwapClassic
	ctx.MustRegisterFactory(syncswap.NewSyncSwapClassicProtocolFactory(
		ctx,
		name.SyncSwapClassic,
		common.HexToAddress("0xf2DAd89f2788a8CD54625C60b55cD3d2D0ACa7Cb"),
		common.HexToAddress("0x621425a1Ef6abE91058E9712575dcc4258F8d091"),
	).Disable(
		common.HexToAddress("0x266d534d0f739faaf6c26f2d1dfa47eb8cf3e948"),
	))

	// SyncSwapStable
	ctx.MustRegisterFactory(syncswap.NewSyncSwapStableProtocolFactory(
		ctx,
		name.SyncSwapStable,
		common.HexToAddress("0x5b9f21d407F35b10CbfDDca17D5D84b129356ea3"),
		common.HexToAddress("0x621425a1Ef6abE91058E9712575dcc4258F8d091"),
	))

	// SpaceFi
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SpaceFi,
		common.HexToAddress("0x0700Fb51560CfC8F896B2c812499D17c5B0bF6A7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Velocore
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Velocore,
			common.HexToAddress("0xE140EaC2bB748c8F456719a457F26636617Bb0E9"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xE140EaC2bB748c8F456719a457F26636617Bb0E9"), solidly.FeeFactoryAbi)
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

	// VeSync
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.VeSync,
			common.HexToAddress("0x529Bd7Fc43285B96f1e8d5158626d1F15bb8A834"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x529Bd7Fc43285B96f1e8d5158626d1F15bb8A834"), solidly.FeeFactoryAbi)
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

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiZk,
		common.HexToAddress("0x33D9936b7B7BC155493446B5E6dDC0350EB83AEC"),
		common.HexToAddress("0xE965D582eb41eEAa8163911E169dAeB963B45747"),
		izumi.DefaultFees,
	))
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiNewZk,
		common.HexToAddress("0x575Bfc57B0D3eA0d31b132D622643e71735A6957"),
		common.HexToAddress("0xE965D582eb41eEAa8163911E169dAeB963B45747"),
		izumi.DefaultFees,
	))

	// Maverick
	ctx.MustRegisterFactory(
		maverick.NewMaverickV1ProtocolFactory(
			ctx,
			name.MaverickV1Zk,
			common.HexToAddress("0x2C1a605f843A2E18b7d7772f0Ce23c236acCF7f5"),
			common.HexToAddress("0x77eE88B1c9CCe741eC35553730Eb1F19cD45a379"),
			"https://api.studio.thegraph.com/query/42519/maverick-zksync-new-2/version/latest",
		).Disable(
			common.HexToAddress("0x9391cd21632feb6bb32882a5f8d9abc179de0089"),
		),
	)

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightZk,
			common.HexToAddress("0x84d05333f1F5Bf1358c3f63A113B1953C427925D"),
			zkTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8E86e46278518EFc1C5CEd245cBA2C7e3ef11557"), 6), // USD+
		),
	)

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Zk,
		common.HexToAddress("0xE656d70bc3550e3EEE9dE7dC79367A44Fd13d975"),
		common.HexToAddress("0x636DfeB023463F176f87D61E3B604231986bd935"),
	))

	// EZKalibur
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.EZKalibur,
		common.HexToAddress("0x15C664A62086c06D43E75BB3fddED93008B8cE63"),
		solidly.CamelotFactoryAbi,
	))

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2Zk,
		common.HexToAddress("0xd03D8D566183F0086d8D09A84E1e30b58Dd5619d"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3Zk,
			common.HexToAddress("0x1BB72E0CbbEA93c08f535fc7856E0338D7F7a8aB"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0xFBa3DF3A4Bfb70D1aD4A56CFC0b5A5Afa2D8f180"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// ZkSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ZkSwap,
		common.HexToAddress("0x3a76e377ED58c8731F9DF3A36155942438744Ce3"),
		&uniswap.Fee{
			Numerator:   8,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("getSwapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint16))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// VelocoreStable
	// ctx.MustRegisterFactory(
	// 	velocore.NewVelocoreStableProtocolFactory(
	// 		ctx,
	// 		name.VelocoreStableZk,
	// 		common.HexToAddress("0xf5E67261CB357eDb6C7719fEFAFaaB280cB5E2A6"),
	// 		common.HexToAddress("0xf55150000aac457eCC88b34dA9291e3F6E7DB165"),
	// 	).Add(
	// 		common.HexToAddress("0xFC35C6a59654F71D77a73Ad4Dcc1A08e7F066DB7"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8E86e46278518EFc1C5CEd245cBA2C7e3ef11557"), 6), // USD+
	// 		zkTokens["usdc"],
	// 	).Add(
	// 		common.HexToAddress("0xF880D0B0CB38641381d54661c1C7F62341Ef779E"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2039bb4116B4EFc145Ec4f0e2eA75012D6C0f181"), 18), // BUSD
	// 		zkTokens["usdc"],
	// 	).Add(
	// 		common.HexToAddress("0x9306EcB2Cd439b4E16b3640061Cc3dB4bAb09025"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x493257fD37EDB34451f62EDf8D2a0C418852bA4C"), 6), // USDT
	// 		zkTokens["usdc"],
	// 	),
	// )

	// Zkera
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Zkera,
		common.HexToAddress("0xBC918775C20959332c503d51a9251C2405d9cF88"),
		gambit.V1VariantDefault,
		zkTokens["usdc"],
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBBeB516fb02a01611cBBE0453Fe3c580D7281011"), 8), // WBTC
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
	))

	// SyncSwapClassicV2
	ctx.MustRegisterFactory(syncswap.NewSyncSwapV2ClassicProtocolFactory(
		ctx,
		name.SyncSwapClassicV2,
		common.HexToAddress("0x0a34FBDf37C246C0B401da5f00ABd6529d906193"),
	))

	// SyncSwapStableV2
	ctx.MustRegisterFactory(syncswap.NewSyncSwapV2StableProtocolFactory(
		ctx,
		name.SyncSwapStableV2,
		common.HexToAddress("0x81251524898774F5F2FCaE7E7ae86112Cb5C317f"),
	).Disable(
		common.HexToAddress("0x35e23f4d02f073d7c93d6de0d1a3c4781acb302d"),
	))

	// SyncSwapAquaV2
	ctx.MustRegisterFactory(syncswap.NewSyncSwapAquaProtocolFactory(
		ctx,
		name.SyncSwapAquaV2,
		common.HexToAddress("0x20b28B1e4665FFf290650586ad76E977EAb90c5D"),
		common.HexToAddress("0x63ad090242B4399691D3C1e2E9df4c2d88906EBb"),
	))

	// SyncSwapAquaV2.1
	ctx.MustRegisterFactory(syncswap.NewSyncSwapAquaProtocolFactory(
		ctx,
		name.SyncSwapAquaV21,
		common.HexToAddress("0x0754870C1aAb00eDCFABDF4e6FEbDD30e90f327d"),
		common.HexToAddress("0x63ad090242B4399691D3C1e2E9df4c2d88906EBb"),
	))

	// // Koi
	// ctx.MustRegisterFactory(
	// 	solidly.NewSolidlyLikeProtocolFactory(
	// 		ctx,
	// 		name.Koi,
	// 		common.HexToAddress("0x40be1cBa6C5B47cDF9da7f963B6F761F4C60627D"),
	// 		&solidly.Fee{
	// 			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
	// 				mc := multicall.NewContract(pool, solidly.FeePoolAbi)
	// 				return []*multicall.ContractCall{mc.Call("pairFee")}
	// 			},
	// 			Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
	// 				return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
	// 			},
	// 		},
	// 		solidly.SolidlyFactoryAbi,
	// 	),
	// )

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3ZK,
			common.HexToAddress("0x8FdA5a7a8dCA67BBcDd10F02Fa0649A937215422"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0xEEbB50700E6F9749FD936e734698573eaf65709E"),
			},
		),
	)

	// MaverickV2
	ctx.MustRegisterFactory(maverick.NewMaverickV2ProtocolFactory(
		ctx,
		name.MaverickV2Zk,
		common.HexToAddress("0x7A6902af768a06bdfAb4F076552036bf68D1dc56"),
		common.HexToAddress("0x9439280a7d04FCa28d12a4eB74c92173241d5b2F"),
	))
}
