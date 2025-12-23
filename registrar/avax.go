package registrar

import (
	"math/big"

	pendleabi "backend.v3/abis/generated/pendle"
	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/angle"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/rfq/dexalot"
	"backend.v3/protocol/rfq/hashflow"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var avaxTokens = map[string]token.Token{
	"dai.e":  token.NewPartialToken(chain.Avalanche, common.HexToAddress("0xd586e7f844cea2f87f50152665bcbc2c279d8d70"), 18),
	"usdc.e": token.NewPartialToken(chain.Avalanche, common.HexToAddress("0xA7D7079b0FEaD91F3e65f86E8915Cb59c1a4C664"), 6),
	"usdt.e": token.NewPartialToken(chain.Avalanche, common.HexToAddress("0xc7198437980c041c805A1EDcbA50c1Ce5db95118"), 6),
	"mim":    token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x130966628846bfd36ff31a822705796e8cb8c18d"), 18),
	"btc.b":  token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x152b9d0FdC40C096757F570A51E494bd4b943E50"), 8),
	"usdc":   token.NewPartialToken(chain.Avalanche, common.HexToAddress("0xb97ef9ef8734c71904d8002f8b6bc66dd9c48a6e"), 6),
	"weth.e": token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x49D5c2BdFfac6CE2BFdB6640F4F80f226bc10bAB"), 18),
	"wbtc.e": token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x50b7545627a5162f82a992c33b87adc75187b218"), 8),
	"usdt":   token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7"), 6),
}

func registerAvaxFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wavax, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapAvax,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Pangolin
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Pangolin,
		common.HexToAddress("0xefa94DE7a4656D787667C749f7E1223D71E9FD88"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// TraderJoe
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.TraderJoe,
		common.HexToAddress("0x9Ad6C38BE94206cA50bb0d90783181662f0Cfa10"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Lydia
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Lydia,
		common.HexToAddress("0xe0C1bb6DF4851feEEdc3E14Bd509FEAF428f7655"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Baguette
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Baguette,
		common.HexToAddress("0x3587B8c0136c2C3605a9E5B03ab54Da3e4044b50"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Innoswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.InnoswapAvax,
		common.HexToAddress("0x042AF448582d0a3cE3CFa5b65c2675e88610B18d"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Canary
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Canary,
		common.HexToAddress("0xCFBA329d49C24b70F3a8b9CC0853493d4645436b"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// KyberSwap
	ctx.MustRegisterFactory(kyber.NewKyberSwapProtocolFactory(
		ctx,
		name.KyberSwapAvax,
		common.HexToAddress("0x10908C875D865C66f271F5d3949848971c9595C9"),
	))

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Elk,
		common.HexToAddress("0x091d35d7F63487909C863001ddCA481c6De47091"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Olive
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Olive,
		common.HexToAddress("0x4Fe4D8b01A56706Bc6CaD26E8C59D0C7169976b3"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// YetiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.YetiSwap,
		common.HexToAddress("0x58C8CD291Fa36130119E6dEb9E520fbb6AcA1c3a"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Frax
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.FraxAvax,
		common.HexToAddress("0x5ca135cb8527d76e932f34b5145575f9d8cbe08e"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// TraderJoeV2
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV2ProtocolFactory(
		ctx,
		name.TraderJoeV2Avax,
		common.HexToAddress("0x6E77932A92582f504FF6c4BdbCef7Da6c198aEEf"),
		common.HexToAddress("0xb5D99A61a5d34E3EDfEea052483f49F7a922e248"),
		traderjoe.DefaultBinSteps,
	))

	// TraderJoeV2.1
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.TraderJoeV21Avax,
		common.HexToAddress("0x8e42f2F4101563bF679975178e880FD87d3eFd4e"),
		common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
		traderjoe.DefaultBinSteps,
	))

	// TraderJoeV2.2
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.TraderJoeV22Avax,
		common.HexToAddress("0xb43120c4745967fa9b93E79C149E66B0f2D6Fe0c"),
		common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
		traderjoe.DefaultBinSteps,
	))

	// Aave
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV2Avax,
			common.HexToAddress("0x4F01AeD16D97E3aB5ab2B501154DC9bb0F1A5A2C"),
			2,
		),
	)
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Avax,
			common.HexToAddress("0x794a61358D6845594F94dc1DB02A252b5b4814aD"),
			3,
		),
	)

	// SoliSnek
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.SoliSnek,
			common.HexToAddress("0xeeee1F1c93836B2CAf8B9E929cb978c35d46657E"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xeeee1F1c93836B2CAf8B9E929cb978c35d46657E"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getPairFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// Glacier
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Glacier,
			common.HexToAddress("0xaC7B7EaC8310170109301034b8FdB75eCa4CC491"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xaC7B7EaC8310170109301034b8FdB75eCa4CC491"), solidly.FeeFactoryAbi)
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

	// HashflowV3
	ctx.MustRegisterFactory(hashflow.NewHashflowV3ProtocolFactory(
		ctx,
		name.HashflowV3Avax,
		common.HexToAddress("0x55084eE0fEf03f14a305cd24286359A35D735151"),
		"https://api.hashflow.com",
		"f1c17c5d-5b40-412d-9b08-1091df8658fe",
	))

	// Native
	// ctx.MustRegisterFactory(native.NewNativeRfqProtocolFactory(
	// 	ctx,
	// 	name.NativeAvax,
	// 	common.HexToAddress("0xEAd050515E10fDB3540ccD6f8236C46790508A76"),
	// 	"https://newapi.native.org",
	// 	"589a9336226d9847a2e798314245cb11a030746d",
	// ))

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Avax,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x020630613E296c3E9b06186f630D1bF97A2B6Ad1"),
	))

	// PharaohV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PharaohV3,
			common.HexToAddress("0xAAA32926fcE6bE95ea2c51cB4Fcb60836D320C42"),
			append(uniswap.DefaultV3Fees, 50, 250),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Pharaoh,
				StateMulticall: common.HexToAddress("0xC27d980B71d5978F8B6DE9E1Ba01ed001D8760D3"),
			},
		),
	)

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2Avax,
		common.HexToAddress("0x9e5A52f57b3038F1B8EeE45F28b3C1967e22799C"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Avax,
			common.HexToAddress("0x740b1c1de25031C31FF4fC9A62f554A55cdC1baD"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0xa9C0cdEd336699547aaC4f9De5A11Ada979BC59a"),
			},
		),
	)

	// Dexalot
	ctx.MustRegisterFactory(
		dexalot.NewDexalotRfqProtocolFactory(
			ctx,
			name.DexalotAvax,
			common.HexToAddress("0x000000000000000000000000000000000000dEaD"), // Burn Address
			common.HexToAddress("0x3D3E4F0523500f95039D0Fe600ACf2ADE4b06eB9"),
			"https://api.dexalot.com",
			"c269538f-1451-4e7e-baf6-2c5857063984",
		),
	)

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableAvax,
		balancer.PoolTypeStable,
		common.HexToAddress("0xEAedc32a51c510d35ebC11088fD5fF2b47aACF2E"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xc9b36096f5201ea332Db35d6D195774ea0D5988f"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableAvax,
		common.HexToAddress("0x18cc3c68a5e64b40c846aa6e45312cbcbb94f71b"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xc9b36096f5201ea332Db35d6D195774ea0D5988f"),
		common.HexToAddress("0x86705Ee19c0509Ff68F1118C55ee2ebdE383D122"),
	).Disable(
		common.HexToAddress("0x22715161201922Af61F4ca22e979eF0c6c20be13"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedAvax,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0xD961E30156C2E0D0d925A0De45f931CB7815e970"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xc9b36096f5201ea332Db35d6D195774ea0D5988f"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroEAvax,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0x268E2EE1413D768b6e2dc3F5a4ddc9Ae03d9AF42"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xc9b36096f5201ea332Db35d6D195774ea0D5988f"),
	))

	// PangolinV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PangolinV3,
			common.HexToAddress("0x1128F23D0bc0A8396E9FBC3c0c68f5EA228B8256"),
			append(uniswap.DefaultV3Fees, 2500, 8000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Pangolin,
				StateMulticall: common.HexToAddress("0xa9C0cdEd336699547aaC4f9De5A11Ada979BC59a"),
			},
		),
	)

	// Blackhole
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Blackhole,
			common.HexToAddress("0xfE926062Fb99CA5653080d6C14fE945Ad68c265C"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xfE926062Fb99CA5653080d6C14fE945Ad68c265C"), solidly.FeeFactoryAbi)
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
		name.Blackhole,
		common.HexToAddress("0x512eb749541B7cf294be882D636218c84a5e9E5F"),
		algebra.Config{
			Variant:        variant.Blackhole,
			StateMulticall: common.HexToAddress("0x018fEADD83a8f2ad4d2508469a3a3215483C4377"),
			FlatTicks:      true,
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Blackhole,
		common.HexToAddress("0x512eb749541B7cf294be882D636218c84a5e9E5F"),
		algebra.Config{
			Variant:        variant.Blackhole,
			StateMulticall: common.HexToAddress("0x201263Cea08e8F1D6E2fdd1FD2cA44bf6145e2AF"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0xDcFccf2e8c4EfBba9127B80eAc76c5A122125d29"), // tickSpacing=1
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Blackhole,
		common.HexToAddress("0x512eb749541B7cf294be882D636218c84a5e9E5F"),
		algebra.Config{
			Variant:        variant.Blackhole,
			StateMulticall: common.HexToAddress("0x582eb6C2491ad934b672595613D914166A2EEe9b"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0x58b05074D52D1a84D8FfDAddA3c1b652e8C56994"), // tickSpacing=50
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Blackhole,
		common.HexToAddress("0x512eb749541B7cf294be882D636218c84a5e9E5F"),
		algebra.Config{
			Variant:        variant.Blackhole,
			StateMulticall: common.HexToAddress("0x18bE885cB78ceC6D3F8F1A5770c671bc80C40411"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0xf9221dE143A0E57c324bF2a0f281e605e845D767"), // tickSpacing=100
		},
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Blackhole,
		common.HexToAddress("0x512eb749541B7cf294be882D636218c84a5e9E5F"),
		algebra.Config{
			Variant:        variant.Blackhole,
			StateMulticall: common.HexToAddress("0x43412489Fe93404f9A60F1BF654A26256aa74565"),
			FlatTicks:      true,
			Deployer:       common.HexToAddress("0x5D433A94A4a2aA8f9AA34D8D15692Dc2E9960584"), // tickSpacing=200
		},
	))

	// Omni
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.OmniAvax,
		common.HexToAddress("0x7d9D51267f7e9e6b46a48E0A75c0086F46777087"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))
	// OmniV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OmniV3Avax,
			common.HexToAddress("0xd6Ab0566e7E60B67c50AC73ddFf4e3DdcB829EC2"),
			append(uniswap.DefaultV3Fees, 50, 80),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Omni,
				StateMulticall:      common.HexToAddress("0x8b8a05D65a9d69d463eAA3197ce1FB96f51b36f6"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Parallel
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.ParallelAvax,
			common.HexToAddress("0x41d58951cbd12d4ef49b0437897677bbf5547c80"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.ParallelAvax,
			token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x9eE1963f05553eF838604Dd39403be21ceF26AA4"), 18), // USDp
			token.NewPartialToken(chain.Avalanche, common.HexToAddress("0x9d92c21205383651610f90722131655a5b8ed3e0"), 18), // sUSDp
		),
	)

	// PharaohV3New
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PharaohV3,
			common.HexToAddress("0xAE6E5c62328ade73ceefD42228528b70c8157D0d"),
			[]uint64{1, 5, 10, 50, 100, 200},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.PharaohV3,
				StateMulticall: common.HexToAddress("0x0E6E22FC13c9BDA32D692C984155236A84C72bB8"),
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

	// Pharaoh
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Pharaoh,
			common.HexToAddress("0x85448bF2F589ab1F56225DF5167c63f57758f8c1"),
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

	registerAvaxNerves(ctx)
	registerAvaxGambits(ctx)
	registerAvaxCurves(ctx)
	registerAvaxStableJack(ctx)
}

func registerAvaxNerves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Avalanche)

	// Synapse
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.SynapseAvax,
			common.HexToAddress("0x22cdc93F53Ee3F6b8Ad66faD6f98915a5349950E"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0xED2a7edd7413021d440b09D654f3b87712abAB66"),
			common.HexToAddress("0xCA87BF3ec55372D9540437d7a86a7750B42C02f4"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcfc37a6ab183dd4aed08c204d1c2773c0b1bdf46"), 18), // nUSD
			avaxTokens["dai.e"], avaxTokens["usdc.e"], avaxTokens["usdt.e"],
		),
	)

	// Axial
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.Axial,
			common.HexToAddress("0xbc37E5Ba5abBa3bB67bB76651E04B7c93477636d"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x2a716c4933A20Cd8B9f9D9C39Ae7196A85c24228"),
			common.HexToAddress("0x3A7387f8BA3ebFFa4A0ECcB1733e940CE2275D3f"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1C20E891Bab6b1727d14Da358FAe2984Ed9B59EB"), 18), // TUSD
			avaxTokens["usdc.e"], avaxTokens["dai.e"], avaxTokens["usdt.e"],
		).Add(
			common.HexToAddress("0x8c3c1C6F971C01481150CA7942bD2bbB9Bc27bC7"),
			common.HexToAddress("0x4da067E13974A4d32D342d86fBBbE4fb0f95f382"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4fbf0429599460d327bd5f55625e30e4fc066095"), 18), // TSD
			avaxTokens["mim"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD24C2Ad096400B6FBcd2ad8B24E7acBc21A1da64"), 18), // FRAX
			avaxTokens["dai.e"],
		).Add(
			common.HexToAddress("0x90c7b96AD2142166D001B27b5fbc128494CDfBc8"),
			common.HexToAddress("0xc161E4B11FaF62584EFCD2100cCB461A2DdE64D1"),
			avaxTokens["mim"], avaxTokens["usdc.e"], avaxTokens["dai.e"],
		),
	)

	// BalancerV2
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2Avax,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("7asfmtQA1KYu6CP7YVm5kv4bGxVyfAHEiptt2HMFgkHu"),
		nil,
	))
}

func registerAvaxGambits(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Avalanche)

	// Gmx
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Gmx,
		common.HexToAddress("0x9ab2De34A33fB459b538c43f251eB825645e8595"),
		gambit.V1VariantDefault,
		avaxTokens["btc.b"],
		avaxTokens["usdc"],
		avaxTokens["weth.e"],
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		avaxTokens["wbtc.e"],
		avaxTokens["usdc.e"],
	))
}

func registerAvaxCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Avalanche)

	// av3crv := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1337BedC9D22ecbe766dF105c9623922A27963EC"), 18)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveAvax,
			common.HexToAddress("0xb17b674D9c5CB2e441F8e196a2f048A81355d031"),
		).Add(
			common.HexToAddress("0xAEA2E71b631fA93683BCF256A8689dFa0e094fcD"),
			avaxTokens["mim"], avaxTokens["usdt.e"], avaxTokens["usdc.e"],
		// ).AddMetaWithConfig(
		// 	common.HexToAddress("0x6BF6fc7EaF84174bb7e1610Efd865f0eBD2AA96D"),
		// 	[]token.Token{
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xF14f4CE569cB3679E99d5059909E23B07bd2F387"), 18),
		// 		av3crv,
		// 	},
		// 	curve.V1Config{MetaExecutor: common.HexToAddress("0x001E3BA199B4FF4B5B6e97aCD96daFC0E2e4156e"), Gas: 900_000},
		// ).AddMetaWithConfig(
		// 	common.HexToAddress("0xb0d2eb3c2ca3c6916fab8dcbf9d9c165649231ae"),
		// 	[]token.Token{
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5c49b268c9841AFF1Cc3B0a418ff5c3442eE3F3b"), 18),
		// 		av3crv,
		// 	},
		// 	curve.V1Config{MetaExecutor: common.HexToAddress("0x001E3BA199B4FF4B5B6e97aCD96daFC0E2e4156e"), Gas: 900_000},
		).Add(
			common.HexToAddress("0x3a43A5851A3e3E0e25A3c1089670269786be1577"),
			avaxTokens["usdc.e"], avaxTokens["usdc"],
		).Add(
			// 	common.HexToAddress("0xD79138c49c49200a1Afc935171D1bDAd084FDc95"),
			// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb599c3590F42f8F995ECfa0f85D2980B76862fc1"), 6), // UST
			// 	avaxTokens["usdc"], avaxTokens["usdt"],
			// ).Add(
			common.HexToAddress("0x1da20Ac34187b2d9c74F729B85acB225D3341b25"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x111111111111ed1D73f860F57b2798b683f2d325"), 18), // YUSD
			avaxTokens["usdc"], avaxTokens["usdt"],
		).Add(
			common.HexToAddress("0x37C9Be6C81990398e9B87494484Afc6a4608C25d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6807eD4369d9399847F306D7d835538915fA749d"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xC25Ff1aF397b76252D6975b4D7649b35C0E60F69"), 6),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x18cb11C9F2B6F45A7ac0A95eFD322ED4cf9EEEBF"), 6),
		).Add(
			common.HexToAddress("0xd7bb79aee866672419999a0496d99c54741d67b5"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfaB550568C688d5D8A52C7d794cb93Edc26eC0eC"), 6), // axlUSDC
			avaxTokens["usdc"],
		),
		// .AddWithConfig(
		// 	common.HexToAddress("0x7f90122BF0700F9E7e1F688fe926940E8839F353"),
		// 	[]token.Token{
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x47AFa96Cdc9fAb46904A55a6ad4bf6660B53c38a"), 18),
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x46A51127C3ce23fb7AB1DE06226147F446e4a857"), 6),
		// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x532E6537FEA298397212F09A61e03311686f548e"), 6),
		// 	},
		// 	curve.V1Config{
		// 		PoolToken:     common.HexToAddress("0x1337BedC9D22ecbe766dF105c9623922A27963EC"),
		// 		Underlyings:   []token.Token{avaxTokens["dai.e"], avaxTokens["usdc.e"], avaxTokens["usdt.e"]},
		// 		DynamicFee:    true,
		// 		Gas:           600_000,
		// 		PollingBlocks: ctx.ChainId().BlocksInDuration(30 * time.Second), // TODO using complicate aave events to replace polling
		// 	},
		// )
	)

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Avax,
			common.HexToAddress("0xb7865a5ceE051d35B09A48b624D7057d3362655a"), // DPP factory
			common.HexToAddress("0xB2570F5381ee94dd75FbF303e6889F19199922AA"),
		),
	)

	// CurveV2
	// ctx.MustRegisterFactory(
	// 	curve.NewStaticCurveV2ProtocolFactory(
	// 		ctx,
	// 		name.CurveV2Avax,
	// 		common.HexToAddress("0xbabe61887f1de2713c6f97e567623453d3C79f67"),
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0xb755b949c126c04e0348dd881a5cf55d424742b2"),
	// 		[]token.Token{av3crv, avaxTokens["wbtc.e"], avaxTokens["weth.e"]},
	// 		curve.V2Config{MetaExecutor: common.HexToAddress("0x58e57cA18B7A47112b877E31929798Cd3D703b0f"), Gas: 1_200_000},
	// 	),
	// )
}

func registerAvaxStableJack(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Avalanche)
	// Stable Jack
	ctx.MustRegisterFactory(
		pendle.NewJackProtocolFactory(
			ctx,
			name.StableJackAvax,
			common.HexToAddress("0x3272f8F59e2D60cBAC50d906b443a05A0776aF82"),
		).Add(
			common.HexToAddress("0xb79a06e4cbf379f4676983d1a6d83e996c3a63c4"),
			common.HexToAddress("0xeF7F582334d5CEe6F8A7130d0B5B380E39f7817e"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xDf788AD40181894dA035B827cDF55C523bf52F67"), 18), // rsWAVAX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x737d122B69A732cDB7CE126C1e044c2bfB2fbfA1"), 18), // PT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2Fb74DCAC32c49030D34649F0794F517f69B733A"), 18), // YT
			pendleabi.DTokenRegistryGroupCore{
				AToken:            common.HexToAddress("0xE8a62E85E4D835446337af532Ec2c8aD1c576f4D"),
				XToken:            common.HexToAddress("0x737d122B69A732cDB7CE126C1e044c2bfB2fbfA1"),
				BaseToken:         common.HexToAddress("0xf010696e0BE614511516bE0DdB89AFf06B6cA440"),
				YieldBearingToken: common.HexToAddress("0xDf788AD40181894dA035B827cDF55C523bf52F67"),
				WethToken:         common.HexToAddress("0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7"),
			},
			1,
		).Add(
			common.HexToAddress("0xDb8b3Bd77b7a28c2835C9E8E3c15f7ADBc2Cd267"),
			common.HexToAddress("0xF287cd1757b48c5eAA6D91854f1fD5d1886637C8"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x06d47F3fb376649c3A9Dafe069B3D6E35572219E"), 18), // savUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD46765985fb0E8AD889FD5eE3Db62722c4ecf58f"), 18), // PT
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1326a1b025BC099197654FE027A6B2361Fe4899c"), 18), // YT
			pendleabi.DTokenRegistryGroupCore{
				AToken:            common.HexToAddress("0x5c5925eB93E4c3DeD928a16A5f4E40c6561E7E83"),
				XToken:            common.HexToAddress("0xD46765985fb0E8AD889FD5eE3Db62722c4ecf58f"),
				BaseToken:         common.HexToAddress("0xC37914DacF56418A385a4883512Be8b8279c94C5"),
				YieldBearingToken: common.HexToAddress("0x06d47F3fb376649c3A9Dafe069B3D6E35572219E"),
				WethToken:         common.HexToAddress("0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7"),
			},
			2,
		),
	)

	ctx.MustRegisterFactory(
		staking.NewSAvaxProtocolFactory(
			ctx,
			name.StableJackAvax,
			common.HexToAddress("0x49208F5b551333aEdc1c68656c536C19894A0E85"),
			common.HexToAddress("0xbB640E3Ae4fdd0f9B6d71B3d9F992E12f741b697"),
			common.HexToAddress("0xDC325ad34C762C19FaAB37d439fbf219715f9D58"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaBe7a9dFDA35230ff60D1590a929aE0644c47DC1"), 18), // aUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x698C34Bad17193AF7E1B4eb07d1309ff6C5e715e"), 18), // xAVAX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE"), 18), // sAVAX
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7aa5c727270C7e1642af898E0EA5b85a094C17a1"), 18), // wsAVAX
		),
	)
}
