package registrar

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/ambient"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/syncswap"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerScrollFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethScroll, nil))

	// SyncSwapClassic
	ctx.MustRegisterFactory(syncswap.NewSyncSwapClassicProtocolFactory(
		ctx,
		name.SyncSwapClassicScroll,
		common.HexToAddress("0x37BAc764494c8db4e54BDE72f6965beA9fa0AC2d"),
		common.HexToAddress("0x7160570BB153Edd0Ea1775EC2b2Ac9b65F1aB61B"),
	))

	// SyncSwapStable
	ctx.MustRegisterFactory(syncswap.NewSyncSwapStableProtocolFactory(
		ctx,
		name.SyncSwapStableScroll,
		common.HexToAddress("0xE4CF807E351b56720B17A59094179e7Ed9dD3727"),
		common.HexToAddress("0x7160570BB153Edd0Ea1775EC2b2Ac9b65F1aB61B"),
	))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiScroll,
		common.HexToAddress("0x8c7d3063579BdB0b90997e18A770eaE32E1eBb08"),
		common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
		izumi.ExtendedFees,
	))

	// Metavault
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MetavaultScroll,
		common.HexToAddress("0xCc570Ec20eCB62cd9589FA33724514BDBc98DC7E"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.MetavaultV3Scroll,
			common.HexToAddress("0x9367c561915f9D062aFE3b57B18e30dEC62b8488"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Metavault,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
			},
		),
	)

	// Zebra
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Zebra,
		common.HexToAddress("0xa63eb44c67813cad20A9aE654641ddc918412941"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// ZebraV2
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ZebraV2,
			common.HexToAddress("0x96a7F53f7636c93735bf85dE416A4Ace94B56Bd9"),
			[]uint64{500, 3000, 10000},
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Zebra,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
			},
		),
	)

	// Keller
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Keller,
			common.HexToAddress("0xbc83f7dF70aE8A3e4192e1916d9D0F5C2ee86367"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xbc83f7dF70aE8A3e4192e1916d9D0F5C2ee86367"), solidly.FeeFactoryAbi)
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

	// KellerV3
	// ctx.MustRegisterFactory(
	// 	uniswap.NewUniswapV3ProtocolFactory(
	// 		ctx,
	// 		name.KellerV3,
	// 		common.HexToAddress("0x952aC46B2586737df679e836d9B980E43E12B2d8"),
	// 		uniswap.DefaultV3Fees,
	// 		uniswap.UniswapV3FactoryAbi,
	// 		uniswap.V3Config{
	// 			Variant:        variant.Keller,
	// 			StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
	// 		},
	// 	),
	// )

	// SyncSwapAquaV2.1
	ctx.MustRegisterFactory(syncswap.NewSyncSwapAquaProtocolFactory(
		ctx,
		name.SyncSwapAquaV21Scroll,
		common.HexToAddress("0x87aeb51d606056F48D241C4072f55ACd9D937018"),
		common.HexToAddress("0xdfB26ACd0C1754194b0FbC9BCA681c4321132611"),
	))

	// Nuri
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Nuri,
			common.HexToAddress("0xAAA16c016BF556fcD620328f0759252E29b1AB57"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xAAA16c016BF556fcD620328f0759252E29b1AB57"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("pairFee", pool)}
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
			name.Nuri,
			common.HexToAddress("0xAAA32926fcE6bE95ea2c51cB4Fcb60836D320C42"),
			append(uniswap.DefaultV3Fees, 250),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.RamsesV2,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
						return mc.Call("currentFee")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// MaverickV2
	ctx.MustRegisterFactory(
		maverick.NewMaverickV2ProtocolFactory(
			ctx,
			name.MaverickV2Scroll,
			common.HexToAddress("0x0A7e848Aca42d879EF06507Fca0E7b33A0a63c1e"),
			common.HexToAddress("0x6A9EB38DE5D349Fe751E0aDb4c0D9D391f94cc8D"),
		).Disable(
			common.HexToAddress("0x1E2be58f57A0c73A8cD896366E274BADe8366aab"),
			common.HexToAddress("0xd96e79799554Af8a79a7B5b2F9806F4C8b4d4C00"),
			common.HexToAddress("0x6FcdE5589aAF3AF6f07989F7411Ddd82312D150f"),
		),
	)

	// Tokan
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Tokan,
			common.HexToAddress("0x92aF10c685D2CF4CD845388C5f45aC5dc97C5024"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, solidly.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("pairFee")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					numerator := new(big.Int).Set(result[0].(*big.Int))
					return []*big.Int{numerator.Div(numerator, constants.BigPows[13])}, constants.BigPows[5]
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3Scroll,
			common.HexToAddress("0x46B3fDF7b5CDe91Ac049936bF0bDb12c5d22202e"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
			},
		),
	)

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Scroll,
			common.HexToAddress("0x70C62C8b8e801124A4Aa81ce07b637A3e83cb919"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
			},
		),
	)

	// Ambient
	ctx.MustRegisterFactory(ambient.NewAmbientProtocolFactory(
		ctx,
		name.AmbientScroll,
		common.HexToAddress("0xaaaaAAAACB71BF2C8CaE522EA5fa455571A74106"),
		common.HexToAddress("0x62223e90605845Cf5CC6DAE6E0de4CDA130d6DDf"),
	))

	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Honeypop,
			common.HexToAddress("0x1d25AF2b0992bf227b350860Ea80Bad47382CAf6"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Honeypop,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
			},
		),
	)

	// weETH
	ctx.MustRegisterFactory(
		staking.NewEtherfiL2ProtocolFactory(
			ctx,
			name.WeETHScroll,
			common.HexToAddress("0x750cf0fd3bc891D8D864B732BC4AD340096e5e68"),
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x01f0a31698C4d065659b9bdC21B3610292a1c506"), 18), // weETH
		),
	)

}
