package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/angle"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/clober"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/elfomo"
	"backend.v3/protocol/fluid"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/hypeduel"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/psm"
	"backend.v3/protocol/rfq/bebop"
	"backend.v3/protocol/rfq/clipper"
	"backend.v3/protocol/rfq/dexalot"
	"backend.v3/protocol/rfq/swaap"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/stabull"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/tessera"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/hooks"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var baseTokens = map[string]token.Token{
	"usdbc":   token.NewPartialToken(chain.Base, common.HexToAddress("0xd9aAEc86B65D86f6A7B5B1b0c42FFA531710b6CA"), 6),
	"usdc":    token.NewPartialToken(chain.Base, common.HexToAddress("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"), 6),
	"axlusdc": token.NewPartialToken(chain.Base, common.HexToAddress("0xEB466342C4d449BC9f53A865D5Cb90586f405215"), 6),
	"dai":     token.NewPartialToken(chain.Base, common.HexToAddress("0x50c5725949A6F0c72E6C4a641F24049A917DB0Cb"), 18),
	"cbeth":   token.NewPartialToken(chain.Base, common.HexToAddress("0x2Ae3F1Ec7F1F5012CFEab0185bfc7aa3cf0DEc22"), 18),
}

func registerBaseFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethBase, nil))

	// BaseSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.BaseSwap,
		common.HexToAddress("0xFDa619b6d20975be80A10332cD39b9a4b0FAa8BB"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3Base,
			common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
			},
		),
	)

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Base,
			common.HexToAddress("0x33128a8fC17869897dcE68Ed026d694621f6FDfD"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
			},
		),
	)

	// Maverick
	ctx.MustRegisterFactory(
		maverick.NewMaverickV1ProtocolFactory(
			ctx,
			name.MaverickV1Base,
			common.HexToAddress("0xB2855783a346735e4AAe0c1eb894DEf861Fa9b45"),
			common.HexToAddress("0x6E230D0e457Ea2398FB3A22FB7f9B7F68F06a14d"),
			config.TheGraphUrl("CSxkHjxpG1TxTBQMn55uG1DWpdD4Lsix4RNX4RTLvK4T"),
		),
	)

	// AlienBase
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.AlienBase,
		common.HexToAddress("0x3E84D913803b02A4a7f027165E8cA42C14C0FdE7"),
		&uniswap.Fee{Numerator: 16, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SwapBased
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SwapBased,
		common.HexToAddress("0x04C9f118d21e8B767D2e50C946f0cC9F6C367300"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SwapBasedV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SwapBasedV3,
		common.HexToAddress("0xC207628E5e2b59E9C690071e68c7C1c4193b0252"),
		algebra.Config{
			Variant:        variant.SwapBasedV3,
			StateMulticall: common.HexToAddress("0x1Dd8FA2D9965A0B99F15c1Dfc1a54a0296C33fE4"),
			FlatTicks:      true,
		},
	))

	// SynthSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SynthSwap,
		common.HexToAddress("0x4bd16d59A5E1E0DB903F724aa9d721a31d7D720D"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SynthSwapV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SynthSwapV3,
		common.HexToAddress("0xa37359E63D1aa44C0ACb2a4605D3B45785C97eE3"),
		algebra.Config{
			Variant:        variant.SynthSwapV3,
			StateMulticall: common.HexToAddress("0x1Dd8FA2D9965A0B99F15c1Dfc1a54a0296C33fE4"),
			FlatTicks:      true,
		},
	))

	// Aerodrome
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Aerodrome,
			common.HexToAddress("0x420DD381b31aEf6683db6B902084cB0FFECe40Da"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x420DD381b31aEf6683db6B902084cB0FFECe40Da"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{new(big.Int).Set(result[0].(*big.Int))}, constants.BigPows[4]
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// SmarDex
	ctx.MustRegisterFactory(uniswap.NewSmarProtocolFactory(
		ctx,
		name.SmarDexBase,
		common.HexToAddress("0xdd4536dD9636564D891c919416880a3e250f975A"),
		common.HexToAddress("0x5C622Dcc96b6D96ac6c154f99CF081815094CBC9"),
	))

	// Velocimeter
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Velocimeter,
			common.HexToAddress("0xe21Aac7F113Bd5DC2389e4d8a8db854a87fD6951"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xe21Aac7F113Bd5DC2389e4d8a8db854a87fD6951"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee0", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{new(big.Int).Set(result[0].(*big.Int))}, constants.BigPows[4]
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2Base,
		common.HexToAddress("0x02a84c1b3BBD7401a5f7fa98a384EBC70bB5749E"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3Base,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// DackieV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DackieV2,
		common.HexToAddress("0x591f122D1df761E616c13d265006fcbf4c6d6551"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// DackieV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.DackieV3,
			common.HexToAddress("0x3D237AC6D2f425D2E890Cc99198818cc1FA48870"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.DackieV3,
				StateMulticall:      common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		).Disable(
			common.HexToAddress("0xfDAd0872bed539b943d5704be24A35A322B940D9"),
		),
	)

	// RocketSwap
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.RocketSwap,
	// 	common.HexToAddress("0x1B8128c3A1B7D20053D10763ff02466ca7FF99FC"),
	// 	&uniswap.Fee{Numerator: 3, Denominator: 1000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Base,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0xC4E9B633685461E7B7A807D12a246C81f96F31B8"),
	))

	// Equalizer
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactoryWithVariant(
			ctx,
			name.EqualizerBase,
			common.HexToAddress("0xed8db60acc29e14bc867a497d94ca6e3ceb5ec04"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xed8db60acc29e14bc867a497d94ca6e3ceb5ec04"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getRealFee", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, constants.BigPows[18]
				},
			},
			solidly.SolidlyFactoryAbi,
			solidly.VariantEqualizer,
		),
	)

	// MoonBase
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MoonBase,
		common.HexToAddress("0xe396465A85deDB00FA8774162B106833dE51Ea41"),
		&uniswap.Fee{
			Numerator:   30,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Area
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Area,
		common.HexToAddress("0x2d5dd5fa7B8a1BFBDbB0916B42280208Ee6DE51e"),
		&uniswap.Fee{Numerator: 100, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// BaseSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.BaseSwapV3,
			common.HexToAddress("0x38015D05f4fEC8AFe15D7cc0386a126574e8077B"),
			[]uint64{80, 450, 2500, 10000},
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.BaseSwapV3,
				StateMulticall: common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
			},
		),
	)

	// CitadelSwap
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.CitadelSwap,
		common.HexToAddress("0xbe720274c24b5Ec773559b8C7e28c2503DaC7645"),
		solidly.CamelotFactoryAbi,
	))

	// BalancerV2
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2Base,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("E7XyutxXVLrp8njmjF16Hh38PCJuHm12RRyMt5ma4ctX"),
		nil,
	))

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2Base,
		common.HexToAddress("0x8909Dc15e40173Ff4699343b6eB8132c65e18eC6"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// ClipperRfq
	// ctx.MustRegisterFactory(
	// 	clipper.NewClipperRfqProtocolFactory(
	// 		ctx,
	// 		name.ClipperRfqBase,
	// 		common.HexToAddress("0xb32D856cAd3D2EF07C94867A800035E37241247C"),
	// 		"https://api.clipper.exchange",
	// 	),
	// )
	ctx.MustRegisterFactory(
		clipper.NewClipperRfqV2ProtocolFactory(
			ctx,
			name.ClipperRfqBase,
			common.HexToAddress("0x5a6A62EC6478e4Ee7397Ecd0710B876307Be6a12"),
			"https://blade-api.sushi.com",
		),
	)

	// VelocimeterGraphene
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.VelocimeterGraphene,
			common.HexToAddress("0xfbF069Dbbf453C1ab23042083CFa980B3a672BbA"),
		),
	)

	// E3
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.E3,
		common.HexToAddress("0x8597dB3ba8dE6BAAdEDa8cBa4dAC653E24a0e57B"),
		common.HexToAddress("0xfF4a06e3eb9561f4605E5274EA25c13060e60C37"),
		[]uint64{1, 2, 5, 10, 15, 20, 25},
	))

	// SolidlyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SolidlyV3Base,
			common.HexToAddress("0x70Fe4a44EA505cFa3A57b95cF2862D4fd5F0f687"),
			[]uint64{1, 10, 50, 100},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.NoVariant,
				StateMulticall: common.HexToAddress("0x6d8e9Bd8f845F51a224E216B6Dd25D5e593D8dD3"),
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
		name.MaverickV2Base,
		common.HexToAddress("0x0A7e848Aca42d879EF06507Fca0E7b33A0a63c1e"),
		common.HexToAddress("0x6A9EB38DE5D349Fe751E0aDb4c0D9D391f94cc8D"),
	))

	// WUSDM
	ctx.MustRegisterFactory(
		staking.NewUsdmWrapperFactory(
			ctx,
			name.WusdmBase,
			token.NewPartialToken(chain.Base, common.HexToAddress("0x59d9356e565ab3a36dd77763fc0d87feaf85508c"), 18), // USDM
			token.NewPartialToken(chain.Base, common.HexToAddress("0x57F5E098CaD7A3D1Eed53991D4d66C45C9AF7812"), 18), // WUSDM
		),
	)

	// AlienBase
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.AlienBaseCarbon,
			common.HexToAddress("0x0D6E297A73016b437CaAE65BFe32c59803B215D0"),
		),
	)

	// AerodromeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.AerodromeV3,
			common.HexToAddress("0x5e7BB104d84c7CB9B682AaC2F3d509f5F406809A"),
			[]uint64{1, 10, 50, 100, 200, 2000}, // AerodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3, // AerodromeV3 is a VelodromeV3 clone on base chain
				StateMulticall: common.HexToAddress("0x01Ec93c289cB003e741f621cDD4FE837243f8905"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0x5e7BB104d84c7CB9B682AaC2F3d509f5F406809A"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkBase,
		common.HexToAddress("0xfbb4E52FEcc90924c79F980eb24a9794ae4aFFA4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBase,
			common.HexToAddress("0x7cb1B38591021309C64f451859d79312d8Ca2789"),
			baseTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB79DD08EA68A908A97220C76d19A6aA9cBDE4376"), 6),
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBase,
			common.HexToAddress("0xF7d693CE960e70721F0353F967360046Ba7d4eFA"),
			baseTokens["dai"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x65a2508C429a6078a7BC2f7dF81aB575BD9D9275"), 18),
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBase,
			common.HexToAddress("0x868D69875BF274E7Bd3d8b97b1Acd89dbdeb67af"),
			baseTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x85483696Cc9970Ad9EdD786b2C5ef735F38D156f"), 6),
		),
	)

	// MemeBox
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MemeBox,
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

	// VirtualFun
	ctx.MustRegisterFactory(uniswap.NewVirtualProtocolFactory(
		ctx,
		name.VirtualFun,
		common.HexToAddress("0x158d7CcaA23DC3c8861c3323eD546E3d25e74309"),
		common.HexToAddress("0xf66dea7b3e897cd44a5a231c61b6b4423d613259"),
		common.HexToAddress("0x8292b43ab73efac11faf357419c38acf448202c5"),
		token.NewCachedToken(ctx.ChainId(), common.HexToAddress("0x0b3e328455c4059EEb9e3f84b5543F74E24e7E1b"), 18, "VIRTUAL", "Virtual Protocol"),
	))

	// Spark PSM
	ctx.MustRegisterFactory(psm.NewSparkPsmProtocolFactory(
		ctx,
		name.SparkPSM,
		common.HexToAddress("0x1601843c5E9bC251A3272907010AFa41Fa18347E"),
		common.HexToAddress("0x65d946e533748A998B1f0E430803e39A6388f7a1"),
		[]token.Token{
			baseTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x820C137fa70C8691f0e44Dc420a5e53c168921Dc"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5875eEE11Cf8398102FdAd704C9E96607675467a"), 18),
		},
	))

	// WOS
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.Wsoeth,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xDBFeFD2e8460a6Ee4955A68582F85708BAEA60A3"), 18), // SOETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7FcD174E80f264448ebeE8c88a7C4476AAF58Ea6"), 18), // WSOETH
		),
	)

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapBase,
		common.HexToAddress("0x71524B4f93c58fcbF659783284E38825f0622859"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Swaap
	ctx.MustRegisterFactory(swaap.NewSwaapRfqProtocolFactory(
		ctx,
		name.SwaapV2Base,
		common.HexToAddress("0x03C01Acae3D0173a93d819efDc832C7C4F153B06"),
		"https://api.swaap.finance",
		"AIzaSyB5DLDN5jv_3C0eJVMoPonYmYcJNmUWbSc",
	))

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Base,
			common.HexToAddress("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5"),
			3,
		),
	)

	// Aave stata
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataBase,
			common.HexToAddress("0x940F9a5d5F9ED264990D0eaee1F3DD60B4Cb9A22"),
			common.HexToAddress("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5"),
			1,
		),
	)
	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.AaveStataV2Base,
			common.HexToAddress("0x78d33BF0014ab169725F2Ea5a62b200F2977faeE"),
			common.HexToAddress("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5"),
			2,
		),
	)

	// CloberV2
	ctx.MustRegisterFactory(
		clober.NewCloberV2ProtocolFactory(
			ctx,
			name.CloberV2Base,
			common.HexToAddress("0x2610DC1F2e625E57F07B0ce17152b0f4C6520bcA"),
			common.HexToAddress("0x8Ca3a6F4a6260661fcb9A25584c796a1Fa380112"),
			common.HexToAddress("0xcd166f67f13c7d5c4b899fb1c980dceff278f029"),
			"https://api.goldsky.com/api/public/project_clsljw95chutg01w45cio46j0/subgraphs/v2-subgraph-base/latest/gn",
			true,
			100,
		),
	)

	// Dexalot
	ctx.MustRegisterFactory(
		dexalot.NewDexalotRfqProtocolFactory(
			ctx,
			name.DexalotBase,
			common.HexToAddress("0x000000000000000000000000000000000000dEaD"), // Burn address
			common.HexToAddress("0x3D3E4F0523500f95039D0Fe600ACf2ADE4b06eB9"),
			"https://api.dexalot.com",
			"c269538f-1451-4e7e-baf6-2c5857063984",
		),
	)

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Base,
			common.HexToAddress("0x200D866Edf41070DE251Ef92715a6Ea825A5Eb80"), // DSP factory
			common.HexToAddress("0x4aAe1d041C01078725dB016BA4D4F72455CaF931"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Base,
			common.HexToAddress("0xc0F9553Df63De5a97Fe64422c8578D0657C360f7"), // DPP factory
			common.HexToAddress("0x4aAe1d041C01078725dB016BA4D4F72455CaF931"),
		),
	)

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithLens(
		ctx,
		name.UniswapV4Base,
		common.HexToAddress("0x498581fF718922c3f8e6A244956aF099B2652b2b"),
		common.HexToAddress("0xA3c0c9b65baD0b08107Aa264b0f3dB444b867A71"),
		common.HexToAddress("0x6fF5693b99212Da76ad316178A184AB56D299b43"),
		config.TheGraphUrl("HNCFA9TyBqpo5qpe6QreQABAA1kV8g46mhkCcicu6v2R"),
		nil,
		common.HexToAddress("0x55877bD7F2EE37BDe55cA4B271A3631f3A7ef121"),
	))
	for _, h := range []common.Address{
		common.HexToAddress("0xA1eBdD5cA6470Bbd67114331387f2dDa7bfad040"),
		common.HexToAddress("0xb030Fd8c2f8576f8Ab05cFBbe659285e7D7a1040"),
		common.HexToAddress("0xe61bDF0c9e665F02DF20FEdE6DcEF379Cb751040"),
		common.HexToAddress("0x81542dC43Aff247eff4a0eceFC286A2973aE1040"),
		common.HexToAddress("0x5bF219b3Cc11E3f6Dd8dc8fC89D7d1deB0431040"),
		common.HexToAddress("0x9ea932730A7787000042e34390B8E435dD839040"),
		common.HexToAddress("0xfBcE3D80C659C765bc6C55e29e87d839c7609040"),
		common.HexToAddress("0x854F820475b229B7805a386F758Cfb285023d040"),
		common.HexToAddress("0x9301690BE9aC901DE52c5EbFf883862BBfC99040"),
		common.HexToAddress("0x5e5D19d22c85A4aef7C1FdF25fB22A5a38f71040"),
		common.HexToAddress("0xd61A675F8a0c67A73DC3B54FB7318B4D91409040"),
		common.HexToAddress("0xff74Be9D3596eA7a33BB4983DD7906fB34135040"),
		common.HexToAddress("0x8218FA8d7922e22aED3556a09D5A715F16Ad5040"),
		common.HexToAddress("0x2b15a16B3Ef024005bA899Bb51764FCd58Cf9040"),
		common.HexToAddress("0x1258e5f3C71ca9dCE95Ce734Ba5759532E46D040"),
		common.HexToAddress("0xC8d077444625eB300A427a6dfB2b1DBf9b159040"),
	} {
		ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithHooksBuilder(
			ctx,
			name.UniswapV4ZoraBase,
			common.HexToAddress("0x498581fF718922c3f8e6A244956aF099B2652b2b"),
			common.HexToAddress("0xA3c0c9b65baD0b08107Aa264b0f3dB444b867A71"),
			common.HexToAddress("0x6fF5693b99212Da76ad316178A184AB56D299b43"),
			config.TheGraphUrl("HNCFA9TyBqpo5qpe6QreQABAA1kV8g46mhkCcicu6v2R"),
			nil,
			common.HexToAddress("0x55877bD7F2EE37BDe55cA4B271A3631f3A7ef121"),
			hooks.NoopHooksBuilder(h),
		))
	}

	registerBaseGambits(ctx)
	registerBaseCurves(ctx)

	// Fluid
	ctx.MustRegisterFactory(fluid.NewFluidDexProtocolFactory(
		ctx,
		name.FluidDex,
		common.HexToAddress("0x41E6055a282F8b7Abdb8D22Bcd85c2A0eE22e38A"),
	))

	// Gammaswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.GammaswapBase,
		common.HexToAddress("0x9a9a171c69cc811dc6b59bb2f9990e34a22fc971"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// yo
	ctx.MustRegisterFactory(
		staking.NewYoWrapperFactory(
			ctx,
			name.Yo,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4200000000000000000000000000000000000006"), 18), // WETH
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3a43aec53490cb9fa922847385d82fe25d0e9de7"), 18), // yoETH
		),
	)
	ctx.MustRegisterFactory(
		staking.NewYoWrapperFactory(
			ctx,
			name.Yo,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcbb7c0000ab88b473b1f5afd9ef808440eed33bf"), 8), // WBTC
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xbcbc8cb4d1e8ed048a6276a5e94a3e952660bcbc"), 8), // yoBTC
		),
	)
	ctx.MustRegisterFactory(
		staking.NewYoWrapperFactory(
			ctx,
			name.Yo,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"), 6), // USDC
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0000000f2eb9f69274678c76222b35eec7588a65"), 6), // yoUSD
		),
	)

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableBase,
		balancer.PoolTypeStable,
		common.HexToAddress("0xC49Ca921c4CD1117162eAEEc0ee969649997950c"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableBase,
		common.HexToAddress("0x8e3fEaAB11b7B351e3EA1E01247Ab6ccc847dD52"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
		common.HexToAddress("0xDB8d758BCb971e482B2C45f7F8a7740283A1bd3A"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableBase,
		common.HexToAddress("0x4fb47126Fa83A8734991E41B942Ac29A3266C968"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
		common.HexToAddress("0xb2007B8B7E0260042517f635CFd8E6dD2Dd7f007"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedBase,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0x5cF4928a3205728bd12830E1840F7DB85c62a4B9"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	// ).Disable(
	// 	common.HexToAddress("0x789d7e5ce3df676e615c18d72e3870db7c4d6d5b"),
	// 	common.HexToAddress("0x7013d8a495033d2339d52088ccb3af6d07dfd2d3"),
	// 	common.HexToAddress("0x2f12e0f8658a165de219524c7070e756ee1f8a00"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3ReClammBase,
		balancer.PoolTypeReClamm,
		common.HexToAddress("0x201efd508c8DfE9DE1a13c2452863A78CB2a86Cc"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedBase,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0xBDbADc891BB95DEE80eBC491699228EF0f7D6fF1"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableBase,
		balancer.PoolTypeStable,
		common.HexToAddress("0xFc2986feAB34713E659da84F3B1FA32c1da95832"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))

	// Bebop
	ctx.MustRegisterFactory(bebop.NewBebopRfqProtocolFactory(
		ctx,
		name.BebopBase,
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
			name.PendleBase,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// PancakeV4
	ctx.MustRegisterFactory(uniswap.NewPancakeV4CLProtocolFactory(
		ctx,
		name.PancakeV4CLBase,
		common.HexToAddress("0xa0FfB9c1CE1Fe56963B0321B32E7A0302114058b"),
		common.HexToAddress("0xd9c500dff816a1da21a48a732d3498bf09dc9aeb"),
		common.HexToAddress("0x9915d29439f736C941594e0c35cF88F96Ab1d3be"),
		30544106, // deployment block number of the pool manager
	))
	ctx.MustRegisterFactory(traderjoe.NewPancakeV4BinProtocolFactory(
		ctx,
		name.PancakeV4BinBase,
		common.HexToAddress("0xC697d2898e0D09264376196696c51D7aBbbAA4a9"),
		common.HexToAddress("0xd9c500dff816a1da21a48a732d3498bf09dc9aeb"),
		common.HexToAddress("0x6Ef7263a1c04e87d7A24C001e6E5B01B32FEDd08"),
		30544163,
	))

	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Hydrex,
		common.HexToAddress("0x36077D39cdC65E1e3FB65810430E5b2c4D5fA29E"),
		algebra.Config{
			Variant:        variant.Hydrex,
			StateMulticall: common.HexToAddress("0x8f0E888eCC46011b74F721E9b4Baad41a0603417"),
			FlatTicks:      true,
			FullState:      true,
		},
	).Disable(
		common.HexToAddress("0xc142affc7191aa77eF644A790da10A9AA8B01F7E"),
	))

	// Omni
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.OmniBase,
		common.HexToAddress("0x7d9D51267f7e9e6b46a48E0A75c0086F46777087"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))
	// OmniV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OmniV3Base,
			common.HexToAddress("0xd6Ab0566e7E60B67c50AC73ddFf4e3DdcB829EC2"),
			append(uniswap.DefaultV3Fees, 50, 80),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Omni,
				StateMulticall:      common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Parallel
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.ParallelBase,
			common.HexToAddress("0xC3BEF21Ea7dEB5C34CF33E918c8e28972C8048eD"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.ParallelBase,
			token.NewPartialToken(chain.Base, common.HexToAddress("0x76A9A0062ec6712b99B4f63bD2b4270185759dd5"), 18), // USDp
			token.NewPartialToken(chain.Base, common.HexToAddress("0x472eD57b376fE400259FB28e5C46eB53f0E3e7E7"), 18), // sUSDp
		),
	)

	// Quickswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.QuickSwapBase,
		common.HexToAddress("0xEC6540261aaaE13F236A032d454dc9287E52e56A"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// QuickSwapV4Base
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.QuickSwapV4Base,
		common.HexToAddress("0xC5396866754799B9720125B104AE01d935Ab9C7b"),
		algebra.Config{
			Variant:        variant.QuickswapV3,
			StateMulticall: common.HexToAddress("0x8f0E888eCC46011b74F721E9b4Baad41a0603417"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	// AerodromeCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.AerodromeCL,
			common.HexToAddress("0xaDe65c38CD4849aDBA595a4323a8C7DdfE89716a"),
			[]uint64{1, 10, 50, 100, 200, 2000}, // AerodromeCL identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.AerodromeCL, // AerodromeCL is a VelodromeV3 clone on base chain
				StateMulticall: common.HexToAddress("0x01Ec93c289cB003e741f621cDD4FE837243f8905"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0xaDe65c38CD4849aDBA595a4323a8C7DdfE89716a"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// Hypeduel
	ctx.MustRegisterFactory(
		hypeduel.NewHypeduelProtocolFactory(
			ctx,
			name.HypeduelBase,
			common.HexToAddress("0x3a3eb2ea4b1163b95047455d51bdd08f8942f6f2"),
			token.NewPartialToken(chain.Base, common.HexToAddress("0x3a3eb2ea4b1163b95047455d51bdd08f8942f6f2"), 18),
			token.NewPartialToken(chain.Base, common.HexToAddress("0xb3b32f9f8827d4634fe7d973fa1034ec9fddb3b3"), 18),
		).Add(
			token.NewPartialToken(chain.Base, common.HexToAddress("0x058dACd434464Db23e8299465D4eA0D0589350e7"), 18),
		).Add(
			token.NewPartialToken(chain.Base, common.HexToAddress("0x3A3EB2EA4B1163b95047455D51bDd08f8942f6F2"), 18),
		).Add(
			token.NewPartialToken(chain.Base, common.HexToAddress("0x421514e081a069f93d5cb3f9411e7e58ca59a6da"), 18),
		).Add(
			token.NewPartialToken(chain.Base, common.HexToAddress("0x0eE5BEA3D76E3A23cc7e156b8306D2225383947a"), 18),
		).Add(
			token.NewPartialToken(chain.Base, common.HexToAddress("0x87a88514d1f0042fACE629a3A76fe9BC8dc7e720"), 18),
		))

	// ctx.MustRegisterFactory(
	// 	solidly.NewSolidlyLikeProtocolFactory(
	// 		ctx,
	// 		name.HydrexClassic,
	// 		common.HexToAddress("0xC47F17c4fd96F50eFD2A2448ceDe5C185c084bf0"),
	// 		&solidly.Fee{
	// 			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
	// 				mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
	// 				return []*multicall.ContractCall{mc.Call("getFee")}
	// 			},
	// 			Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
	// 				return []*big.Int{new(big.Int).Set(result[0].(*big.Int))}, constants.BigPows[5]
	// 			},
	// 		},
	// 		solidly.SolidlyFactoryAbi,
	// 	),
	// )

	// Stabull
	ctx.MustRegisterFactory(stabull.NewStabullProtocolFactory(
		ctx,
		name.Stabull,
		common.HexToAddress("0x86Ba17ebf8819f7fd32Cf1A43AbCaAe541A5BEbf"),
		common.HexToAddress("0x265ACcE2886Bc7980b5E95122079221234d0A8f0"),
		baseTokens["usdc"],
		[]token.Token{
			token.NewPartialToken(chain.Base, common.HexToAddress("0x449B3317a6d1efb1Bc3ba0700C9EaA4FFFf4Ae65"), 6),  // AUDD
			token.NewPartialToken(chain.Base, common.HexToAddress("0xE9185Ee218cae427aF7B9764A011bb89FeA761B4"), 18), // BRZ
			token.NewPartialToken(chain.Base, common.HexToAddress("0x60a3E35Cc302bFA44Cb288Bc5a4F316Fdb1adb42"), 6),  // EURC
			token.NewPartialToken(chain.Base, common.HexToAddress("0x269caE7Dc59803e5C596c95756faEeBb6030E0aF"), 6),  // MXNe
			token.NewPartialToken(chain.Base, common.HexToAddress("0xFb8718a69aed7726AFb3f04D2Bd4bfDE1BdCb294"), 6),  // TRYB
			token.NewPartialToken(chain.Base, common.HexToAddress("0xb755506531786C8aC63B756BaB1ac387bACB0C04"), 18), // ZARP
			token.NewPartialToken(chain.Base, common.HexToAddress("0xD4dD9e2F021BB459D5A5f6c24C12fE09c5D45553"), 18), // ZCHF
			token.NewPartialToken(chain.Base, common.HexToAddress("0x7479791022EB1030Bbc3B09F6575C5dB4dDc0b90"), 18), // OFD
		},
	))

	// AlienBaseV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.AlienBaseV3,
			common.HexToAddress("0x0Fd83557b2be93617c9C1C1B6fd549401C74558C"),
			append(uniswap.DefaultV3Fees, 200, 300, 400),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.AlienBase,
				StateMulticall: common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
			},
		),
	)

	// ElfomoFi
	ctx.MustRegisterFactory(
		elfomo.NewElfomoProtocolFactory(
			ctx,
			name.Elfomo,
			common.HexToAddress("0xf0f0F0F0FB0d738452EfD03A28e8be14C76d5f73"),
		),
	)

	// tesseraSwap
	ctx.MustRegisterFactory(
		tessera.NewTesseraProtocolFactory(
			ctx,
			name.Tessera,
			common.HexToAddress("0x3dbe077e7986657e95e1cc50089f17a5a4af0aae"),
			common.HexToAddress("0x505352DA2918C6a06f12F3d59FFb79905d43439f"),
			common.HexToAddress("0x31E99E05fEE3DCe580aF777c3fd63Ee1b3b40c17"),
			common.HexToAddress("0x55555522005BcAE1c2424D474BfD5ed477749E3e"),
		),
	)

	registerBaseAngle(ctx)

}

func registerBaseAngle(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Base)

	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.AngleBase,
			token.NewPartialToken(chain.Base, common.HexToAddress("0x0000206329b97DB379d5E1Bf586BbDB969C63274"), 18), // USDA
			token.NewPartialToken(chain.Base, common.HexToAddress("0x0022228a2cc5E7eF0274A7Baa600d44da5aB5776"), 18), // stUSD
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.AngleBase,
			token.NewPartialToken(chain.Base, common.HexToAddress("0xA61BeB4A3d02decb01039e378237032B351125B4"), 18), // EURA
			token.NewPartialToken(chain.Base, common.HexToAddress("0x004626A008B1aCdC4c74ab51644093b155e59A23"), 18), // stEUR
		),
	)
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.AngleBase,
			common.HexToAddress("0xBA0e73218a80C3deC1213d64873aF83B02cE0455"), // Transmuter (EURA)
		),
	)
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.AngleBase,
			common.HexToAddress("0x222222880e079445Df703c0604706E71a538Fd4f"), // Transmuter (USDA)
		),
	)
}

func registerBaseGambits(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Base)

	// SynthSwapPerp
	// ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
	// 	ctx,
	// 	name.SynthSwapPerp,
	// 	common.HexToAddress("0xB70cf5E6eCd1733448912A9f251D35A17aF94fF6"),
	// 	gambit.V1VariantDefault,
	// 	token.EtherOnChain(ctx.ChainId()).Wrapped(),
	// 	baseTokens["usdbc"],
	// ))

	// Morphex
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.MorphexBase,
		common.HexToAddress("0xec8d8D4b215727f3476FF0ab41c406FA99b4272C"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		baseTokens["usdbc"],
		baseTokens["usdc"],
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf"), 8),  // cbBTC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x60a3E35Cc302bFA44Cb288Bc5a4F316Fdb1adb42"), 6),  // EURC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x940181a94A35A4569E4529A3CDfB74e38FD98631"), 18), // AERO
	))

	// Voodoo
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Voodoo,
		common.HexToAddress("0x4F188Afdc40e6D2Ddddf5fd1b2DF7AEF7Da52f50"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		baseTokens["usdc"],
	))

	// Amped
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.AmpedBase,
		common.HexToAddress("0xed33E4767B8d68bd7F64c429Ce4989686426a926"),
		gambit.V1VariantAmped,
		baseTokens["usdc"],
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf"), 8), // cbBTC
		token.NewCachedToken(ctx.ChainId(), common.HexToAddress("0x0b3e328455c4059EEb9e3f84b5543F74E24e7E1b"), 18, "VIRTUAL", "Virtual Protocol"),
	))
}

func registerBaseCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Base)

	crvUsd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x417Ac0e078398C154EdFadD9Ef675d30Be60Af93"), 18)
	crv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x8Ee73c484A26e0A5df2Ee2a4960B789967dd0415"), 18)
	tbtc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x236aa50979D5f3De3Bd1Eeb40E81137F22ab794b"), 18)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveBase,
			common.HexToAddress("0x3093f9b57a428f3eb6285a589cb35bea6e78c336"), // factory
		).Add(
			common.HexToAddress("0xf6C5F01C7F3148891ad0e19DF78743D31E390D1f"),
			baseTokens["usdc"], baseTokens["usdbc"], baseTokens["axlusdc"], crvUsd,
		).Add(
			common.Address(common.HexToAddress("0xda3de145054ED30Ee937865D31B500505C4bDfe7")),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB79DD08EA68A908A97220C76d19A6aA9cBDE4376"), 6), // USD+
			crvUsd,
		).AddNg(
			common.HexToAddress("0x63Eb7846642630456707C3efBb50A03c79B89D81"),
			baseTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x59D9356E565Ab3A36dD77763Fc0d87fEaf85508C"), 18),
		).AddNg(
			common.HexToAddress("0x8177AEcEea79097F1BB38866d6f3c90E9B73026f"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4e44fB5c61a89CF44a9080AB987335889FCaA6bd"), 6), // USDA+
			baseTokens["usdc"],
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Base,
			common.HexToAddress("0x5EF72230578b3e399E6C6F4F6360edF95e83BBfd"),
		).Add(
			common.HexToAddress("0x11c1fbd4b3de66bc0565779b35171a6cf3e71f59"),
			[]token.Token{token.EtherOnChain(ctx.ChainId()), baseTokens["cbeth"]},
		).AddWithConfig(
			common.HexToAddress("0xde37e221442fa15c35dc19fbae11ed106ba52fb2"),
			[]token.Token{crv, crvUsd},
			curve.V2Config{Gas: 200_000},
		).AddWithConfig(
			common.HexToAddress("0x6e53131F68a034873b6bFA15502aF094Ef0c5854"),
			[]token.Token{crvUsd, tbtc, token.EtherOnChain(ctx.ChainId()).Wrapped()},
			curve.V2Config{Gas: 200_000, PoolToken: common.HexToAddress("0x6e53131F68a034873b6bFA15502aF094Ef0c5854")},
		),
	)

	//renzo
	ctx.MustRegisterFactory(
		staking.NewrenzoArbProtocolFactory(
			ctx,
			name.RenzoBase,
			token.EtherOnChain(ctx.ChainId()),
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
			token.NewPartialToken(chain.Base, common.HexToAddress("0xc1CBa3fCea344f92D9239c08C0568f6F2F0ee452"), 18), //wsteth
			token.NewPartialToken(chain.Base, common.HexToAddress("0x2416092f143378750bb29b79eD961ab195CcEea5"), 18), //ezeth
			common.HexToAddress("0x174A0ed7C1989fa693B2Cf93c5162e07d9478Efe"),                                        //oracleWeth
			common.HexToAddress("0xB88BAc61a4Ca37C43a3725912B1f472c9A5bc061"),                                        //oracleWstETH
			common.HexToAddress("0x766A4df76Cb091C41De22F75b6BD6733fb730357"),                                        //proxy
		),
	)

}
