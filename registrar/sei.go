package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/angle"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerSeiFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wsei, nil))

	// DragonSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DragonSwap,
		common.HexToAddress("0x71f6b49ae1558357bBb5A6074f1143c46cBcA03d"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Jellyverse
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.Jellyverse,
		common.HexToAddress("0xfb43069f6d0473b85686a85f4ce4fc1fd8f00875"),
		"https://graph.jellyverse.org/",
		nil,
	))

	// Yaka
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Yaka,
			common.HexToAddress("0xd45dAff288075952822d5323F1d571e73435E929"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xd45dAff288075952822d5323F1d571e73435E929"), solidly.FeeFactoryAbi)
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

	// Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OkuSei,
			common.HexToAddress("0x75FC67473A91335B5b8F8821277262a13B38c9b3"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Oku,
				StateMulticall: common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
			},
		),
	)

	// BancorCarbon
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.BancorCarbonSei,
			common.HexToAddress("0xe4816658ad10bF215053C533cceAe3f59e1f1087"),
		),
	)

	// Dragonswap
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.DragonSwapV2,
			common.HexToAddress("0x179D9a5592Bc77050796F7be28058c51cA575df4"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Dragon,
				StateMulticall: common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
			},
		).Disable(
			common.HexToAddress("0xd0a359AA99937e2e94E0077B09D9BE35A8558B57"),
			common.HexToAddress("0x2C61Ccd2E478F6b0d1B6D89C1A168414391Fc556"),
		),
	)

	// Sailor
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Sailor,
			common.HexToAddress("0xA51136931fdd3875902618bF6B3abe38Ab2D703b"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Sailor,
				StateMulticall:      common.HexToAddress("0xA9f983a0D33a6Fa782ddD29C93649F7D65dF4DD9"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		).Disable(
			common.HexToAddress("0x038aaC60E1D17CE2229812ECA8eE7800214BaFFc"),
			common.HexToAddress("0x25178e744D1E7EAdDAd134866A84884A7E5EE56b"),
		),
	)

	// YakaV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.YakaV3,
		common.HexToAddress("0xEdbBc263C74865e67C6b16F47740Fa3901b95Ae1"),
		algebra.Config{
			Variant:        variant.Yaka,
			StateMulticall: common.HexToAddress("0x073363532c12A07605a1D0df7A6bFe0dDD8D1F6d"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	// KuraSwapV2
	// ctx.MustRegisterFactory(
	// 	solidly.NewSolidlyLikeProtocolFactory(
	// 		ctx,
	// 		name.KuraSwapV2,
	// 		common.HexToAddress("0xAEbdA18889D6412E237e465cA25F5F346672A2eC"),
	// 		&solidly.Fee{
	// 			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
	// 				mc := multicall.NewContract(pool, solidly.FeePoolAbi)
	// 				return []*multicall.ContractCall{mc.Call("fee")}
	// 			},
	// 			Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
	// 				fn := result[0].(*big.Int)
	// 				return []*big.Int{fn.Div(fn, big.NewInt(100))}, solidly.DefaultFeeDenominator
	// 			},
	// 		},
	// 		solidly.SolidlyFactoryAbi,
	// 	),
	// )
	// ctx.MustRegisterFactory(
	// 	uniswap.NewUniswapV3ProtocolFactory(
	// 		ctx,
	// 		name.KuraSwapV3,
	// 		common.HexToAddress("0xd0c54c480fD00DDa4DF1BbE041A6881f2F09111e"),
	// 		[]uint64{1, 5, 10, 50, 100, 200},
	// 		uniswap.SolidlyV3FactoryAbi,
	// 		uniswap.V3Config{
	// 			Variant:        variant.KuraSwap,
	// 			StateMulticall: common.HexToAddress("0xAF33c18B345020b47485265cD2F09866E9C692e7"),
	// 			Fee: &uniswap.Fee{
	// 				NumeratorCall: func(pool common.Address) *multicall.ContractCall {
	// 					mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
	// 					return mc.Call("fee")
	// 				},
	// 				Normalizer: func(fee any) *big.Int {
	// 					return fee.(*big.Int)
	// 				},
	// 			},
	// 		},
	// 	).Disable(
	// 		common.HexToAddress("0x5bCc74E20b275D626BBCCB6ceAAc8e4EC52bc732"),
	// 	),
	// )

	// Splashing
	ctx.MustRegisterFactory(staking.NewSpSeiWrapperFactory(
		ctx,
		name.Splashing,
		common.HexToAddress("0x151669B501b561a52ad95574603AD52546F46Bf4"),
		token.EtherOnChain(ctx.ChainId()),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xC257361320F4514D91c05F461006CE6a0300E2d2"), 18), // spSEI
	))
	// USDr

	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.USDrSei,
			common.HexToAddress("0x7b90821232074285a9ee9bee868bcc36231f8e32"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.USDrSei,
			token.NewPartialToken(chain.Sei, common.HexToAddress("0x53FdD705873d8259d6d179901FC3fdcB5339f921"), 18), // USDr
			token.NewPartialToken(chain.Sei, common.HexToAddress("0xc0029b98f09c9062056c14c0329d3a114a098617"), 18), // sUSDr
		),
	)
}
