package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/ambient"
	"backend.v3/protocol/angle"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/ekubo"
	"backend.v3/protocol/euler"
	"backend.v3/protocol/fluid"
	"backend.v3/protocol/gsm"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/psm"
	"backend.v3/protocol/rfq/bebop"
	"backend.v3/protocol/rfq/clipper"
	"backend.v3/protocol/rfq/hashflow"
	"backend.v3/protocol/rfq/native"
	"backend.v3/protocol/rfq/swaap"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/usdx"
	"backend.v3/protocol/venus"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var ethTokens = map[string]token.Token{
	"dai":    token.NewPartialToken(chain.Eth, common.HexToAddress("0x6b175474e89094c44da98b954eedeac495271d0f"), 18),
	"usdc":   token.NewPartialToken(chain.Eth, common.HexToAddress("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"), 6),
	"usdt":   token.NewPartialToken(chain.Eth, common.HexToAddress("0xdac17f958d2ee523a2206206994597c13d831ec7"), 6),
	"frax":   token.NewPartialToken(chain.Eth, common.HexToAddress("0x853d955aCEf822Db058eb8505911ED77F175b99e"), 18),
	"ageur":  token.NewPartialToken(chain.Eth, common.HexToAddress("0x1a7e4e63778B4f12a199C062f3eFdD288afCBce8"), 18),
	"eure":   token.NewPartialToken(chain.Eth, common.HexToAddress("0x3231Cb76718CDeF2155FC47b5286d82e6eDA273f"), 18),
	"wbtc":   token.NewPartialToken(chain.Eth, common.HexToAddress("0x2260fac5e5542a773aa44fbcfedf7c193bc2c599"), 8),
	"stg":    token.NewPartialToken(chain.Eth, common.HexToAddress("0xAf5191B0De278C7286d6C7CC6ab6BB8A73bA2Cd6"), 18),
	"fei":    token.NewPartialToken(chain.Eth, common.HexToAddress("0x956F47F50A910163D8BF957Cf5846D573E7f87CA"), 18),
	"usdm":   token.NewPartialToken(chain.Eth, common.HexToAddress("0x59D9356E565Ab3A36dD77763Fc0d87fEaf85508C"), 18),
	"crvUsd": token.NewPartialToken(chain.Eth, common.HexToAddress("0xf939E0A03FB07F59A73314E73794Be0E57ac1b4E"), 18),
	"gho":    token.NewCachedToken(chain.Eth, common.HexToAddress("0x40D16FC0246aD3160Ccc09B8D0D3A2cD28aE6C2f"), 18, "GHO", "Gho Token"),
	"usdx":   token.NewPartialToken(chain.Eth, common.HexToAddress("0xf3527ef8dE265eAa3716FB312c12847bFBA66Cef"), 18),
	"frxETH": token.NewPartialToken(chain.Eth, common.HexToAddress("0x5E8422345238F34275888049021821E8E08CAa1f"), 18),
	"usr":    token.NewPartialToken(chain.Eth, common.HexToAddress("0x66a1E37c9b0eAddca17d3662D6c05F4DECf3e110"), 18),
	"wstETH": token.NewPartialToken(chain.Eth, common.HexToAddress("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0"), 18),
	"usde":   token.NewPartialToken(chain.Eth, common.HexToAddress("0x4c9EDD5852cd905f086C759E8383e09bff1E68B3"), 18),
	"rETH":   token.NewPartialToken(chain.Eth, common.HexToAddress("0xae78736Cd615f374D3085123A210448E74Fc6393"), 18),
	"stETH":  token.NewPartialToken(chain.Eth, common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18),
}

func registerEthFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Weth, nil))

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2,
		common.HexToAddress("0x5C69bEe701ef814a2B6a3EDD4B1652CB9cc5aA6f"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwap,
		common.HexToAddress("0xC0AEe478e3658e2610c5F7A4A2E1777cE9e4f2Ac"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// ShibaSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ShibaSwap,
		common.HexToAddress("0x115934131916C8b277DD010Ee02de363c09d037c"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000, NumeratorCall: func(pool common.Address) *multicall.ContractCall {
			c := multicall.NewContract(pool, uniswap.FeePoolAbi)
			return c.Call("totalFee")
		}},
		uniswap.UniswapV2FactoryAbi,
	))

	// DeFiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DeFiSwap,
		common.HexToAddress("0x9DEB29c9a4c7A88a3C0257393b7f3335338D9A9D"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Verse
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Verse,
		common.HexToAddress("0xee3E9E46E34a27dC755a63e2849C9913Ee1A06E2"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2Eth,
		common.HexToAddress("0x1097053Fd2ea711dad45caCcc45EfF7548fCB362"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Apeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ApeswapEth,
		common.HexToAddress("0xBAe5dc9B19004883d0377419FeF3c2C8832d7d7B"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Swapr
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Swapr,
		common.HexToAddress("0xd34971BaB6E5E356fd250715F5dE0492BB070452"),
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

	// Innoswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.InnoswapEth,
		common.HexToAddress("0x1F8c25f8DA3990Ecd3632eE4F02C2eA37755C3c6"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Solidly
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Solidly,
			common.HexToAddress("0x777de5Fe8117cAAA7B44f396E93a401Cf5c9D4d6"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, solidly.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("feeRatio")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					fn := result[0].(*big.Int)
					return []*big.Int{fn.Div(fn, big.NewInt(100))}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3,
			common.HexToAddress("0x1F98431c8aD98523631AE4a59f267346ea31F984"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant: variant.UniswapV3,
				// StateMulticall: common.HexToAddress("0x9c764D2e92dA68E4CDfD784B902283A095ff8b63"),
				StateMulticall: common.HexToAddress("0x026d6305c4dD2A076b83743E7ebb4944d2EC1f6F"),
			},
		).Disable(
			common.HexToAddress("0xf5Dae9E48D268f1b607f19D8bf22f0DFb904147D"),
		),
	)

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3Eth,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x3b37830DCFe11849B8bF25A49816147E7D261Ac7"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// KyberSwap
	ctx.MustRegisterFactory(
		kyber.NewKyberSwapProtocolFactory(
			ctx,
			name.KyberSwap,
			common.HexToAddress("0x833e4083B7ae46CeA85695c4f7ed25CDAd8886dE"),
		),
	)

	// BancorCarbon
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.BancorCarbon,
			common.HexToAddress("0xC537e898CD774e2dCBa3B14Ea6f34C93d5eA45e1"),
		),
	)

	// BalancerV1
	// ctx.MustRegisterFactory(
	// 	balancer.NewBalancerV1ProtocolFactory(
	// 		ctx,
	// 		name.BalancerV1,
	// 		common.HexToAddress("0x6317c5e82a06e1d8bf200d21f4510ac2c038ac81"),
	// 		"https://api.thegraph.com/subgraphs/name/balancer-labs/balancer",
	// 	),
	// )

	// Frax
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV2LikeProtocolFactory(
			ctx,
			name.Frax,
			common.HexToAddress("0x43eC799eAdd63848443E2347C49f5f52e8Fe0F6f"),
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
		),
	)

	// Wombat
	// ctx.MustRegisterFactory(
	// 	wombat.NewWombatProtocolFactory(
	// 		ctx,
	// 		name.Wombat,
	// 		common.HexToAddress("0x5781b4fe4fAdB61ea2483eEDD9498388F9b353b1"),
	// 		common.HexToAddress("0xE506D93B4f37d6b6efCe050bc610b116693DeE6d"),
	// 	).Add(
	// 		common.HexToAddress("0x0020A8890e723CD94660A5404C4BCCBB91680db6"), ethTokens["ageur"], ethTokens["eure"],
	// 	).AddDynamic(
	// 		common.HexToAddress("0x3161f40EA6c0C4cC8b2433d6D530EF255816E854"),
	// 		token.EtherOnChain(ctx.ChainId()).Wrapped(),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5E8422345238F34275888049021821E8E08CAa1f"), 18), // frxETH
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xac3E018457B222d93114458476f3E3416Abbe38F"), 18), // sfrxETH
	// 	).AddDynamic(
	// 		common.HexToAddress("0xF8E32cA46AC28799c8FB7DCe1Ac11A4541160734"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0"), 18), // wstETH
	// 		token.EtherOnChain(ctx.ChainId()).Wrapped(),
	// 	).AddDynamic(
	// 		common.HexToAddress("0x647CC8816C2d60A5fF4d1ffeF27a5b3637d5ac81"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA35b1B31Ce002FBF2058D22F30f95D405200A15b"), 18), // ETHx
	// 		token.EtherOnChain(ctx.ChainId()).Wrapped(),
	// 	),
	// )

	// KyberElastic
	// ctx.MustRegisterFactory(
	// 	kyber.NewKyberElasticProtocolFactory(
	// 		ctx,
	// 		name.KyberElastic,
	// 		common.HexToAddress("0xC7a590291e07B9fe9E64b86c58fD8fC764308C4A"),
	// 		common.HexToAddress("0xE506D93B4f37d6b6efCe050bc610b116693DeE6d"),
	// 		kyber.DefaultKyberElasticFees,
	// 	),
	// )

	// DodoV1
	ctx.MustRegisterFactory(
		dodo.NewDodoV1ProtocolFactory(
			ctx,
			name.DodoV1,
			common.HexToAddress("0x3A97247DF274a17C59A3bd12735ea3FcDFb49950"),
		),
	)

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2,
			common.HexToAddress("0x6fdDB76c93299D985f4d3FC7ac468F9A168577A4"), // DSP factory
			common.HexToAddress("0x2c32DFC4df92DF02AE9d9ad0750A3F209ddCA61A"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2,
			common.HexToAddress("0x72d220cE168C4f361dD4deE5D826a01AD8598f6C"), // DVM factory
			common.HexToAddress("0x2c32DFC4df92DF02AE9d9ad0750A3F209ddCA61A"),
		),
	)

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV2,
			common.HexToAddress("0x7d2768dE32b0b80b7a3454c06BdAc94A69DDc7A9"),
			2,
		),
	)
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3,
			common.HexToAddress("0x87870Bca3F3fD6335C3F4ce8392D69350B4fA4E2"),
			3,
		),
	)

	// Maverick
	ctx.MustRegisterFactory(
		maverick.NewMaverickV1ProtocolFactory(
			ctx,
			name.MaverickV1,
			common.HexToAddress("0xEb6625D65a0553c9dBc64449e56abFe519bd9c9B"),
			common.HexToAddress("0xADc6ceD7666779EDe88E82c95E363450aC59bfd3"),
			"https://gateway-arbitrum.network.thegraph.com/api/d18ab2f2349132c30868e39b40a6e23a/subgraphs/id/EntUFEoStXKonWNwr12bcvJ2qH8x5Wbyjck9fApWEm1J",
		),
	)

	// ClipperRfq
	// ctx.MustRegisterFactory(
	// 	clipper.NewClipperRfqProtocolFactory(
	// 		ctx,
	// 		name.ClipperRfq,
	// 		common.HexToAddress("0x655eDCE464CC797526600a462A8154650EEe4B77"),
	// 		"https://blade-api.sushi.com",
	// 	),
	// )
	ctx.MustRegisterFactory(
		clipper.NewClipperRfqV2ProtocolFactory(
			ctx,
			name.ClipperRfq,
			common.HexToAddress("0x5a6A62EC6478e4Ee7397Ecd0710B876307Be6a12"),
			"https://blade-api.sushi.com",
		),
	)

	// SmarDex
	ctx.MustRegisterFactory(uniswap.NewSmarProtocolFactory(
		ctx,
		name.SmarDexV2,
		common.HexToAddress("0xB878DC600550367e14220d4916Ff678fB284214F"),
		common.HexToAddress("0xC33984ABcAe20f47a754eF78f6526FeF266c0C6F"),
	))

	// Native
	// ctx.MustRegisterFactory(native.NewNativeRfqProtocolFactory(
	// 	ctx,
	// 	name.Native,
	// 	common.HexToAddress("0xEAd050515E10fDB3540ccD6f8236C46790508A76"),
	// 	"https://newapi.native.org",
	// 	"589a9336226d9847a2e798314245cb11a030746d",
	// ))

	// NativeV2
	ctx.MustRegisterFactory(native.NewNativeV2RfqProtocolFactory(
		ctx,
		name.NativeV2,
		common.HexToAddress("0xa540ec8C73322200d68E1B86c471A5C850854f22"),
		"https://v2.api.native.org/swap-api-v2",
		"81e543a6372bd31f1d26f2babe19ca34f3f5b77f",
	))

	// Swaap
	ctx.MustRegisterFactory(swaap.NewSwaapRfqProtocolFactory(
		ctx,
		name.SwaapV2,
		common.HexToAddress("0xd315a9C38eC871068FEC378E4Ce78AF528C76293"),
		"https://api.swaap.finance",
		"AIzaSyB5DLDN5jv_3C0eJVMoPonYmYcJNmUWbSc",
	))

	// HashflowV3
	ctx.MustRegisterFactory(hashflow.NewHashflowV3ProtocolFactory(
		ctx,
		name.HashflowV3,
		common.HexToAddress("0x55084eE0fEf03f14a305cd24286359A35D735151"),
		"https://api.hashflow.com",
		"f1c17c5d-5b40-412d-9b08-1091df8658fe",
	))

	// TraderJoe
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.TraderJoeV21,
		common.HexToAddress("0xDC8d77b69155c7E68A95a4fb0f06a71FF90B943a"),
		common.HexToAddress("0x2691f337ABEB0146F16441ca4f82F363275851d5"),
		traderjoe.DefaultBinSteps,
	))

	// Synapse
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.SynapseEth,
			common.HexToAddress("0x93124c923dA389Bc0f13840fB822Ce715ca67ED6"), // SwapDeployer
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x1116898DdA4015eD8dDefb84b6e8Bc24528Af2d8"),
			common.HexToAddress("0x1B84765dE8B7566e4cEAF4D0fD3c5aF52D3DdE4F"),
			ethTokens["dai"], ethTokens["usdc"], ethTokens["usdt"],
		),
	)

	// BalancerV2
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("C4ayEZP2yTXRAB8vSaTrgN4m9anTe9Mdm2ViyiAuV9TV"),
		nil,
	))

	// SolidlyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SolidlyV3,
			common.HexToAddress("0x70Fe4a44EA505cFa3A57b95cF2862D4fd5F0f687"),
			[]uint64{1, 10, 50, 100},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.NoVariant,
				StateMulticall: common.HexToAddress("0xEc11395462BC83e7A2a313F20C816593831fe5c2"),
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

	// Psm
	ctx.MustRegisterFactory(
		psm.NewPsmProtocolFactory(
			ctx,
			name.Psm,
			common.HexToAddress("0x89B78CfA322F6C5dE0aBcEecab66Aee45393cC5A"),
			ethTokens["dai"],
		).Add(
			ethTokens["usdc"],
			common.HexToAddress("0x0A59649758aa4d66E25f08Dd01271e891fe52199"),
		),
	)

	// StakeWise
	// ctx.MustRegisterFactory(staking.NewStakeWiseProtocolFactory(
	// 	ctx,
	// 	name.StakeWise,
	// 	common.HexToAddress("0xC874b064f465bdD6411D45734b56fac750Cda29A"),
	// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFe2e637202056d30016725477c5da089Ab0A043A"), 18),
	// ))

	// RocketPool
	ctx.MustRegisterFactory(staking.NewRocketProtocolFactory(
		ctx,
		name.RocketPool,
		common.HexToAddress("0x2cac916b2A963Bf162f076C0a8a4a8200BCFBfb4"),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xae78736Cd615f374D3085123A210448E74Fc6393"), 18),
	))

	// Lido
	ctx.MustRegisterFactory(wrapper.NewLidoWrapperFactory(
		ctx,
		name.Lido,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0"), 18),
	))
	ctx.MustRegisterFactory(staking.NewLidoStakingProtocolFactory(
		ctx,
		name.Lido,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18),
	))
	ctx.MustRegisterFactory(staking.NewLidoMaticProtocolFactory(
		ctx,
		name.Lido,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7D1AfA7B718fb893dB30A3aBc0Cfc608AaCfeBB0"), 18),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9ee91F9f426fA633d227f7a9b000E28b9dfd8599"), 18),
	))

	// BancorV2
	// ctx.MustRegisterFactory(bancor.NewBancorV2ProtocolFactory(
	// 	ctx,
	// 	name.BancorV2,
	// 	common.HexToAddress("0xC0205e203F423Bcd8B2a4d6f8C8A154b0Aa60F19"),
	// 	common.HexToAddress("0x2F9EC37d6CcFFf1caB21733BdaDEdE11c823cCB0"),
	// 	common.HexToAddress("0xE506D93B4f37d6b6efCe050bc610b116693DeE6d"),
	// 	token.NewCachedToken(ctx.ChainId(), common.HexToAddress("0x1F573D6Fb3F13d689FF844B4cE37794d79a7FF1C"), 18, "BNT", "Bancor Network Token"),
	// ))

	// MaverickV2
	ctx.MustRegisterFactory(maverick.NewMaverickV2ProtocolFactory(
		ctx,
		name.MaverickV2,
		common.HexToAddress("0x0A7e848Aca42d879EF06507Fca0E7b33A0a63c1e"),
		common.HexToAddress("0x6A9EB38DE5D349Fe751E0aDb4c0D9D391f94cc8D"),
	))

	// Gsm
	ctx.MustRegisterFactory(
		gsm.NewGsmProtocolFactory(
			ctx,
			name.Gsm,
			ethTokens["gho"],
		).Add(
			ethTokens["usdc"],
			common.HexToAddress("0x0d8eFfC11dF3F229AA1EA0509BC9DFa632A13578"),
		).Add(
			ethTokens["usdt"],
			common.HexToAddress("0x686F8D21520f4ecEc7ba577be08354F4d1EB8262"),
		),
	)

	// WOETH
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.Woeth,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x856c4efb76c1d1ae02e20ceb03a2a6a08b0b8dc3"), 18), // OETH
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xdcee70654261af21c44c093c300ed3bb97b78192"), 18), // WOETH
		),
	)

	// POL
	ctx.MustRegisterFactory(
		staking.NewPolMigratorFactory(
			ctx,
			name.PolMigrator,
			common.HexToAddress("0x29e7DF7b6A1B2b07b731457f499E1696c60E2C4e"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x7D1AfA7B718fb893dB30A3aBc0Cfc608AaCfeBB0"), 18), // MATIC
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x455e53CBB86018Ac2B8092FdCd39d8444aFFC3F6"), 18), // POL
		),
	)

	// WUSDM
	ctx.MustRegisterFactory(
		staking.NewUsdmWrapperFactory(
			ctx,
			name.Wusdm,
			ethTokens["usdm"],
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x57F5E098CaD7A3D1Eed53991D4d66C45C9AF7812"), 18), // WUSDM
		),
	)

	// LitePsm
	ctx.MustRegisterFactory(
		psm.NewLitePsmProtocolFactory(
			ctx,
			name.LitePsm,
			common.HexToAddress("0xf6e72Db5454dd049d0788e411b06CfAF16853042"),
			common.HexToAddress("0x37305B1cD40574E4C5Ce33f8e8306Be057fD7341"),
			ethTokens["dai"],
			ethTokens["usdc"],
		),
	)
	// LitePsm
	ctx.MustRegisterFactory(
		psm.NewDaiUsdsConverterProtocolFactory(
			ctx,
			name.LitePsm,
			common.HexToAddress("0x3225737a9Bbb6473CB4a45b7244ACa2BeFdB276A"),
			ethTokens["dai"],
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xdC035D45d973E3EC169d2276DDab16f1e407384F"), 18), // USDS
		),
	)
	ctx.MustRegisterFactory(
		psm.NewMkrSkyConverterProtocolFactory(
			ctx,
			name.LitePsm,
			common.HexToAddress("0xA1Ea1bA18E88C381C724a75F23a130420C403f9a"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x9f8F72aA9304c8B593d555F12eF6589cC3A579A2"), 18), // MKR
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x56072C95FAA701256059aa122697B133aDEd9279"), 18), // SKY
		),
	)
	ctx.MustRegisterFactory(
		psm.NewSUsdsProtocolFactory(
			ctx,
			name.LitePsm,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xdc035d45d973e3ec169d2276ddab16f1e407384f"), 18), // USDS
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xa3931d71877c0e7a3148cb7eb4463524fec27fbd"), 18), // SUSDS
		),
	)

	// SavingscrvUSD
	ctx.MustRegisterFactory(
		staking.NewUsdmWrapperFactory(
			ctx,
			name.ScrvUSD,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xf939E0A03FB07F59A73314E73794Be0E57ac1b4E"), 18), // crvUSD,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x0655977FEb2f289A4aB78af67BAB0d17aAb84367"), 18), // ScrvUSD
		),
	)

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.Pendle,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkEth,
		common.HexToAddress("0x6511eBA915fC1b94b2364289CCa2b27AE5898d80"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// TETH
	ctx.MustRegisterFactory(
		staking.NewTEthProtocolFactory(
			ctx,
			name.Treehouse,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0"), 18), // wstETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD11c452fc99cF405034ee446803b6F6c1F6d5ED8"), 18), // TETH
			common.HexToAddress("0xefa3fa8e85d2b3cfdb250cdea156c2c6c90628f5"),
		),
	)

	// USD0
	ctx.MustRegisterFactory(
		staking.NewUsd0ProtocolFactory(
			ctx,
			name.Usd0,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x73a15fed60bf67631dc6cd7bc5b6e8da8190acf5"), 18), // USD0
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x35d8949372d46b7a3d5a56006ae77b215fc69bc0"), 18), // USD0++
		),
	)

	// sUSDX
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.Usdx,
			ethTokens["usdx"], // USDX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7788A3538C5fc7F9c7C8A74EAC4c898fC8d87d92"), 18), // sUSDX
		),
	)
	// USDX
	ctx.MustRegisterFactory(
		usdx.NewUsdxProtocolFactory(
			ctx,
			name.Usdx,
			common.HexToAddress("0xb45c42fbf8af8df5a1fa080a351e9b2f8e0a56d1"),
			ethTokens["usdx"], // USDX
		),
	)

	// WOUSD
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.Wousd,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x2A8e1E676Ec238d8A992307B495b45B3fEAa5e86"), 18), // OUSD
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xd2af830e8cbdfed6cc11bab697bb25496ed6fa62"), 18), // WOUSD
		),
	)

	// Arm registry
	ctx.MustRegisterFactory(
		staking.NewArmRegistryFactory(
			ctx,
			name.OriginARM,
			common.HexToAddress("0x6bac785889A4127dB0e0CeFEE88E0a9F1Aaf3cC7"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x856c4Efb76C1D1AE02e20CEB03A2A6a08b0b8dC3"), 18), // OETH
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			0,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewArmRegistryFactory(
			ctx,
			name.OriginARM,
			common.HexToAddress("0x85B78AcA6Deae198fBF201c82DAF6Ca21942acc6"),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // OETH
			1,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewArmRegistryFactory(
			ctx,
			name.OriginARM,
			common.HexToAddress("0xfB0A3CF9B019BFd8827443d131b235B3E0FC58d2"),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x35fA164735182de50811E8e2E824cFb9B6118ac2"), 18), // eeth
			1,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewArmRegistryFactory(
			ctx,
			name.OriginARM,
			common.HexToAddress("0xceda2d856238aa0d12f6329de20b9115f07c366d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4c9edd5852cd905f086c759e8383e09bff1e68b3"), 18), // usde
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18), // susde
			2,
		),
	)

	// Ambient
	ctx.MustRegisterFactory(ambient.NewAmbientProtocolFactory(
		ctx,
		name.Ambient,
		common.HexToAddress("0xAaAaAAAaA24eEeb8d57D431224f73832bC34f688"),
		common.HexToAddress("0xCA00926b6190c2C59336E73F02569c356d7B6b56"),
	))

	// Aave stata
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStata,
			common.HexToAddress("0x411D79b8cC43384FDE66CaBf9b6a17180c842511"),
			common.HexToAddress("0x87870Bca3F3fD6335C3F4ce8392D69350B4fA4E2"),
			1,
		),
	)
	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataV2,
			common.HexToAddress("0xCb0b5cA20b6C5C02A9A3B2cE433650768eD2974F"),
			common.HexToAddress("0x87870Bca3F3fD6335C3F4ce8392D69350B4fA4E2"),
			2,
		),
	)

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithLens(
		ctx,
		name.UniswapV4,
		common.HexToAddress("0x000000000004444c5dc75cB358380D2e3dE08A90"),
		common.HexToAddress("0x7fFE42C4a5DEeA5b0feC41C94C136Cf115597227"),
		common.HexToAddress("0x66a9893cC07D91D95644AEDD05D03f95e1dBA8Af"),
		config.TheGraphUrl("DiYPVdygkfjDWhbxGSqAQxwBKmfKnkWQojqeM2rkLb3G"),
		nil,
		common.HexToAddress("0x7461Bd2FA6BaAb2E5d87cf9e8DEdcc9ceF0971d4"),
	))

	// Fluid
	ctx.MustRegisterFactory(fluid.NewFluidDexProtocolFactory(
		ctx,
		name.FluidDexETH,
		common.HexToAddress("0xC93876C0EEd99645DD53937b25433e311881A27C"),
	))

	// Gammaswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Gammaswap,
		common.HexToAddress("0x5FbE219e88f6c6F214Ce6f5B1fcAa0294F31aE1b"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableEth,
		balancer.PoolTypeStable,
		common.HexToAddress("0xB9d01CA61b9C181dA1051bFDd28e1097e920AB14"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableEth,
		common.HexToAddress("0xD53F5d8d926fb2a0f7Be614B16e649B8aC102D83"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
		common.HexToAddress("0xb18fA0cb5DE8cecB8899AAE6e38b1B7ed77885dA"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableEth,
		common.HexToAddress("0x355bd33f0033066bb3de396a6d069be57353ad95"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
		common.HexToAddress("0xBDbADc891BB95DEE80eBC491699228EF0f7D6fF1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedEth,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x201efd508c8dfe9de1a13c2452863a78cb2a86cc"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
	).Disable(
		common.HexToAddress("0x33832529ca354536728A2f2515E4E2106A8D8afA"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroEEth,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0xE9B0a3bc48178D7FE2F5453C8bc1415d73F966d0"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableEth,
		balancer.PoolTypeStable,
		common.HexToAddress("0xe42C2E153BB0A8899b59C73F5Ff941f9742F1197"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedEth,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x332694Ef46D880DF6Ea9593e04CB8ABEE5F81D99"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableEth,
		common.HexToAddress("0x187a05fb9e4234Dd310ae74215743560D1BAA6Ac"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
		common.HexToAddress("0xBDbADc891BB95DEE80eBC491699228EF0f7D6fF1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableEth,
		common.HexToAddress("0x92bad7860B85811E422eCaEAF38a672F8925fcfb"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x136f1efcc3f8f88516b9e94110d56fdbfb1778d1"),
		common.HexToAddress("0xBDbADc891BB95DEE80eBC491699228EF0f7D6fF1"),
	))

	// Bebop
	ctx.MustRegisterFactory(bebop.NewBebopRfqProtocolFactory(
		ctx,
		name.BebopEth,
		common.HexToAddress("0xbbbbbBB520d69a9775E85b458C58c648259FAD5F"),
		"https://api.bebop.xyz",
		"wss://api.bebop.xyz",
		config.Global().BebopApiAuth,
		config.Global().BebopWsAuth,
	))

	// Ring Exchange
	ctx.MustRegisterFactory(
		uniswap.NewRingV2ProtocolFactory(
			ctx,
			name.RingExchangeEth,
			common.HexToAddress("0xeb2A625B704d73e82946D8d026E1F588Eed06416"),
			common.HexToAddress("0x39d1d8fcC5E6EEAf567Bce4e29B94fec956D3519"),
			common.HexToAddress("0x7D86394139bf1122E82FDF45Bb4e3b038A4464DD"),
			&uniswap.Fee{Numerator: 3, Denominator: 1000},
		),
	)

	// EulerSwap
	ctx.MustRegisterFactory(
		euler.NewEulerSwapProtocolFactory(
			ctx,
			name.EulerswapEth,
			common.HexToAddress("0xb013be1D0D380C13B58e889f412895970A2Cf228"),
			common.HexToAddress("0x208fF5Eb543814789321DaA1B5Eb551881D16b06"),
		),
	)

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3Eth,
			common.HexToAddress("0xbACEB8eC6b9355Dfc0269C18bac9d6E2Bdc29C4F"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x026d6305c4dD2A076b83743E7ebb4944d2EC1f6F"),
			},
		),
	)

	// Ekubo
	ctx.MustRegisterFactory(
		ekubo.NewEkuboProtocolFactory(
			ctx,
			name.EkuboEth,
			common.HexToAddress("0x9995855C00494d039aB6792f18e368e530DFf931"),
			common.HexToAddress("0x0c95eA31e4501B3b879Cae2232087E478D44aEAB"),
			common.HexToAddress("0x51d02A5948496a67827242EaBc5725531342527C"),
			common.HexToAddress("0xd4279c050da1f5c5b2830558c7a08e57e12b54ec"),
			common.HexToAddress("0x553a2EFc570c9e104942cEC6aC1c18118e54C091"),
			common.HexToAddress("0x91cB8a896cAF5e60b1F7C4818730543f849B408c"),
			common.HexToAddress("0x8C4C1F26A9F26372b88f418A939044773eE5dC01"),
			"https://eth-mainnet-api.ekubo.org",
		),
	)

	// Maple
	ctx.MustRegisterFactory(
		staking.NewMapleProtocolFactory(
			ctx,
			name.MapleEth,
			common.HexToAddress("0x134cCaaA4F1e4552eC8aEcb9E4A2360dDcF8df76"),
			common.HexToAddress("0x7aD5fFa5fdF509E30186F4609c2f6269f4B6158F"),
			common.HexToAddress("0xBe10aDcE8B6E3E02Db384E7FaDA5395DD113D8b3"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"), 6), // USDC
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x80ac24aA929eaF5013f6436cdA2a7ba190f5Cc0b"), 6), // syrupUSDC
			"https://api.maple.finance/v2/graphql",
		),
	)
	ctx.MustRegisterFactory(
		staking.NewMapleProtocolFactory(
			ctx,
			name.MapleEth,
			common.HexToAddress("0xF007476Bb27430795138C511F18F821e8D1e5Ee2"),
			common.HexToAddress("0x0cdA32E08B48bFDDbc7eE96B44b09cf286F9E21a"),
			common.HexToAddress("0xBe10aDcE8B6E3E02Db384E7FaDA5395DD113D8b3"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), 6), // USDT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x356B8d89c1e1239Cbbb9dE4815c39A1474d5BA7D"), 6), // syrupUSDT
			"https://api.maple.finance/v2/graphql",
		),
	)

	// Parallel
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.ParallelEth,
			common.HexToAddress("0x6efeDDF9269c3683Ba516cb0e2124FE335F262a2"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.ParallelEth,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x9B3a8f7CEC208e247d97dEE13313690977e24459"), 18), // USDp
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x0d45b129dc868963025Db79A9074EA9c9e32Cae4"), 18), // sUSDp
		),
	)

	// CAP
	ctx.MustRegisterFactory(
		staking.NewCapTokenProtocolFactory(
			ctx,
			name.CAPEth,
			common.HexToAddress("0xcCcc62962d17b8914c62D74FfB843d73B2a3cccC"),
			common.HexToAddress("0xcd7f45566bc0e7303fb92a93969bb4d3f6e662bb"),
		),
	)

	// Yala PSM
	ctx.MustRegisterFactory(
		psm.NewYalaPsmProtocolFactory(
			ctx,
			name.YalaPSM,
			common.HexToAddress("0x0b4e03ECb66be6774c216EA9ecA3663A85eE41fd"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xE868084cf08F3c3db11f4B73a95473762d9463f7"), 18), // YU
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"), 6),  // USDC
		),
	)

	// Renzo
	ctx.MustRegisterFactory(
		staking.NewRenzo2ProtocolFactory(
			ctx,
			name.RenzoEth,
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xbf5495Efe5DB9ce00f80364C8B423567e58d2110"), 18), // eztoken
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // sttoken
			common.HexToAddress("0x74a09653a083691711cf8215a6ab074bb4e99ef5"),
			common.HexToAddress("0x5efc9d10e42fb517456f4ac41eb5e2ebe42c8918"),
			common.HexToAddress("0x682C9Ee10E1F4bB820758F662BE0851D05150024"),
		),
	)

	// Renzo
	ctx.MustRegisterFactory(
		staking.NewRenzoProtocolFactory(
			ctx,
			name.RenzoEth,
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xbf5495Efe5DB9ce00f80364C8B423567e58d2110"), 18), // eztoken
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // sttoken
			common.HexToAddress("0x74a09653a083691711cf8215a6ab074bb4e99ef5"),
		),
	)

	// CypherethV2
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV2LikeProtocolFactory(
			ctx,
			name.CypherethV2,
			common.HexToAddress("0xCc8e4C2998395E56D06D985ba791138Edf48a8d4"),
			&uniswap.Fee{
				Numerator:   500,
				Denominator: 100000,
				NumeratorCall: func(pool common.Address) *multicall.ContractCall {
					mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
					return mc.Call("fee")
				},
				Normalizer: func(fee any) *big.Int {
					return new(big.Int).Sub(big.NewInt(100000), fee.(*big.Int))
				},
			},
			uniswap.UniswapV2FactoryAbi,
		),
	)
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.CypherethV4,
		common.HexToAddress("0xfb8Ed3485EfA29a0e4bed93351dD51B59fC4b0f0"),
		algebra.Config{
			Variant:        variant.Cyphereth,
			StateMulticall: common.HexToAddress("0x455821F32C84586AE39A2C4A274B03AF86ff59Cf"),
			FlatTicks:      true,
		},
	))

	// ZCHF
	ctx.MustRegisterFactory(
		staking.NewSavingsFactory(
			ctx,
			name.ZCHFEth,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB58E61C3098d85632Df34EecfB899A1Ed80921cB"), 18), // ZCHF
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE5F130253fF137f9917C0107659A4c5262abf6b0"), 18), // svZCHF
			common.HexToAddress("0x3BF301B0e2003E75A3e86AB82bD1EFF6A9dFB2aE"),
		),
	)

	// Supernova
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.SupernovaV2,
			common.HexToAddress("0x5aEf44EDFc5A7eDd30826c724eA12D7Be15bDc30"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x5aEf44EDFc5A7eDd30826c724eA12D7Be15bDc30"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Supernova,
		common.HexToAddress("0x44B7fBd4D87149eFa5347c451E74B9FD18E89c55"),
		algebra.Config{
			Variant:        variant.Supernova,
			StateMulticall: common.HexToAddress("0xf9D58c8aeAFaE0497aa2CC40fD40d3A8Ed3dD7B2"),
			FlatTicks:      true,
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Supernova,
		common.HexToAddress("0x44B7fBd4D87149eFa5347c451E74B9FD18E89c55"),
		algebra.Config{
			Variant:        variant.Supernova,
			StateMulticall: common.HexToAddress("0xa2A2E36C1B21623B43D71224A57b38f20B5ccF68"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0xc815b4e0abae3155f8f4f9e404f17c9fa6928eb8"), // tickSpacing=1
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Supernova,
		common.HexToAddress("0x44B7fBd4D87149eFa5347c451E74B9FD18E89c55"),
		algebra.Config{
			Variant:        variant.Supernova,
			StateMulticall: common.HexToAddress("0xED490F1031faDb4f8C7773e4f60feDe78dE0a371"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0x1c798614ef4c6a8f8a1aab25785714933e59e963"), // tickSpacing=10
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Supernova,
		common.HexToAddress("0x44B7fBd4D87149eFa5347c451E74B9FD18E89c55"),
		algebra.Config{
			Variant:        variant.Supernova,
			StateMulticall: common.HexToAddress("0xd6A54F6AbbeC409a2eFD81F01A3b22b6ef74950e"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0x44acd9579650d300ebbeac2e483b97fdcacdddc0"), // tickSpacing=50
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Supernova,
		common.HexToAddress("0x44B7fBd4D87149eFa5347c451E74B9FD18E89c55"),
		algebra.Config{
			Variant:        variant.Supernova,
			StateMulticall: common.HexToAddress("0x98A34B4E570F289a12dBD623fC3aA5388630FE76"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0xd7b7cc843331cbdc857d5e7615d320b8b4ac090e"), // tickSpacing=100
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Supernova,
		common.HexToAddress("0x44B7fBd4D87149eFa5347c451E74B9FD18E89c55"),
		algebra.Config{
			Variant:        variant.Supernova,
			StateMulticall: common.HexToAddress("0x2fef3380Fd5d173c7ea9f11f63B6d4B435E4399a"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0x42f5ecd6497d42e093de05bec73e33ceb82493da"), // tickSpacing=200
		},
	))

	registerVenus(ctx)
	registerCurves(ctx)
	registerEthAngle(ctx)
	registerStrata(ctx)

}

func registerStrata(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Eth)

	ctx.MustRegisterFactory(
		staking.NewStrataProtocolFactory(
			ctx,
			name.Strata,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x4c9EDD5852cd905f086C759E8383e09bff1E68B3"), 18), // USDe
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x3d7d6fdf07EE548B939A80edbc9B2256d0cdc003"), 18), // srUSDe
			false,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewStrataProtocolFactory(
			ctx,
			name.Strata,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x4c9EDD5852cd905f086C759E8383e09bff1E68B3"), 18), // USDe
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xC58D044404d8B14e953C115E67823784dEA53d8F"), 18), // jrUSDe
			false,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewStrataProtocolFactory(
			ctx,
			name.Strata,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x4c9EDD5852cd905f086C759E8383e09bff1E68B3"), 18), // USDe
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xA62B204099277762d1669d283732dCc1B3AA96CE"), 18), // pUSDe
			true,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewStrataProtocolFactory(
			ctx,
			name.Strata,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x4c9EDD5852cd905f086C759E8383e09bff1E68B3"), 18), // USDe
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18), // sUSDe
			false,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewStrataUsdeProtocolFactory(
			ctx,
			name.Strata,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18), // sUSDe
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x3d7d6fdf07EE548B939A80edbc9B2256d0cdc003"), 18), // srUSDe
			common.HexToAddress("0x908B3921aaE4fC17191D382BB61020f2Ee6C0e20"),
			false,
		),
	)
	ctx.MustRegisterFactory(
		staking.NewStrataUsdeProtocolFactory(
			ctx,
			name.Strata,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18), // sUSDe
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xC58D044404d8B14e953C115E67823784dEA53d8F"), 18), // jrUSDe
			common.HexToAddress("0x908B3921aaE4fC17191D382BB61020f2Ee6C0e20"),
			true,
		),
	)
}

func registerEthAngle(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Eth)

	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.AngleEth,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x0000206329b97DB379d5E1Bf586BbDB969C63274"), 18), // USDA
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x0022228a2cc5E7eF0274A7Baa600d44da5aB5776"), 18), // stUSD
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.AngleEth,
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x1a7e4e63778B4f12a199C062f3eFdD288afCBce8"), 18), // EURA
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x004626A008B1aCdC4c74ab51644093b155e59A23"), 18), // stEUR
		),
	)
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.AngleEth,
			common.HexToAddress("0x00253582b2a3FE112feEC532221d9708c64cEFAb"), // Transmuter (EURA)
		),
	)
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.AngleEth,
			common.HexToAddress("0x222222fD79264BBE280b4986F6FEfBC3524d0137"), // Transmuter (USDA)
		),
	)
}

func registerVenus(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Eth)

	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.Venus,
		ethTokens["usdc"],
		common.HexToAddress("0xcEB9503f10B781E30213c0b320bCf3b3cE54216E"),
		common.HexToAddress("0xd2ce3fb018805ef92b8C5976cb31F84b4E295F94"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.Venus,
		ethTokens["usdt"],
		common.HexToAddress("0x4f55cb0a24D5542a3478B0E284259A6B850B06BD"),
		common.HexToAddress("0xd2ce3fb018805ef92b8C5976cb31F84b4E295F94"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.Venus,
		ethTokens["wbtc"],
		common.HexToAddress("0xDcCDE673Cd8988745dA384A7083B0bd22085dEA0"),
		common.HexToAddress("0xd2ce3fb018805ef92b8C5976cb31F84b4E295F94"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.Venus,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		common.HexToAddress("0xb8fD67f215117FADeF06447Af31590309750529D"),
		common.HexToAddress("0xd2ce3fb018805ef92b8C5976cb31F84b4E295F94"),
	))
	ctx.MustRegisterFactory(venus.NewVenusSingleTokenConverterFactory(
		ctx,
		name.Venus,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd3CC9d8f3689B83c91b7B59cAB4946B063EB894A"), 18), // XVS
		common.HexToAddress("0x1FD30e761C3296fE36D9067b1e398FD97B4C0407"),
		common.HexToAddress("0xd2ce3fb018805ef92b8C5976cb31F84b4E295F94"),
	))
}

func registerCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Eth)

	crv3 := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6c3F90f043a72FA612cbac8115EE7e52BDe6E490"), 18)
	usd0 := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x73A15FeD60Bf67631dC6cd7Bc5B6e8da8190aCF5"), 18)
	crvFrax := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3175Df0976dFA876431C2E9eE6Bc45b65d3473CC"), 18)
	fxUSD := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x085780639CC2cACd35E474e71f4d000e2405d8f6"), 18)
	mim := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x99D8a9C45b2ecA8864373A26D1459e3Dff1e17F3"), 18)
	crv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD533a949740bb3306d119CC777fa900bA034cd52"), 18)
	cvxCRV := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x62B9c7356A2Dc64a1969e19C23e4f579F9810Aa7"), 18)
	msETH := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x64351fC9810aDAd17A690E4e1717Df5e7e085160"), 18)
	sdai := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x83F20F44975D03b1b09e64809B757c47f942BEeA"), 18)
	susde := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18)
	ethp := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE72B141DF173b999AE7c1aDcbF60Cc9833Ce56a8"), 18)
	pyusd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6c3ea9036406852006290770BEdFcAbA0e23A0e8"), 6)
	cvx := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4e3FBD56CD56c3e72c1403e103b45Db9da5B9D2B"), 18)
	clevcvx := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf05e58fCeA29ab4dA01A495140B349F8410Ba904"), 18)
	tbtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x18084fbA666a33d37592fA2633fD49a74DD93a88"), 18)
	sdcrv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD1b5651E55D4CeeD36251c61c50C889B36F6abB5"), 18)
	pufeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD9A442856C234a39a81a089C06451EBAa4306a72"), 18)
	eusd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA0d69E286B938e21CBf7E51D71F6A4c8918f482F"), 18)
	eurs := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdB25f211AB05b1c97D595516F45794528a807ad8"), 2)
	rsr := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x320623b8E4fF03373931769A31Fc52A4E78B5d70"), 18)
	yeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1BED97CBC3c24A4fb5C069C6E311a967386131f7"), 18)
	fxn := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x365AccFCa291e7D3914637ABf1F7635dB165Bb09"), 18)
	ycrv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFCc5c47bE19d06BF83eB04298b026F81069ff65b"), 18)
	gear := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBa3335588D9403515223F109EdC4eB7269a9Ab5D"), 18)
	yfi := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e"), 18)
	renbtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xEB4C2781e4ebA804CE9a9803C67d0893436bB27D"), 8)
	sbtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfE18be6b3Bd88A2D2A7f928d00292E7a9963CfC6"), 18)
	ecfx := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA1f82E14bc09A1b42710dF1A8a999B62f294e592"), 18)
	ald := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb26C4B3Ca601136Daf98593feAeff9E0CA702a8D"), 18)
	gusd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x056Fd409E1d7A124BD7017459dFEa2F387b6d5Cd"), 2)
	dola := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x865377367054516e17014CcdED1e7d814EDC9ce4"), 18)
	dbr := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xAD038Eb671c44b853887A7E32528FaB35dC5D710"), 18)
	inv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x41D5D79431A913C4aE7d69a668ecdfE5fF9DFB68"), 18)
	peth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x821A278dFff762c76410264303F25bF42e195C0C"), 18)
	pwrd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xF0a93d4994B3d98Fb5e3A2F90dBc2d69073Cb86b"), 18)
	eurc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1aBaEA1f7C830bD89Acc67eC4af516284b1bC33c"), 6)
	t := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xCdF7028ceAB81fA0C6971208e83fa7872994beE5"), 18)
	fpi := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5Ca135cB8527d76e932f34B5145575F9d8cbE08E"), 18)
	sfrxeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xac3E018457B222d93114458476f3E3416Abbe38F"), 18)
	fxs := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3432B6A60D23Ca0dFCa7761B7ab56459D9C964D0"), 18)
	cvxfxs := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xFEEf77d3f69374f66429C91d732A244f074bdf74"), 18)
	tBtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8dAEBADE922dF735c38C80C7eBD708Af50815fAa"), 18)
	crvRenWSBTC := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x075b1bb99792c9E1041bA13afEf80C91a1e70fB3"), 18)
	ldo := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5A98FcBEA516Cf06857215779Fd812CA3beF1B32"), 18)
	kp3r := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1cEB5cB57C4D4E2b2433641b95Dd330A33185A44"), 18)
	xeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe063F04f280c60aECa68b38341C2eEcBeC703ae2"), 18)
	ohm := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x64aa3364F17a4D01c6f1751Fd97C2BD3D7e7f1D5"), 9)
	cbeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBe9895146f7AF43049ca1c1AE358B0541Ea49704"), 18)
	ctr := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb3Ad645dB386D7F6D753B2b9C3F4B853DA6890B8"), 18)
	toke := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2e9d63788249371f1DFC918a52f8d799F4a38C94"), 18)
	usdm := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x31d4Eb09a216e181eC8a43ce79226A487D6F0BA9"), 18)
	link := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x514910771AF9Ca656af840dff83E8264EcF986CA"), 18)
	slink := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xbBC455cb4F1B9e4bFC4B73970d360c8f032EfEE6"), 18)
	stlink := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb8b295df2cd735b15BE5Eb419517Aa626fc43cD5"), 18)
	musd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe2f2a5C287993345a840Db3B0845fbC70f5935a5"), 18)
	eurt := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xC581b735A1688071A1746c968e0798D642EDE491"), 6)
	seur := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD71eCFF9342A5Ced620049e616c5035F1dB98620"), 18)
	eeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x35fA164735182de50811E8e2E824cFb9B6118ac2"), 18)
	adai := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x028171bCA77440897B824Ca71D1c56caC55b68A3"), 18)
	ausdc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBcca60bB61934080951369a648Fb03DF4F96263C"), 6)
	ausdt := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3Ed3B47Dd13EC9a98b44e6204A523E766B225811"), 6)
	// ethx := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA35b1B31Ce002FBF2058D22F30f95D405200A15b"), 18)
	// reth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9559Aaa82d9649C7A7b220E7c461d2E74c9a3593"), 18)
	// stbt := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x530824DA86689C9C17CdC2871Ff29B058345b44a"), 18)
	// ankreth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE95A203B1a91a908F9B9CE46459d101078c2c3cb"), 18)
	// cdai := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5d3a536E4D6DbD6114cc1Ead35777bAB948E3643"), 8)
	// cusdc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x39AA39c021dfbaE8faC545936693aC917d5E7563"), 8)
	mbtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xbDf245957992bfBC62B07e344128a1EEc7b7eE3f"), 8)
	aznd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x52c66B5E7f8Fde20843De900C5C8B4b0F23708A0"), 18)
	mubond := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x09AD9c6DcadCc3aB0b3E107E8E7DA69c2eEa8599"), 18)
	loaznd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xa6142276526724CFaEe9151d280385BdF43e0503"), 18)
	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.Curve,
			common.HexToAddress("0xB9fC157394Af804a3578134A6585C0dc9cc990d4"), // metapool factory
		).AddWithPoolToken(
			common.HexToAddress("0xbebc44782c7db0a1a60cb6fe97d0b483032ff1c7"),
			[]token.Token{ethTokens["dai"], ethTokens["usdc"], ethTokens["usdt"]},
			common.HexToAddress("0x6c3F90f043a72FA612cbac8115EE7e52BDe6E490"),
		).AddMetaWithConfig(
			common.HexToAddress("0xd632f22692fac7611d2aa1c0d552930d43caed3b"),
			[]token.Token{ethTokens["frax"], crv3},
			curve.V1Config{LegacyMetaPool: true},
		).AddWithPoolToken(
			common.HexToAddress("0xDcEF968d416a41Cdac0ED8702fAC8128A64241A2"),
			[]token.Token{ethTokens["frax"], ethTokens["usdc"]},
			common.HexToAddress("0x3175Df0976dFA876431C2E9eE6Bc45b65d3473CC"),
		).AddMetaWithConfig(
			common.HexToAddress("0x06cb22615BA53E60D67Bf6C341a0fD5E718E1655"),
			[]token.Token{ethTokens["fei"], crv3},
			curve.V1Config{Gas: 250_000},
		).AddNg(
			common.HexToAddress("0xDB74dfDD3BB46bE8Ce6C33dC9D82777BCFc3dEd5"),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee"), 18), // weETH
		).AddNg(
			common.HexToAddress("0x425BfB93370F14fF525aDb6EaEAcfE1f4e3b5802"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x83F20F44975D03b1b09e64809B757c47f942BEeA"), 18), // sDAI
			ethTokens["usdm"],
		).AddNg(
			common.HexToAddress("0x6951bDC4734b9f7F3E1B74afeBC670c736A0EDB6"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x04C154b66CB340F3Ae24111CC767e0184Ed00Cc6"), 18), // pxETH
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // seETH
		).AddNg(
			common.HexToAddress("0x57064F49Ad7123C92560882a45518374ad982e85"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xf939E0A03FB07F59A73314E73794Be0E57ac1b4E"), 18), // crvUSD
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18), // sUSDe
		).AddMetaNg(
			common.HexToAddress("0xC83b79C07ECE44b8b99fFa0E235C00aDd9124f9E"), ethTokens["usdm"], crv3,
		).AddNg(
			common.HexToAddress("0xA5588F7cdf560811710A2D82D3C9c99769DB1Dcb"),
			ethTokens["frax"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6c3ea9036406852006290770BEdFcAbA0e23A0e8"), 6), // PYUSD
		).AddMetaNg(
			common.HexToAddress("0xef484de8C07B6e2d732A92B5F78e81B38f99f95E"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x865377367054516e17014CcdED1e7d814EDC9ce4"), 18), // DOLA
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA5588F7cdf560811710A2D82D3C9c99769DB1Dcb"), 18),
		).Add(
			common.HexToAddress("0x94b17476a93b3262d87b9a326965d1e91f9c13e7"),
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x856c4Efb76C1D1AE02e20CEB03A2A6a08b0b8dC3"), 18), // OETH
		).AddNg(
			common.HexToAddress("0x6683EAFe46cb9ed394F298e14B87ED680C17cEdD"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee"), 18), // weETH,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA1290d69c65A6Fe4DF752f95823fae25cB99e5A7"), 18), // rsETH
		).AddNg(
			common.HexToAddress("0x670a72e6D22b0956C0D2573288F82DCc5d6E3a61"),
			ethTokens["gho"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4c9EDD5852cd905f086C759E8383e09bff1E68B3"), 18), // USDe
		).AddNg(
			common.HexToAddress("0x1d08E7adC263CfC70b1BaBe6dC5Bb339c16Eec52"),
			usd0,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x35D8949372D46B7a3D5A56006AE77B215fc69bC0"), 18), // USD0++
		).AddNg(
			common.HexToAddress("0x14100f81e33C33Ecc7CDac70181Fb45B6E78569F"),
			usd0, ethTokens["usdc"],
		).Add(
			common.HexToAddress("0x4DEcE678ceceb27446b35C672dC7d61F30bAD69E"),
			ethTokens["usdc"], ethTokens["crvUsd"],
		).Add(
			common.HexToAddress("0x390f3595bca2df7d23783dfd126427cceb997bf4"),
			ethTokens["usdt"], ethTokens["crvUsd"],
		).AddNg(
			common.HexToAddress("0xd29f8980852c2c76fC3f6E96a7Aa06E0BedCC1B1"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0655977FEb2f289A4aB78af67BAB0d17aAb84367"), 18), // scrvUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497"), 18), // sUSDe
		).AddNg(
			common.HexToAddress("0x635ef0056a597d13863b73825cca297236578595"),
			ethTokens["gho"], ethTokens["crvUsd"],
		).AddNg(
			common.HexToAddress("0x0f2F4D68308dB60d36268a602EF273421A227021"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xF1376bceF0f78459C0Ed0ba5ddce976F1ddF51F4"), 18), //uniETH
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
		).AddNg(
			common.HexToAddress("0xa10d15538e09479186b4d3278ba5c979110dddb1"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD11c452fc99cF405034ee446803b6F6c1F6d5ED8"), 18), // TETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0"), 18), // wstETH
		).AddMetaWithConfig(
			common.HexToAddress("0xb30da2376f63de30b42dc055c93fa474f31330a5"),
			[]token.Token{token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBC6DA0FE9aD5f3b0d58160288917AA56653660E9"), 18), crvFrax},
			curve.V1Config{Gas: 230_000},
		).AddMetaWithConfig(
			common.HexToAddress("0x43b4fdfd4ff969587185cdb6f0bd875c5fc83f8c"),
			[]token.Token{token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xBC6DA0FE9aD5f3b0d58160288917AA56653660E9"), 18), crv3},
			curve.V1Config{Gas: 300_000},
		).AddNg(
			common.HexToAddress("0x8efd02a0a40545f32dba5d664cbbc1570d3fedf6"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0100546F2cD4C9D97f798fFC9755E47865FF7Ee6"), 18), // alETH
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
		).Add(
			common.HexToAddress("0xb657b895b265c38c53fff00166cf7f6a3c70587d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0100546F2cD4C9D97f798fFC9755E47865FF7Ee6"), 18), // alETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5E8422345238F34275888049021821E8E08CAa1f"), 18), // frxETH
		).AddNg(
			common.HexToAddress("0x74c204520c9e88aa3eb9d61788aba11be1e0193f"),
			usd0, fxUSD,
		).AddNg(
			common.HexToAddress("0x74345504eaea3d9408fc69ae7eb2d14095643c5b"),
			ethTokens["gho"], fxUSD,
		).AddNg(
			common.HexToAddress("0x5018be882dcce5e3f2f3b0913ae2096b9b3fb61f"),
			ethTokens["usdc"], fxUSD,
		).AddNg(
			common.HexToAddress("0x1ee81c56e42ec34039d993d12410d437ddea341e"),
			ethTokens["frax"], fxUSD,
		).AddNg(
			common.HexToAddress("0x541d4752d992046787d3a21be1daff8e816bb02e"),
			ethTokens["usdx"], // USDX
			token.NewPartialToken(chain.Eth, common.HexToAddress("0x7788A3538C5fc7F9c7C8A74EAC4c898fC8d87d92"), 18), // sUSDX
		).AddNg(
			common.HexToAddress("0x3f131bb401c5f322bce82e1f06fb25aca08d3f7e"),
			ethTokens["usdx"], // USDX
			ethTokens["usdt"],
		).Add(
			common.HexToAddress("0x4d9f9d15101eec665f77210cb999639f760f831e"),
			token.NewPartialToken(chain.Eth, common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // seETH
			ethTokens["frxETH"],
		).AddWithPoolToken(
			common.HexToAddress("0xa1f8a6807c402e4a15ef4eba36528a3fed24e577"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()),
				ethTokens["frxETH"]},
			constants.ZeroAddress,
		).Add(
			common.HexToAddress("0x9c3b46c0ceb5b9e304fcd6d88fc50f7dd24b31bc"),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			ethTokens["frxETH"],
		).AddMetaWithConfig(
			common.HexToAddress("0x87650D7bbfC3A9F10587d7778206671719d9910D"),
			[]token.Token{
				token.NewPartialToken(chain.Eth, common.HexToAddress("0x2A8e1E676Ec238d8A992307B495b45B3fEAa5e86"), 18), // ousd,
				crv3,
			},
			curve.V1Config{Gas: 340_000},
		).AddNg(
			common.HexToAddress("0xC2921134073151490193AC7369313c8e0b08e1E7"),
			ethTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xC139190F447e929f090Edeb554D95AbB8b18aC1C"), 18),
		).AddNg(
			common.HexToAddress("0x4628f13651eaD6793F8d838B34B8f8522Fb0cc52"),
			ethTokens["gho"],
			ethTokens["usr"],
		).AddNg(
			common.HexToAddress("0x3eE841F47947FEFbE510366E4bbb49e145484195"),
			ethTokens["usr"],
			ethTokens["usdc"],
		).AddNg(
			common.HexToAddress("0x38De22a3175708D45E7c7c64CD78479C8B56f76E"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x865377367054516e17014CcdED1e7d814EDC9ce4"), 18), // DOLA
			ethTokens["usr"],
		).AddNg(
			common.HexToAddress("0x42cf3B7e98a1BBc51ED6e5C09F5A93743E600889"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1202F5C7b4B9E47a1A484E8B270be34dbbC75055"), 18), // wstUSR
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4956b52aE2fF65D74CA2d61207523288e4528f96"), 18),
		).AddNg(
			common.HexToAddress("0x90455bd11Ce8a67C57d467e634Dc142b8e4105Aa"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaD55aebc9b8c03FC43cd9f62260391c13c23e7c0"), 18), // cUSDO
			ethTokens["usdc"],
		).AddMetaWithConfig(
			common.HexToAddress("0xc3b19502F8c02be75F3f77fd673503520DEB51dD"),
			[]token.Token{token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xab5eB14c09D416F0aC63661E57EDB7AEcDb9BEfA"), 18), crvFrax},
			curve.V1Config{Gas: 230_000},
		).AddNg(
			common.HexToAddress("0x4f493B7dE8aAC7d55F71853688b1F7C8F0243C85"),
			ethTokens["usdc"], ethTokens["usdt"],
		).AddNg(
			common.HexToAddress("0xc522A6606BBA746d7960404F22a3DB936B6F4F50"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x57aB1E0003F623289CD798B1824Be09a793e4Bec"), 18), // reUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0655977FEb2f289A4aB78af67BAB0d17aAb84367"), 18), // ScrvUSD
		).AddNg(
			common.HexToAddress("0xD001aE433f254283FeCE51d4ACcE8c53263aa186"),
			ethTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8292Bb45bf1Ee4d140127049757C2E0fF06317eD"), 18), // RLUSD
		).Add(
			common.HexToAddress("0x21E27a5E5513D6e65C4f830167390997aA84843a"),
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // stETH
		).AddNg(
			common.HexToAddress("0x00836Fe54625BE242BcFA286207795405ca4fD10"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xa3931d71877c0e7a3148cb7eb4463524fec27fbd"), 18), // SUSDS
			ethTokens["usdt"],
		).AddWithPoolToken(
			common.HexToAddress("0xDC24316b9AE028F1497c275EB9192a3Ea0f67022"),
			[]token.Token{
				token.EtherOnChain(ctx.ChainId()),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18), // stETH
			},
			common.HexToAddress("0x06325440D014e39736583c165C2963BA99fAf14E"),
		).AddNg(
			common.HexToAddress("0x5dc1BF6f1e983C0b21EfB003c105133736fA0743"),
			ethTokens["frax"], ethTokens["usde"],
		).AddMetaWithConfig(
			common.HexToAddress("0x5a6A4D54456819380173272A5E8E9B9904BdF41B"),
			[]token.Token{mim, crv3},
			curve.V1Config{Gas: 230_000},
		).AddWithConfig(
			common.HexToAddress("0xa4c567c662349BeC3D0fB94C4e7f85bA95E208e4"),
			[]token.Token{msETH, token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V1Config{Gas: 140_000},
		).AddWithConfig(
			common.HexToAddress("0x971add32Ea87f10bD192671630be3BE8A11b8623"),
			[]token.Token{crv, cvxCRV},
			curve.V1Config{Gas: 140_000},
		).AddNg(
			common.HexToAddress("0x167478921b907422F8E88B43C4Af2B8BEa278d3A"),
			sdai, susde,
		).AddNg(
			common.HexToAddress("0x383E6b4437b59fff47B619CBA855CA29342A8559"),
			pyusd, ethTokens["usdc"],
		).AddWithConfig(
			common.HexToAddress("0x390f3595bCa2Df7d23783dFd126427CCeb997BF4"),
			[]token.Token{ethTokens["usdt"], ethTokens["crvUsd"]},
			curve.V1Config{Gas: 140_000},
		).AddNg(
			common.HexToAddress("0xcE6431D21E3fb1036CE9973a3312368ED96F5CE7"),
			ethTokens["frax"], sdai,
		).AddWithConfig(
			common.HexToAddress("0xDeBF20617708857ebe4F679508E7b7863a8A8EeE"),
			[]token.Token{adai, ausdc, ausdt},
			curve.V1Config{Gas: 540_000, PoolToken: common.HexToAddress("0xFd2a8fA60Abd58Efe3EeE34dd494cD491dC14900")},
		).AddWithConfig(
			common.HexToAddress("0xB7ECB2AA52AA64a717180E030241bC75Cd946726"),
			[]token.Token{ethTokens["wbtc"], tbtc},
			curve.V1Config{Gas: 140_000},
		// ).AddWithConfig(
		// 	common.HexToAddress("0x59Ab5a5b5d617E478a2479B0cAD80DA7e2831492"),
		// 	[]token.Token{token.EtherOnChain(ctx.ChainId()), ethx},
		// 	curve.V1Config{Gas: 160_000},
		).AddNg(
			common.HexToAddress("0x02950460E2b9529D0E00284A5fA2d7bDF3fA4d72"),
			ethTokens["usde"], ethTokens["usdc"],
		).AddWithConfig(
			common.HexToAddress("0xCA0253A98D16e9C1e3614caFDA19318EE69772D0"),
			[]token.Token{crv, sdcrv},
			curve.V1Config{Gas: 130_000},
		).AddNg(
			common.HexToAddress("0xEEda34A377dD0ca676b9511EE1324974fA8d980D"),
			pufeth, ethTokens["wstETH"],
		).AddWithConfig(
			common.HexToAddress("0x69ACcb968B19a53790f43e57558F5E443A91aF22"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), yeth},
			curve.V1Config{Gas: 120_000},
		).AddWithConfig(
			common.HexToAddress("0x99f5aCc8EC2Da2BC0771c32814EFF52b712de1E5"),
			[]token.Token{crv, ycrv},
			curve.V1Config{Gas: 110_000},
		).AddWithConfig(
			common.HexToAddress("0x7fC77b5c7614E1533320Ea6DDc2Eb61fa00A9714"),
			[]token.Token{renbtc, ethTokens["wbtc"], sbtc},
			curve.V1Config{Gas: 140_000, PoolToken: common.HexToAddress("0x075b1bb99792c9E1041bA13afEf80C91a1e70fB3"), Balances0: true},
		).AddMetaWithConfig(
			common.HexToAddress("0x4f062658EaAF2C1ccf8C8e36D6824CDf41167956"),
			[]token.Token{gusd, crv3},
			curve.V1Config{Gas: 350_000, PoolToken: common.HexToAddress("0xD2967f45c4f384DEEa880F807Be904762a3DeA07")},
		).AddWithConfig(
			common.HexToAddress("0x93054188d876f558f4a66B2EF1d97d16eDf0895B"),
			[]token.Token{renbtc, ethTokens["wbtc"]},
			curve.V1Config{Gas: 140_000, PoolToken: common.HexToAddress("0x49849C98ae39Fff122806C06791Fa73784FB3675"), Balances0: true},
		).AddWithConfig(
			common.HexToAddress("0x1C5F80b6B68A9E1Ef25926EeE00b5255791b996B"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), peth},
			curve.V1Config{Gas: 140_000},
		).AddMetaWithConfig(
			common.HexToAddress("0xbcb91E689114B9Cc865AD7871845C95241Df4105"),
			[]token.Token{pwrd, crv3},
			curve.V1Config{Gas: 370_000, PoolToken: common.HexToAddress("0xbcb91E689114B9Cc865AD7871845C95241Df4105")},
		).AddWithConfig(
			common.HexToAddress("0xF9078Fb962A7D13F55d40d49C8AA6472aBD1A5a6"),
			[]token.Token{cvx, clevcvx},
			curve.V1Config{Gas: 130_000},
		).AddWithConfig(
			common.HexToAddress("0xBa3436Fd341F2C8A928452Db3C5A3670d1d5Cc73"),
			[]token.Token{ethTokens["ageur"], eurc},
			curve.V1Config{Gas: 140_000},
		).AddWithConfig(
			common.HexToAddress("0x6a9014FB802dCC5efE3b97Fd40aAa632585636D0"),
			[]token.Token{fxs, cvxfxs},
			curve.V1Config{Gas: 190_000},
		).AddMetaWithConfig(
			common.HexToAddress("0xC25099792E9349C7DD09759744ea681C7de2cb66"),
			[]token.Token{tBtc, crvRenWSBTC},
			curve.V1Config{Gas: 350_000, PoolToken: common.HexToAddress("0x64eda51d3Ad40D56b9dFc5554E06F94e1Dd786Fd")},
		).AddWithConfig(
			common.HexToAddress("0x2d600BbBcC3F1B6Cb9910A70BaB59eC9d5F81B9A"),
			[]token.Token{msETH, ethTokens["frxETH"]},
			curve.V1Config{Gas: 120_000},
		).AddMetaWithConfig(
			common.HexToAddress("0x5B3b5DF2BF2B6543f78e053bD91C4Bdd820929f1"),
			[]token.Token{usdm, crv3},
			curve.V1Config{Gas: 300_000},
		).AddWithConfig(
			common.HexToAddress("0x0CD6f267b2086bea681E922E19D40512511BE538"),
			[]token.Token{ethTokens["frax"], ethTokens["crvUsd"]},
			curve.V1Config{Gas: 130_000},
		// ).AddWithConfig(
		// 	common.HexToAddress("0xF9440930043eb3997fc70e1339dBb11F341de7A8"),
		// 	[]token.Token{token.EtherOnChain(ctx.ChainId()), reth},
		// 	curve.V1Config{Gas: 120_000},
		).AddWithConfig(
			common.HexToAddress("0x9D0464996170c6B9e75eED71c68B99dDEDf279e8"),
			[]token.Token{crv, cvxCRV},
			curve.V1Config{Gas: 110_000},
		).AddWithConfig(
			common.HexToAddress("0xF178C0b5Bb7e7aBF4e12A4838C7b7c5bA2C623c0"),
			[]token.Token{link, slink},
			curve.V1Config{Gas: 190_000, PoolToken: common.HexToAddress("0xcee60cFa923170e4f8204AE08B4fA6A3F5656F3a")},
		).AddNg(
			common.HexToAddress("0xF55B0f6F2Da5ffDDb104b58a60F2862745960442"),
			ethTokens["usde"], ethTokens["crvUsd"],
		).AddWithConfig(
			common.HexToAddress("0x1c899dED01954d0959E034b62a728e7fEbE593b0"),
			[]token.Token{stlink, link},
			curve.V1Config{Gas: 130_000},
		).AddMetaWithConfig(
			common.HexToAddress("0x8474DdbE98F5aA3179B3B3F5942D724aFcdec9f6"),
			[]token.Token{musd, crv3},
			curve.V1Config{Gas: 300_000, PoolToken: common.HexToAddress("0x1AEf73d49Dedc4b1778d0706583995958Dc862e6")},
		).AddNg(
			common.HexToAddress("0x39F5b252dE249790fAEd0C2F05aBead56D2088e1"),
			token.EtherOnChain(ctx.ChainId()).Wrapped(), pufeth,
		).AddWithConfig(
			common.HexToAddress("0xb9446c4Ef5EBE66268dA6700D26f96273DE3d571"),
			[]token.Token{ethTokens["ageur"], eurt, eurs},
			curve.V1Config{Gas: 180_000},
		).AddWithConfig(
			common.HexToAddress("0x0Ce6a5fF5217e38315f87032CF90686C96627CAA"),
			[]token.Token{eurs, seur},
			curve.V1Config{Gas: 210_000, PoolToken: common.HexToAddress("0x194eBd173F6cDacE046C53eACcE9B953F28411d1")},
		// ).AddWithConfig(
		// 	common.HexToAddress("0xA2B47E3D5c44877cca798226B7B8118F9BFb7A56"),
		// 	[]token.Token{cdai, cusdc},
		// 	curve.V1Config{Gas: 380_000, PoolToken: common.HexToAddress("0x845838DF265Dcd2c412A1Dc9e959c7d08537f8a2"), Balances0: true},
		// ).AddMetaWithConfig(
		// 	common.HexToAddress("0x892D701d94a43bDBCB5eA28891DaCA2Fa22A690b"),
		// 	[]token.Token{stbt, crv3},
		// 	curve.V1Config{Gas: 270_000},
		).AddWithConfig(
			common.HexToAddress("0xF36a4BA50C603204c3FC6d2dA8b78A7b69CBC67d"),
			[]token.Token{ethTokens["usde"], ethTokens["dai"]},
			curve.V1Config{Gas: 160_000},
		).AddWithConfig(
			common.HexToAddress("0x447Ddd4960d9fdBF6af9a790560d0AF76795CB08"),
			[]token.Token{ethTokens["rETH"], ethTokens["wstETH"]},
			curve.V1Config{Gas: 130_000},
		).AddMetaWithConfig(
			common.HexToAddress("0xAEda92e6A3B1028edc139A4ae56Ec881f3064D4F"),
			[]token.Token{eusd, crvFrax},
			curve.V1Config{Gas: 200_000},
		).AddNg(
			common.HexToAddress("0xeAC874aeD7761460dD4c89778Ba6db7d320911a8"),
			eeth, token.EtherOnChain(ctx.ChainId()).Wrapped(),
		// ).AddWithConfig(
		// 	common.HexToAddress("0xA96A65c051bF88B4095Ee1f2451C2A9d43F53Ae2"),
		// 	[]token.Token{token.EtherOnChain(ctx.ChainId()), ankreth},
		// 	curve.V1Config{Gas: 100_000, PoolToken: common.HexToAddress("0xaA17A236F2bAdc98DDc0Cf999AbB47D47Fc0A6Cf")},
		).AddWithConfig(
			common.HexToAddress("0x828b154032950C8ff7CF8085D841723Db2696056"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), ethTokens["stETH"]},
			curve.V1Config{Gas: 170_000},
		).AddWithConfig(
			common.HexToAddress("0x8272E1A3dBef607C04AA6e5BD3a1A134c8ac063B"),
			[]token.Token{dola, ethTokens["crvUsd"]},
			curve.V1Config{Gas: 110_000},
		).AddNg(
			common.HexToAddress("0x0d381fc68487365e90c32c90323352b325e21d23"),
			aznd, ethTokens["usdc"],
		).AddNg(
			common.HexToAddress("0x3ac306d9c5dcbe13bf289a2224d0111643726633"),
			mubond, ethTokens["usdc"],
		).AddNg(
			common.HexToAddress("0x1F03A016c47eFE9A43E367b694FC67277c21736C"),
			loaznd, aznd,
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2,
			common.HexToAddress("0xF18056Bbd320E96A48e3Fbf8bC061322531aac99"),
		).Add(
			common.HexToAddress("0xD51a44d3FaE010294C616388b506AcdA1bfAAE46"),
			[]token.Token{ethTokens["usdt"], ethTokens["wbtc"], token.EtherOnChain(ctx.ChainId())},
		).Add(
			common.HexToAddress("0x3211C6cBeF1429da3D0d58494938299C92Ad5860"),
			[]token.Token{ethTokens["stg"], ethTokens["usdc"]},
		).AddMeta(
			common.HexToAddress("0x867fe27FC2462cff8890B54DfD64E6d42a9D1aC8"),
			[]token.Token{ethTokens["stg"], token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3175Df0976dFA876431C2E9eE6Bc45b65d3473CC"), 18)},
		).AddMeta(
			common.HexToAddress("0x4149d1038575ce235e03e03b39487a80fd709d31"),
			[]token.Token{token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdBdb4d16EdA451D0503b854CF79D55697F90c8DF"), 18), crvFrax},
		).AddWithConfig(
			common.HexToAddress("0x4ebdf703948ddcea3b11f675b4d1fba9d2414a14"),
			[]token.Token{
				ethTokens["crvUsd"],
				token.EtherOnChain(ctx.ChainId()),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD533a949740bb3306d119CC777fa900bA034cd52"), 18), //crv
			},
			curve.V2Config{Gas: 270_000, PoolToken: common.HexToAddress("0x4ebdf703948ddcea3b11f675b4d1fba9d2414a14")},
		).AddWithConfig(
			common.HexToAddress("0xC907ba505C2E1cbc4658c395d4a2c7E6d2c32656"),
			[]token.Token{
				ethTokens["usr"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4956b52aE2fF65D74CA2d61207523288e4528f96"), 18), // RLP
			},
			curve.V2Config{
				Gas:       270_000,
				PoolToken: common.HexToAddress("0xC907ba505C2E1cbc4658c395d4a2c7E6d2c32656"),
				Constants: &curve.V2ConstantsConfig{
					MaxA:     new(big.Int).Mul(big.NewInt(4), constants.BigPows[9]),
					MaxGamma: new(big.Int).Mul(big.NewInt(199), constants.BigPows[15]),
				},
			},
		).AddWithConfig(
			common.HexToAddress("0xf5f5B97624542D72A9E06f04804Bf81baA15e2B4"),
			[]token.Token{ethTokens["usdt"], ethTokens["wbtc"], token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 220_000, PoolToken: common.HexToAddress("0xf5f5B97624542D72A9E06f04804Bf81baA15e2B4")},
		).AddWithConfig(
			common.HexToAddress("0x7F86Bf177Dd4F3494b841a37e810A34dD56c829B"),
			[]token.Token{ethTokens["usdc"], ethTokens["wbtc"], token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 220_000, PoolToken: common.HexToAddress("0x7F86Bf177Dd4F3494b841a37e810A34dD56c829B")},
		).AddWithConfig(
			common.HexToAddress("0x7fb53345f1B21aB5d9510ADB38F7d3590BE6364b"),
			[]token.Token{ethp, token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 210_000, PoolToken: common.HexToAddress("0xe8a5677171c87fCB65b76957f2852515B404C7b1")},
		).AddWithConfig(
			common.HexToAddress("0xB576491F1E6e5E62f1d8F26062Ee822B40B0E0d4"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), cvx},
			curve.V2Config{Gas: 280_000, PoolToken: common.HexToAddress("0x3A283D9c08E8b55966afb64C515f5143cf907611")},
		).AddWithConfig(
			common.HexToAddress("0x2889302a794dA87fBF1D6Db415C1492194663D13"),
			[]token.Token{ethTokens["crvUsd"], tbtc, ethTokens["wstETH"]},
			curve.V2Config{Gas: 240_000, PoolToken: common.HexToAddress("0x2889302a794dA87fBF1D6Db415C1492194663D13")},
		).AddWithConfig(
			common.HexToAddress("0xDB6925eA42897ca786a045B252D95aA7370f44b4"),
			[]token.Token{ethp, eusd, rsr},
			curve.V2Config{Gas: 190_000, PoolToken: common.HexToAddress("0xDB6925eA42897ca786a045B252D95aA7370f44b4")},
		).AddWithConfig(
			common.HexToAddress("0x98a7F18d4E56Cfe84E3D081B40001B3d5bD3eB8B"),
			[]token.Token{ethTokens["usdc"], eurs},
			curve.V2Config{Gas: 330_000, PoolToken: common.HexToAddress("0x3D229E1B4faab62F621eF2F6A610961f7BD7b23B")},
		).AddWithConfig(
			common.HexToAddress("0xC15F285679a1Ef2d25F53D4CbD0265E1D02F2A92"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), fxn},
			curve.V2Config{Gas: 300_000, PoolToken: common.HexToAddress("0xE06A65e09Ae18096B99770A809BA175FA05960e2")},
		).AddWithConfig(
			common.HexToAddress("0x47D5E1679Fe5f0D9f0A657c6715924e33Ce05093"),
			[]token.Token{ethTokens["frxETH"], cvx},
			curve.V2Config{Gas: 250_000, PoolToken: common.HexToAddress("0x6e52cCe4EaFDf77091dD1c82183b2D97b776b397")},
		).AddWithConfig(
			common.HexToAddress("0x0E9B5B092caD6F1c5E6bc7f89Ffe1abb5c95F1C2"),
			[]token.Token{gear, token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 230_000, PoolToken: common.HexToAddress("0x5Be6C45e2d074fAa20700C49aDA3E88a1cc0025d")},
		).AddWithConfig(
			common.HexToAddress("0xC26b89A667578ec7b3f11b2F98d6Fd15C07C54ba"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), yfi},
			curve.V2Config{Gas: 320_000, PoolToken: common.HexToAddress("0x29059568bB40344487d62f7450E78b8E6C74e0e5")},
		).AddWithConfig(
			common.HexToAddress("0x5ac4fceE123dcaDfAe22bc814c4Cc72b96c93F38"),
			[]token.Token{ecfx, token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 280_000, PoolToken: common.HexToAddress("0x8C88538688aca3b733aD08b12BEe4574c0C00907")},
		).AddWithConfig(
			common.HexToAddress("0xBDFAe7D2cF2E69E27b75a5287ECD3808F62B5a76"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), ald},
			curve.V2Config{Gas: 290_000, PoolToken: common.HexToAddress("0x6663b6D50992ef4fc0380199397c87C2f5256075")},
		).AddWithConfig(
			common.HexToAddress("0xC7DE47b9Ca2Fc753D6a2F167D8b3e19c6D18b19a"),
			[]token.Token{dola, dbr, inv},
			curve.V2Config{Gas: 190_000, PoolToken: common.HexToAddress("0xC7DE47b9Ca2Fc753D6a2F167D8b3e19c6D18b19a")},
		).AddWithConfig(
			common.HexToAddress("0x752eBeb79963cf0732E9c0fec72a49FD1DEfAEAC"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), t},
			curve.V2Config{Gas: 300_000, PoolToken: common.HexToAddress("0xCb08717451aaE9EF950a2524E33B6DCaBA60147B")},
		).AddWithConfig(
			common.HexToAddress("0xf861483fa7E511fbc37487D91B6FAa803aF5d37c"),
			[]token.Token{ethTokens["frax"], fpi},
			curve.V2Config{Gas: 360_000, PoolToken: common.HexToAddress("0x4704aB1fb693ce163F7c9D3A31b3FF4eaF797714")},
		).AddWithConfig(
			common.HexToAddress("0x2570f1bD5D2735314FC102eb12Fc1aFe9e6E7193"),
			[]token.Token{ethTokens["wstETH"], ethTokens["rETH"], sfrxeth},
			curve.V2Config{Gas: 200_000, PoolToken: common.HexToAddress("0x2570f1bD5D2735314FC102eb12Fc1aFe9e6E7193")},
		).AddWithConfig(
			common.HexToAddress("0x9409280DC1e6D33AB7A8C6EC03e5763FB61772B5"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), ldo},
			curve.V2Config{Gas: 420_000, PoolToken: common.HexToAddress("0xb79565c01b7Ae53618d9B847b9443aAf4f9011e7")},
		).AddWithConfig(
			common.HexToAddress("0x21410232B484136404911780bC32756D5d1a9Fa9"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), kp3r},
			curve.V2Config{Gas: 300_000, PoolToken: common.HexToAddress("0x4647B6D835f3B393C7A955df51EEfcf0db961606")},
		).AddWithConfig(
			common.HexToAddress("0x053D5be7C653325B58D88B942fB2454f8Ffd8673"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), xeth},
			curve.V2Config{Gas: 340_000, PoolToken: common.HexToAddress("0x16eAd9a10b1A77007E6E329B076aD1Fe97a6F7C0")},
		).AddMetaWithConfig(
			common.HexToAddress("0xFc1e8bf3E81383Ef07Be24c3FD146745719DE48D"),
			[]token.Token{ohm, crvFrax},
			curve.V2Config{Gas: 500_000, PoolToken: common.HexToAddress("0x5271045F7B73c17825A7A7aee6917eE46b0B7520")},
		).AddWithConfig(
			common.HexToAddress("0x5FAE7E604FC3e24fd43A72867ceBaC94c65b404A"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), cbeth},
			curve.V2Config{Gas: 240_000, PoolToken: common.HexToAddress("0x5b6C539b224014A09B3388e51CaAA8e354c959C8")},
		).AddWithConfig(
			common.HexToAddress("0xf2f12B364F614925aB8E2C8BFc606edB9282Ba09"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), ctr},
			curve.V2Config{Gas: 260_000, PoolToken: common.HexToAddress("0x3f0e7916681452D23Cd36B1281457DA721F2E5dF")},
		).AddWithConfig(
			common.HexToAddress("0xd658A338613198204DCa1143Ac3F01A722b5d94A"),
			[]token.Token{fxs, cvxfxs},
			curve.V2Config{Gas: 450_000, PoolToken: common.HexToAddress("0xF3A43307DcAFa93275993862Aae628fCB50dC768")},
		).AddWithConfig(
			common.HexToAddress("0xe0e970a99bc4F53804D8145beBBc7eBc9422Ba7F"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()).Wrapped(), toke},
			curve.V2Config{Gas: 350_000, PoolToken: common.HexToAddress("0x7ea4aD8C803653498bF6AC1D2dEbc04DCe8Fd2aD")},
		),
	)

	// PancakeStableSwap
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.PancakeStableSwapEth,
			common.HexToAddress("0xbabe61887f1de2713c6f97e567623453d3c79f67"),
		).AddWithPoolToken(
			common.HexToAddress("0x95A3832889B2c3455077991b834efA2d4fA3A945"),
			[]token.Token{ethTokens["wbtc"], mbtc},
			common.HexToAddress("0xaB9dEBAED21270832cCdf54a7461A8E4B133B57A"),
		),
	)
}
