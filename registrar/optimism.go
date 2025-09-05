package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/rfq/clipper"
	"backend.v3/protocol/rfq/hashflow"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/sushi"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wombat"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var opTokens = map[string]token.Token{
	"usdc.e": token.NewPartialToken(chain.Optimism, common.HexToAddress("0x7F5c764cBc14f9669B88837ca1490cCa17c31607"), 6),
	"usdc":   token.NewPartialToken(chain.Optimism, common.HexToAddress("0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85"), 6),
	"usdt":   token.NewPartialToken(chain.Optimism, common.HexToAddress("0x94b008aA00579c1307B0EF2c499aD98a8ce58e58"), 6),
	"dai":    token.NewPartialToken(chain.Optimism, common.HexToAddress("0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1"), 18),
	"wbtc":   token.NewPartialToken(chain.Optimism, common.HexToAddress("0x68f180fcCe6836688e9084f035309E29Bf0A2095"), 8),
}

func registerOptimismFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethOp, nil))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Op,
			common.HexToAddress("0x1F98431c8aD98523631AE4a59f267346ea31F984"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x9BA0B9c177846e6E447a5293C0f687E18df9dA08"),
			},
		),
	)

	// ZipSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ZipSwap,
		common.HexToAddress("0x8BCeDD62DD46F1A76F8A1633d4f5B76e0CDa521E"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// // ClipperRfq
	// ctx.MustRegisterFactory(
	// 	clipper.NewClipperRfqProtocolFactory(
	// 		ctx,
	// 		name.ClipperRfqOp,
	// 		common.HexToAddress("0x5130f6cE257B8F9bF7fac0A0b519Bd588120ed40"),
	// 		"https://api.clipper.exchange",
	// 	),
	// )
	ctx.MustRegisterFactory(
		clipper.NewClipperRfqV2ProtocolFactory(
			ctx,
			name.ClipperRfqOp,
			common.HexToAddress("0x5a6A62EC6478e4Ee7397Ecd0710B876307Be6a12"),
			"https://blade-api.sushi.com",
		),
	)

	// Velodrome
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Velodrome,
			common.HexToAddress("0x25CbdDb98b35ab1FF77413456B31EC81A6B6B746"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x25CbdDb98b35ab1FF77413456B31EC81A6B6B746"), solidly.FeeFactoryAbi)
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
			common.HexToAddress("0xf2438EDF9d5dB2DBC6866EF01c9Eb7ca1ca8ad13"),
		),
	)
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.VelodromeV2,
			common.HexToAddress("0xF1046053aa5682b4F9a81b5481394DA16BE5FF5a"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xF1046053aa5682b4F9a81b5481394DA16BE5FF5a"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// BeethovenX
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BeethovenXOp,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("FsmdxmvBJLGjUQPxKMRtcWKzuCNpomKuMTbSbtRtggZ7"),
		nil,
	))

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Op,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x96329d66074EB8386Ae8bFD6698B2E3FDA87e15E"),
	))

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Op,
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			3,
		),
	)

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightOp,
			common.HexToAddress("0xe80772Eaf6e2E18B651F160Bc9158b2A5caFCA65"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85"), 6),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x73cb180bf0521828d8849bc8CF2B920918e23032"), 6), // USD+
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightOp,
			common.HexToAddress("0x7C7938B6a1eF49470aa53Da53bE9A0baa8CE0b10"),
			opTokens["dai"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x970D50d09F3a656b43E11B0D45241a84e3a6e011"), 18), // DAI+
		),
	)

	// HashflowV3
	ctx.MustRegisterFactory(hashflow.NewHashflowV3ProtocolFactory(
		ctx,
		name.HashflowV3Op,
		common.HexToAddress("0xCa310B1B942A30Ff4b40a5E1b69AB4607eC79Bc1"),
		"https://api.hashflow.com",
		"f1c17c5d-5b40-412d-9b08-1091df8658fe",
	))

	// SushiTrident
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiTridentOp,
		common.HexToAddress("0x93395129bd3fcf49d95730D3C2737c17990fF328"),
		common.HexToAddress("0xCaAbdD9Cf4b61813D4a52f980d6BC1B713FE66F5"),
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		false,
	))
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiStableOp,
		common.HexToAddress("0x827179dD56d07A7eeA32e3873493835da2866976"),
		common.HexToAddress("0xCaAbdD9Cf4b61813D4a52f980d6BC1B713FE66F5"),
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		true,
	))

	// Synapse
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.SynapseOp,
			common.HexToAddress("0xA67b7147DcE20D6F25Fd9ABfBCB1c3cA74E11f0B"), // SwapDeployer
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0xF44938b0125A6662f9536281aD2CD6c499F22004"),
			common.HexToAddress("0x2c6d91accC5Aa38c84653F28A80AEC69325BDd12"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x67C10C397dD0Ba417329543c1a40eb48AAa7cd00"), 18), // nUSD
			opTokens["usdc.e"],
		),
	)

	// VelodromeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.VelodromeV3,
			common.HexToAddress("0x548118C7E0B865C2CfA94D15EC86B666468ac758"),
			[]uint64{1, 50, 100, 200, 2000}, // VelodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3,
				StateMulticall: common.HexToAddress("0xE07f9293ADe766Bffdf5e8548aD50425D49D5b25"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0x548118C7E0B865C2CfA94D15EC86B666468ac758"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.VelodromeV3New,
			common.HexToAddress("0xCc0bDDB707055e04e497aB22a59c2aF4391cd12F"),
			[]uint64{1, 50, 100, 200, 2000}, // VelodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3New,
				StateMulticall: common.HexToAddress("0xE07f9293ADe766Bffdf5e8548aD50425D49D5b25"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0xCc0bDDB707055e04e497aB22a59c2aF4391cd12F"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// Wombat
	ctx.MustRegisterFactory(
		wombat.NewWombatProtocolFactory(
			ctx,
			name.WombatOp,
			common.HexToAddress("0xcB3Bb767104e0b3235520fafB182e005D7efD045"),
			common.HexToAddress("0xb5D99A61a5d34E3EDfEea052483f49F7a922e248"),
		).Add(
			common.HexToAddress("0x50a39b94b1dc8472faa08c36a3ef5b0a01c5bd10"),
			opTokens["usdt"], opTokens["usdc"], opTokens["usdc.e"],
		// ).Add(
		// 	common.HexToAddress("0x6bb82a9b0b9b9716b885baeefdbe47b685a0f919"),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2E3D870790dC77A83DD1d18184Acc7439A53f475"), 18),
		// 	opTokens["usdc"],
		// ).Add(
		// 	common.HexToAddress("0x1a023186eF2994249120CC7fAEdBEA07F40C6fbd"),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x323665443CEf804A3b5206103304BD4872EA4253"), 6),
		// 	opTokens["usdt"],
		// ).Add(
		// 	common.HexToAddress("0x489818F2eeAef737105887710F7C5b9323Ad3d01"),
		// 	opTokens["usdc.e"],
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8aE125E8653821E851F12A49F7765db9a9ce7384"), 18),
		// ).AddDynamic(
		// 	common.HexToAddress("0xB86BA65b75D34402bf377cF83b184554a18Fcafa"),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6806411765Af15Bddd26f8f544A34cC40cb9838B"), 18),
		// 	token.EtherOnChain(ctx.ChainId()).Wrapped(),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x484c2D6e3cDd945a8B2DF735e079178C1036578c"), 18),
		),
	)

	// SolidlyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SolidlyV3Op,
			common.HexToAddress("0x70Fe4a44EA505cFa3A57b95cF2862D4fd5F0f687"),
			[]uint64{1, 10, 50, 100},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.NoVariant,
				StateMulticall: common.HexToAddress("0x18bE885cB78ceC6D3F8F1A5770c671bc80C40411"),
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

	// WUSDM
	ctx.MustRegisterFactory(
		staking.NewUsdmWrapperFactory(
			ctx,
			name.WusdmOp,
			token.NewPartialToken(chain.Optimism, common.HexToAddress("0x59d9356e565ab3a36dd77763fc0d87feaf85508c"), 18), // USDM
			token.NewPartialToken(chain.Optimism, common.HexToAddress("0x57F5E098CaD7A3D1Eed53991D4d66C45C9AF7812"), 18), // WUSDM
		),
	)

	// sUSD
	ctx.MustRegisterFactory(
		staking.NewSUSDProtocolFactory(
			ctx,
			name.Synthetix,
			common.HexToAddress("0x80a22ef7745ea562ffd2599e41adf1e28b57aa1f"),
			common.HexToAddress("0xe8c41be1a167314abaf2423b72bf8da826943ffd"),
			common.HexToAddress("0x913bd76f7e1572cc8278cef2d6b06e2140ca9ce2"),
			token.NewPartialToken(chain.Optimism, common.HexToAddress("0xB9a2ADcC9674C9569A7beEA2a34640F398CB015f"), 18), // USDC18
			token.NewPartialToken(chain.Optimism, common.HexToAddress("0x8c6f28f2f1a3c87f0f938b96d27520d9751ec8d9"), 18), // sUSD
		),
	)

	// Aave stata
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataOp,
			common.HexToAddress("0x22D76094730fA377184100EFB8CEfC673B89B372"),
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			1,
		),
	)
	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataV2Op,
			common.HexToAddress("0x170d6D6FCAbF0Ba3932a03d5f470c16c39c18e39"),
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			2,
		),
	)

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactory(
		ctx,
		name.UniswapV4Op,
		common.HexToAddress("0x9a13F98Cb987694C9F086b1F5eB990EeA8264Ec3"),
		common.HexToAddress("0xc18a3169788F4F75A170290584ECA6395C75Ecdb"),
		common.HexToAddress("0x851116D9223fabED8E56C0E6b8Ad0c31d98B3507"),
		config.TheGraphUrl("6RBtsmGUYfeLeZsYyxyKSUiaA6WpuC69shMEQ1Cfuj9u"),
		nil,
	))

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableOp,
		balancer.PoolTypeStable,
		common.HexToAddress("0x268e2ee1413d768b6e2dc3f5a4ddc9ae03d9af42"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xad89051bed8d96f045e8912ae1672c6c0bf8a85e"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedOp,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x0f08eef2c785aa5e7539684af04755dec1347b7c"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xad89051bed8d96f045e8912ae1672c6c0bf8a85e"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableOp,
		common.HexToAddress("0x3beb058de1a25dd24223fd9e1796df8589429ace"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xad89051bed8d96f045e8912ae1672c6c0bf8a85e"),
		common.HexToAddress("0xF39CA6ede9BF7820a952b52f3c94af526bAB9015"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroEOp,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0x22625eedd92c81a219a83e1dc48f88d54786b017"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xad89051bed8d96f045e8912ae1672c6c0bf8a85e"),
	))

	// Bebop
	// ctx.MustRegisterFactory(bebop.NewBebopRfqProtocolFactory(
	// 	ctx,
	// 	name.BebopOp,
	// 	common.HexToAddress("0xbbbbbBB520d69a9775E85b458C58c648259FAD5F"),
	// 	"https://api.bebop.xyz",
	// 	"wss://api.bebop.xyz",
	// 	"5cb73c60-9285-4550-bdd2-e4edde746df9",
	// 	"b2379a5f-107e-46f5-bcc2-6483d80a1000",
	// ))

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleOp,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// Omni
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.OmniOp,
		common.HexToAddress("0x7d9D51267f7e9e6b46a48E0A75c0086F46777087"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))
	// OmniV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OmniV3Op,
			common.HexToAddress("0xd6Ab0566e7E60B67c50AC73ddFf4e3DdcB829EC2"),
			append(uniswap.DefaultV3Fees, 50, 80),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Omni,
				StateMulticall:      common.HexToAddress("0x353A61498f1Cf09c0950968260A724d619e1039a"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	registerOpCurves(ctx)
	registerOpGambits(ctx)
}

func registerOpCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Optimism)

	crv3 := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1337BedC9D22ecbe766dF105c9623922A27963EC"), 18)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveOp,
			common.HexToAddress("0x2db0E83599a91b508Ac268a6197b8B14F5e72840"),
		).Add(
			common.HexToAddress("0x1337BedC9D22ecbe766dF105c9623922A27963EC"),
			opTokens["dai"], opTokens["usdc.e"], opTokens["usdt"],
		).AddMeta(
			common.HexToAddress("0x061b87122Ed14b9526A813209C8a59a633257bAb"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8c6f28f2F1A3C87F0f938b96d27520d9751ec8d9"), 18), // sUSD
			crv3,
		).AddMeta(
			common.HexToAddress("0x810d1aaa4cd8f21c23bb648f2dfb9dc232a01f09"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB153FB3d196A8eB25522705560ac152eeEc57901"), 18), // MIM
			crv3,
		).AddMeta(
			common.HexToAddress("0x6645237fb81fe7227AA2Fa2A244D23A5AC0DA1cd"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdFA46478F9e5EA86d57387849598dbFB2e964b02"), 18), // MAI
			crv3,
		).Add(
			common.HexToAddress("0x7Bc5728BC2b59B45a58d9A576E2Ffc5f0505B35E"),
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE405de8F52ba7559f9df3C368500B6E6ae6Cee49"), 18), // sETH
		).Add(
			common.HexToAddress("0x9f2fe3500b1a7e285fdc337acace94c480e00130"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x298B9B95708152ff6968aafd889c6586e9169f1D"), 18), // sBTC
			opTokens["wbtc"],
		),
	)
}

func registerOpGambits(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Optimism)

	// Opx
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Opx,
		common.HexToAddress("0xb94C36A74c8504Dea839C119aeaF2e615364253F"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		opTokens["dai"],
		opTokens["usdc.e"],
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4200000000000000000000000000000000000042"), 18), // OP
		opTokens["usdt"],
		opTokens["wbtc"],
	))

	// Mummy
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.MummyOp,
		common.HexToAddress("0xA6D7D0e650aa40FFa42d845A354c12c2bc0aB15f"),
		gambit.V1VariantDefault,
		opTokens["wbtc"],
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		opTokens["usdc.e"],
		opTokens["usdt"],
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x350a791Bfc2C21F9Ed5d10980Dad2e2638ffa7f6"), 18), // LINK
		opTokens["dai"],
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4200000000000000000000000000000000000042"), 18), // OP
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8700dAec35aF8Ff88c16BdF0418774CB3D7599B4"), 18), // SNX
	))
}
