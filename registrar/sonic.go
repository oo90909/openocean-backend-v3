package registrar

import (
	"context"
	"math/big"
	"time"

	pendleabi "backend.v3/abis/generated/pendle"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/angle"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/name"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/shurcooL/graphql"
)

func registerSonicFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Ws, nil))

	// Equalizer
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactoryWithVariant(
			ctx,
			name.EqualizerSonic,
			common.HexToAddress("0xDDD9845Ba0D8f38d3045f804f67A1a8B9A528FcC"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xDDD9845Ba0D8f38d3045f804f67A1a8B9A528FcC"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getRealFee", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, constants.BigPows[18]
				},
			},
			solidly.SolidlyFactoryAbi,
			solidly.VariantEqualizer,
		).Disable(
			common.HexToAddress("0x9c71483463e4b23685685ee8b523df48ebd5415e"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewEliteRingsFactory(
			ctx,
			name.EqualizerSonic,
			common.HexToAddress("0x7f142a18f1B476809c4994C63811feF4afD14134"),
			common.HexToAddress("0xB0C855A7FB3716EBC1c4505218De4bF2186125Ba"),
			common.HexToAddress("0x0966CAE7338518961c2d35493D3EB481A75bb86B"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd3DCe716f3eF535C5Ff8d041c1A41C3bd89b97aE"), 6), // scUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd4aA386bfCEEeDd9De0875B3BA07f51808592e22"), 6), // eliteRingsScUSD
		),
	)
	ctx.MustRegisterFactory(
		staking.NewEliteRingsFactory(
			ctx,
			name.EqualizerSonic,
			common.HexToAddress("0xBa65aa3954878a9B225b10355e1e24Cc4dD10692"),
			common.HexToAddress("0xB82Beb0860BDe0838e7B721d747528F24A258825"),
			common.HexToAddress("0x1Ec2b9a77A7226ACD457954820197F89B3E3a578"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3bcE5CB273F0F148010BbEa2470e7b5df84C7812"), 18), // scETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdc2dE2f2C0122FF7cb8482DC47DA75a6a5D1A88B"), 18), // eliteRingsScETH
		),
	)

	// SilverSwap
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SilverSwap,
		common.HexToAddress("0xb860200BD68dc39cEAfd6ebb82883f189f4CdA76"),
		algebra.Config{
			Variant:        variant.SpiritSwapV3,
			StateMulticall: common.HexToAddress("0x573d43b31F7E937117b319a4A9f098c0bf72AE05"),
			FlatTicks:      true,
		},
	))

	// MetropolisV1
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MetropolisV1,
		common.HexToAddress("0x1570300e9cFEC66c9Fb0C8bc14366C86EB170Ad0"),
		&uniswap.Fee{
			Numerator:   300,
			Denominator: 100000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("feeAmount")
			},
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Metropolis
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.Metropolis,
		common.HexToAddress("0x39D966c1BaFe7D3F1F53dA4845805E15f7D6EE43"),
		common.HexToAddress("0x6dd434082EAB5Cd134B33719ec1FF05fE985B97b"),
		append(traderjoe.DefaultBinSteps, 30),
	))

	// SpookySwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SpookySwapSonic,
		common.HexToAddress("0xEE4bC42157cf65291Ba2FE839AE127e3Cc76f741"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SpookyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SpookyV3Sonic,
			common.HexToAddress("0x3D91B700252e0E3eE7805d12e048a988Ab69C8ad"),
			append(uniswap.DefaultV3Fees, 1400),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SpookyV3,
				StateMulticall: common.HexToAddress("0x1aA298Ae7c53D8DAFA200ED49608649BFA76a446"),
			},
		),
	)

	// Wagmi
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.WagmiSonic,
			common.HexToAddress("0x56CFC796bC88C9c7e1b38C2b0aF9B7120B079aef"),
			append(uniswap.DefaultV3Fees, 1500), // TODO fee=0?
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Wagmi,
				StateMulticall: common.HexToAddress("0x1aA298Ae7c53D8DAFA200ED49608649BFA76a446"),
			},
		),
	)

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Sonic,
			common.HexToAddress("0xcb2436774C3e191c85056d248EF4260ce5f27A9D"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x1aA298Ae7c53D8DAFA200ED49608649BFA76a446"),
			},
		),
	)

	// SolidlyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SolidlyV3Sonic,
			common.HexToAddress("0x777fAca731b17E8847eBF175c94DbE9d81A8f630"),
			[]uint64{1, 10, 50, 100},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.NoVariant,
				StateMulticall: common.HexToAddress("0xfE9a934A8607EF020aDf22D4431d6cE6005Aa4d3"),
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

	// Dyorswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Dyorswap,
		common.HexToAddress("0xd8863d794520285185197F97215c8B8AD04E8815"),
		&uniswap.Fee{Numerator: 30, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// BeethovenX
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactoryWithHttpClient(
		ctx,
		name.BeethovenXSonic,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		"https://gateway.thegraph.com/api/subgraphs/id/wwazpiPPt5oJMiTNnQ2VjVxKnKakGDuE2FfEZPD4TKj",
		func(c *graphql.Client, skip int) ([]balancer.V2GraphPool, error) {
			var q struct {
				Pools []balancer.V2GraphPool `graphql:"pools(first: 1000, skip: $skip, orderBy: totalLiquidity, orderDirection: desc, where: {swapEnabled: true})"`
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip)})
			if err != nil {
				return nil, err
			}
			return q.Pools, nil
		},
		balancer.NewHttpClientWithHeaders(map[string]string{"Authorization": "Bearer 5dfebdab9b66815006c4b184fc5cdd90"}),
	))

	// SonicMarket
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SonicMarket,
		common.HexToAddress("0x01D6747dD2d65dDD90FAEC2C84727c2706ee28E2"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// MemeBox
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MemeBoxSonic,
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

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Sonic,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0xc8521e41DE46036A61c562062862681f0060CD7E"),
	))

	// Shadow
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Shadow,
			common.HexToAddress("0xcD2d0637c94fe77C2896BbCBB174cefFb08DE6d7"),
			[]uint64{1, 5, 10, 50, 100, 200},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.RamsesV3,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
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

	// ThickV2
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ThickV2,
			common.HexToAddress("0x7Ca1dCCFB4f49564b8f13E18a67747fd428F1C40"),
			[]uint64{1, 8, 64},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.ThickV2,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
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

	// SwapX
	ctx.MustRegisterFactory(solidly.NewSolidlyLikeProtocolFactory(
		ctx,
		name.SwapX,
		common.HexToAddress("0x05c1be79d3aC21Cc4B727eeD58C9B2fF757F5663"),
		&solidly.Fee{
			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
				mc := multicall.NewContract(common.HexToAddress("0x05c1be79d3aC21Cc4B727eeD58C9B2fF757F5663"), solidly.FeeFactoryAbi)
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
	).Disable(
		common.HexToAddress("0xFf3cAca58c5af69cE846C9a7cDE54d6B31a1B452"),
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SwapXCL,
		common.HexToAddress("0x8121a3F8c4176E9765deEa0B95FA2BDfD3016794"),
		algebra.Config{
			Variant:        variant.SwapX,
			StateMulticall: common.HexToAddress("0x573d43b31F7E937117b319a4A9f098c0bf72AE05"),
			FlatTicks:      true,
		},
	))

	// WOS
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.Wos,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb1e25689D55734FD3ffFc939c4C3Eb52DFf8A794"), 18), // OS
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9f0df7799f6fdad409300080cff680f5a23df4b1"), 18), // WOS
		),
	)

	// ShadowV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.ShadowV2,
			common.HexToAddress("0x2dA25E7446A70D7be65fd4c053948BEcAA6374c8"),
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

	// DeFive
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DeFive,
		common.HexToAddress("0x47524ca6578E172878aBf6fD6f3E1Cd106c551e6"),
		&uniswap.Fee{Numerator: 18, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Navigator
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Navigator,
		common.HexToAddress("0xe9263682E837eFabb145f8C632B9d2c518D90652"),
		gambit.V1VariantNavigator,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x29219dd400f2Bf60E5a23d13Be72B486D4038894"), 6),
		//token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x309C92261178fA0CF748A855e90Ae73FDb79EBc7"), 18), // WETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x50c42dEAcD8Fc9773493ED674b675bE577f2634b"), 18), // WETH
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x541FD749419CA806a8bc7da8ac23D346f2dF8B77"), 18), // SolvBTC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd3DCe716f3eF535C5Ff8d041c1A41C3bd89b97aE"), 6),  // scUSD
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6047828dc181963ba44974801FF68e538dA5eaF9"), 6),  // USDT
	))

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Sonic,
			common.HexToAddress("0x5362dBb1e601abF3a4c14c22ffEdA64042E5eAA3"),
			3,
		),
	)

	// Amped
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Amped,
		common.HexToAddress("0x5B8caae7cC6Ea61fb96Fd251C4Bc13e48749C7Da"),
		gambit.V1VariantAmped,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x29219dd400f2Bf60E5a23d13Be72B486D4038894"), 6),
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x50c42dEAcD8Fc9773493ED674b675bE577f2634b"), 18), // WETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x79bbF4508B1391af3A0F4B30bb5FC4aa9ab0E07C"), 18), // Anon
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE5DA20F15420aD15DE0fa650600aFc998bbE3955"), 18), // stS
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd3DCe716f3eF535C5Ff8d041c1A41C3bd89b97aE"), 18), // scUSD
	))

	// Stout
	ctx.MustRegisterFactory(
		staking.NewDUSXPhrotocolFactory(
			ctx,
			name.Stout,
			common.HexToAddress("0xa1ba6ee9ea1abb234281117a3e8ba0995252fd0a"),
			common.HexToAddress("0x2a7d5d7D71332bbeA18fb72Ba335EaF4857A1b45"),
		).Add(
			common.HexToAddress("0x24E2A86176F209CcE828714c48f804fd7444A89a"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe30e73Cc52EF50A4E4a8b1a3dd0b002b2276F854"), 18), // DUSX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x29219dd400f2Bf60E5a23d13Be72B486D4038894"), 6),  // USDC.e
		).Add(
			common.HexToAddress("0xB969195dB5d756AC7a7EA78a69F20Fe1f172a494"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe30e73Cc52EF50A4E4a8b1a3dd0b002b2276F854"), 18), // DUSX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6047828dc181963ba44974801FF68e538dA5eaF9"), 6),  // USDT
		),
	)

	// Arm registry
	ctx.MustRegisterFactory(
		staking.NewArmRegistryFactory(
			ctx,
			name.OriginARMSonic,
			common.HexToAddress("0x2F872623d1E1Af5835b08b0E49aAd2d81d649D30"),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb1e25689D55734FD3ffFc939c4C3Eb52DFf8A794"), 18), // OS
			1,
		),
	)

	// Aave stata
	// ctx.MustRegisterFactory(
	// 	wrapper.NewAaveStataProtocolFactory(
	// 		ctx,
	// 		name.AaveStataSonic,
	// 		common.HexToAddress("0x0727a6494095511078d63143a8a1e90b9f310880"),
	// 		common.HexToAddress("0x5362dBb1e601abF3a4c14c22ffEdA64042E5eAA3"),
	// 		1,
	// 	),
	// )
	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataV2Sonic,
			common.HexToAddress("0xFeeb6FE430B7523fEF2a38327241eE7153779535"),
			common.HexToAddress("0x5362dBb1e601abF3a4c14c22ffEdA64042E5eAA3"),
			2,
		),
	)

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableSonic,
		balancer.PoolTypeStable,
		common.HexToAddress("0x815ab57a5a2e4976cec0b43c2d50cf26ef6f31fd"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedSonic,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x4726eb55c37f0353f6d5011b5652d44a87d60fc3"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	).Disable(
		common.HexToAddress("0x2e04647bbaBBa96E5EaBfAEf44750fde8149837F"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableSonic,
		common.HexToAddress("0x6187f6c78ca4d89490d959e9c629b93214e6776e"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
		common.HexToAddress("0x8A83Aa9bb7C4Cff14ae0aEcec0fB9ef234901c0C"),
	).Disable(
		common.HexToAddress("0xCBbb0A78F3C6251e9BC54682e7CB1d32b6E4F9f9"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroESonic,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0xf023731dD8758D7C869af10005e6380Cb57775a9"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableSonic,
		balancer.PoolTypeStable,
		common.HexToAddress("0x482eE54595f79B6BA34b75754A4983134148Affb"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3ReClammSonic,
		balancer.PoolTypeReClamm,
		common.HexToAddress("0x99c13B259138a8ad8badbBfB87A4074591310De0"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedSonic,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x7F43e26A3f58446C4dF021a690dc56a3968962ED"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableSonic,
		balancer.PoolTypeStable,
		common.HexToAddress("0x3ed9B71B5cC9CB5987Ecb63B88923824C890e0f9"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x7761659f9e9834ad367e4d25e0306ba7a4968daf"),
	))

	// Silo
	ctx.MustRegisterFactory(staking.NewXSiloProtocolFactory(
		ctx,
		name.Silo,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb098AFC30FCE67f1926e735Db6fDadFE433E61db"), 18), // SILO
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4451765739b2D7BCe5f8BC95Beaf966c45E1Dcc9"), 18), // xSILO
	))

	// Trevee stkscUSD
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.TreveeStkscUSD,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4D85bA8c3918359c78Ed09581E5bc7578ba932ba"), 6), // stkscUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9fb76f7ce5FCeAA2C42887ff441D46095E494206"), 6), // wstkscUSD
		),
	)

	// Atlantis 1.2.1
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Atlantis,
		common.HexToAddress("0x7C839669a12FAE0BFBE2F6a16516Dd2ADc2F1a1b"),
		algebra.Config{
			Variant:        variant.Atlantis,
			StateMulticall: common.HexToAddress("0xf9D58c8aeAFaE0497aa2CC40fD40d3A8Ed3dD7B2"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleSonic,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// Omni
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.OmniSonic,
		common.HexToAddress("0x7d9D51267f7e9e6b46a48E0A75c0086F46777087"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))
	// OmniV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OmniV3Sonic,
			common.HexToAddress("0xd6Ab0566e7E60B67c50AC73ddFf4e3DdcB829EC2"),
			append(uniswap.DefaultV3Fees, 50, 80),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Omni,
				StateMulticall:      common.HexToAddress("0xd6A54F6AbbeC409a2eFD81F01A3b22b6ef74950e"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Parallel
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.ParallelSonic,
			common.HexToAddress("0xBEFBAe2330186F031b469e26283aCc66bb5F8826"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.ParallelSonic,
			token.NewPartialToken(chain.Sonic, common.HexToAddress("0x08417cdb7F52a5021bB4eb6E0deAf3f295c3f182"), 18), // USDp
			token.NewPartialToken(chain.Sonic, common.HexToAddress("0xe8a3DA6f5ed1cf04c58ac7f6A7383641e877517b"), 18), // sUSDp
		),
	)

	registerSonicCurves(ctx)
	registerSonicStableJack(ctx)
}

func registerSonicCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Sonic)

	// CurveV1
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveSonic,
			common.HexToAddress("0x427Caf62D66fCec08FA55F0991DBCA66a8BfA7E7"),
		).AddNg(
			common.HexToAddress("0xd3dc6b2c947f1bca4d4a85114b34a71985606cd2"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6047828dc181963ba44974801FF68e538dA5eaF9"), 6), // USDT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x29219dd400f2Bf60E5a23d13Be72B486D4038894"), 6), // USDC
		).AddNg(
			common.HexToAddress("0xff11f56281247ead18db76fd23b252156738fa94"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3bcE5CB273F0F148010BbEa2470e7b5df84C7812"), 18), // scETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x50c42dEAcD8Fc9773493ED674b675bE577f2634b"), 18), // WETH
		).AddNg(
			common.HexToAddress("0x2fd7ccda50ed88fe17e15f3d5d8d51da4ccb43f3"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd3DCe716f3eF535C5Ff8d041c1A41C3bd89b97aE"), 6), // scUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x29219dd400f2Bf60E5a23d13Be72B486D4038894"), 6), // USDC
		),
	)
}

func registerSonicStableJack(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Sonic)
	// Stable Jack
	ctx.MustRegisterFactory(
		pendle.NewJackProtocolFactory(
			ctx,
			name.StableJack,
			common.HexToAddress("0xAD7812BbA8e8c9FF8E14825E748a247f5a4D575c"),
		).Add(
			common.HexToAddress("0x341f3abf25a8426620718737c26c61b706b12bd7"),
			common.HexToAddress("0xDDEB598a49dfdD7E13F7Ff5D354eF4562FfB429E"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd3DCe716f3eF535C5Ff8d041c1A41C3bd89b97aE"), 6),  // scUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x11d686ef994648ead6180c722f122169058389ee"), 18), // PT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd2901d474b351bc6ee7b119f9c920863b0f781b2"), 18), // YT
			pendleabi.DTokenRegistryGroupCore{
				AToken:            common.HexToAddress("0xa8ef8219D5702f125E02B8478CA633aAEFa68281"),
				XToken:            common.HexToAddress("0x11d686EF994648Ead6180c722F122169058389ee"),
				BaseToken:         common.HexToAddress("0x019A3D809649e99F5e7c628B280Fb1e8a7f69Af0"),
				YieldBearingToken: common.HexToAddress("0xf41ECda82C54745aF075B79b6b31a18dD986BA4c"),
				WethToken:         common.HexToAddress("0x039e2fB66102314Ce7b64Ce5Ce3E5183bc94aD38"),
			},
			2,
		).Add(
			common.HexToAddress("0xB465044543dF71bb8AE1BD0405a7E6b7E3Bbe9B6"),
			common.HexToAddress("0xd6F7c8fDE1a54367C8389975C4D287D483DEdb14"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9F0dF7799f6FDAd409300080cfF680f5A23df4b1"), 18), // wOS
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xbe1B1dd422d94f9c1784FB9356ef83A29E1A8cFa"), 18), // PT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe16Bb6061B3567ee86285ab7780187cB39aCC55E"), 18), // YT
			pendleabi.DTokenRegistryGroupCore{
				AToken:            common.HexToAddress("0x43Fd495383fD3A85070774F4a11a9C35ee7410a0"),
				XToken:            common.HexToAddress("0xbe1B1dd422d94f9c1784FB9356ef83A29E1A8cFa"),
				BaseToken:         common.HexToAddress("0x0A6F4c98D087445Ef92b589c6f39D22C4373615F"),
				YieldBearingToken: common.HexToAddress("0x9F0dF7799f6FDAd409300080cfF680f5A23df4b1"),
				WethToken:         common.HexToAddress("0x039e2fB66102314Ce7b64Ce5Ce3E5183bc94aD38"),
			},
			1,
		).Add(
			common.HexToAddress("0xB465044543dF71bb8AE1BD0405a7E6b7E3Bbe9B6"),
			common.HexToAddress("0xF5924fa4AF54229fC3078780Aa29ed2FF1DE79F3"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE5DA20F15420aD15DE0fa650600aFc998bbE3955"), 18), // stS
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFCA91fEEe65DB34448A83a74f4f8970b5dddfa7c"), 18), // PT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0fa31f0d5a574F083E0be272a6CF807270352b3f"), 18), // YT
			pendleabi.DTokenRegistryGroupCore{
				AToken:            common.HexToAddress("0x67Bfd693E1fA67Ed17c4BbdD393a7137d616Ed2a"),
				XToken:            common.HexToAddress("0xFCA91fEEe65DB34448A83a74f4f8970b5dddfa7c"),
				BaseToken:         common.HexToAddress("0x682D7F02BC57Bc64bfb36078454601Ba0Efbe155"),
				YieldBearingToken: common.HexToAddress("0xE5DA20F15420aD15DE0fa650600aFc998bbE3955"),
				WethToken:         common.HexToAddress("0x039e2fB66102314Ce7b64Ce5Ce3E5183bc94aD38"),
			},
			1,
		).Add(
			common.HexToAddress("0x4f22F13828C27b6d8FdEac116155d1Df15F31875"),
			common.HexToAddress("0xbabb106337734755cf4d2041bcac78ee6f09e0ee"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9fb76f7ce5fceaa2c42887ff441d46095e494206"), 6),  // wstkscUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE8dcBc94a1A852E7F53713a0E927eF16D980b278"), 18), // PT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8e1E17343B8e4F5e1baA868500163212e00366cc"), 18), // YT
			pendleabi.DTokenRegistryGroupCore{
				AToken:            common.HexToAddress("0x3c2FC726f88fcD3181aF4B313c8a9791E6D5Ac25"),
				XToken:            common.HexToAddress("0xE8dcBc94a1A852E7F53713a0E927eF16D980b278"),
				BaseToken:         common.HexToAddress("0xa45a770dc22946BfdaB681C33Fd6134599979106"),
				YieldBearingToken: common.HexToAddress("0xB27F555175E67783BA16f11DE3168F87693E3c8F"),
				WethToken:         common.HexToAddress("0x039e2fB66102314Ce7b64Ce5Ce3E5183bc94aD38"),
			},
			1,
		),
	)
}
