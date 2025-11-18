package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/name"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/syncswap"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wombat"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var lineaTokens = map[string]token.Token{
	"usdc": token.NewPartialToken(chain.Linea, common.HexToAddress("0x176211869cA2b568f2A7D4EE941E073a821EE1ff"), 6),
	"usdt": token.NewPartialToken(chain.Linea, common.HexToAddress("0xA219439258ca9da29E9Cc4cE5596924745e12B93"), 6),
	"dai":  token.NewPartialToken(chain.Linea, common.HexToAddress("0x4AF15ec2A0BD43Db75dd04E62FAA3B8EF36b00d5"), 18),
}

func registerLineaFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethLinea, nil))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiLinea,
		common.HexToAddress("0x45e5F26451CDB01B0fA1f8582E0aAD9A6F27C218"),
		common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
		izumi.ExtendedFees,
	))

	// Horizon
	// ctx.MustRegisterFactory(
	// 	kyber.NewVariantKyberElasticProtocolFactory(
	// 		ctx,
	// 		name.Horizon,
	// 		common.HexToAddress("0x9Fe607e5dCd0Ea318dBB4D8a7B04fa553d6cB2c5"),
	// 		common.HexToAddress("0x6dd434082EAB5Cd134B33719ec1FF05fE985B97b"),
	// 		[]uint64{8, 10, 40, 300, 1000},
	// 		variant.Horizon,
	// 	),
	// )

	// Echo
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Echo,
		common.HexToAddress("0x6D1063F2187442Cc9adbFAD2f55A96B846FCB399"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// LynexFusion
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.LynexFusion,
		common.HexToAddress("0x622b2c98123D303ae067DB4925CD6282B3A08D0F"),
		algebra.Config{
			Variant:        variant.Lynex,
			StateMulticall: common.HexToAddress("0x1E82AD8A12068A85fCb96368463B434e77b21201"),
			FlatTicks:      true,
		},
	))

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3Linea,
			common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x6d8e9Bd8f845F51a224E216B6Dd25D5e593D8dD3"),
			},
		),
	)

	// KyberSwap
	ctx.MustRegisterFactory(
		kyber.NewKyberSwapProtocolFactory(
			ctx,
			name.KyberSwapLinea,
			common.HexToAddress("0x1c758aF0688502e49140230F6b0EBd376d429be5"),
		),
	)

	// Metavault
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MetavaultLinea,
		common.HexToAddress("0xCc570Ec20eCB62cd9589FA33724514BDBc98DC7E"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.MetavaultLinea,
			common.HexToAddress("0x9367c561915f9D062aFE3b57B18e30dEC62b8488"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Metavault,
				StateMulticall: common.HexToAddress("0x6d8e9Bd8f845F51a224E216B6Dd25D5e593D8dD3"),
			},
		),
	)

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2Linea,
		common.HexToAddress("0x02a84c1b3BBD7401a5f7fa98a384EBC70bB5749E"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// PancakeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.PancakeV3Linea,
			common.HexToAddress("0x0BFbCF9fa4f9C56B0F40a671Ad40E0805A091865"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.PancakeV3,
				StateMulticall:      common.HexToAddress("0xb5D99A61a5d34E3EDfEea052483f49F7a922e248"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// LynexV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.LynexV2,
			common.HexToAddress("0xBc7695Fd00E3b32D08124b7a4287493aEE99f9ee"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xBc7695Fd00E3b32D08124b7a4287493aEE99f9ee"), solidly.FeeFactoryAbi)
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
			common.HexToAddress("0x79B2593E1e8fF882A6F26bC2cb4854b68751887d"),
			common.HexToAddress("0xba4BeCDB0394d3db69BcA50f70caCB7d2BAB0Ea9"),
		),
	)

	// Nile
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Nile,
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

	// NileCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.NileCL,
			common.HexToAddress("0xAAA32926fcE6bE95ea2c51cB4Fcb60836D320C42"),
			append(uniswap.DefaultV3Fees, 250),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Pharaoh,
				StateMulticall: common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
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

	// SyncSwapClassic
	ctx.MustRegisterFactory(syncswap.NewSyncSwapClassicProtocolFactory(
		ctx,
		name.SyncSwapClassicLinea,
		common.HexToAddress("0x37BAc764494c8db4e54BDE72f6965beA9fa0AC2d"),
		common.HexToAddress("0x7160570BB153Edd0Ea1775EC2b2Ac9b65F1aB61B"),
	))

	// SyncSwapStable
	ctx.MustRegisterFactory(syncswap.NewSyncSwapStableProtocolFactory(
		ctx,
		name.SyncSwapStableLinea,
		common.HexToAddress("0xE4CF807E351b56720B17A59094179e7Ed9dD3727"),
		common.HexToAddress("0x7160570BB153Edd0Ea1775EC2b2Ac9b65F1aB61B"),
	))

	// VelocoreVolatile
	// ctx.MustRegisterFactory(velocore.NewVelocoreVolatileFactory(
	// 	ctx,
	// 	name.VelocoreVolatile,
	// 	common.HexToAddress("0xBe6c6A389b82306e88d74d1692B67285A9db9A47"),
	// 	common.HexToAddress("0x1d0188c4B276A09366D05d6Be06aF61a73bC7535"),
	// ))

	// VelocoreStable
	// ctx.MustRegisterFactory(
	// 	velocore.NewVelocoreStableProtocolFactory(
	// 		ctx,
	// 		name.VelocoreStable,
	// 		common.HexToAddress("0x1d0188c4B276A09366D05d6Be06aF61a73bC7535"),
	// 		common.HexToAddress("0xaA18cDb16a4DD88a59f4c2f45b5c91d009549e06"),
	// 	).Add(
	// 		common.HexToAddress("0x61cb3a0C59825464474Ebb287A3e7D2b9b59D093"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x7d43AABC515C356145049227CeE54B608342c0ad"), 18),
	// 		lineaTokens["usdc"],
	// 	).Add(
	// 		common.HexToAddress("0x131D56758351C9885862ADA09A6a7071735C83b3"),
	// 		lineaTokens["dai"], lineaTokens["usdt"], lineaTokens["usdc"],
	// 	).Add(
	// 		common.HexToAddress("0x1D312eedd57E8d43bcb6369E4b8f02d3C18AAf13"),
	// 		lineaTokens["usdc"],
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3F006B0493ff32B33be2809367F5F6722CB84a7b"), 6),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB30e7A2E6f7389cA5dDc714Da4c991b7A1dCC88e"), 6),
	// 	).Add(
	// 		common.HexToAddress("0x3ed94458E1C64359472F3e12592E3B64dAEDf24F"),
	// 		lineaTokens["usdc"],
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb20116eE399f15647BB1eEf9A74f6ef3b58bc951"), 18),
	// 	).Add(
	// 		common.HexToAddress("0x82407468Da3c5dF510Ac460bd74684b8D876D88D"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x894134a25a5faC1c2C26F1d8fBf05111a3CB9487"), 18),
	// 	),
	// )

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Linea,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x7e1996945eA8866DE873179DC1677E93A4380107"),
	))

	// Vooi
	ctx.MustRegisterFactory(
		wombat.NewVooiProtocolFactory(
			ctx,
			name.Vooi,
			common.HexToAddress("0x00F86E7076895C1598ad0b9Ee8caBA6F008a3F98"), // pool implementation
		).Add(
			common.HexToAddress("0xBc7f67fA9C72f9fcCf917cBCEe2a50dEb031462A"),
			lineaTokens["usdc"], lineaTokens["usdt"], lineaTokens["dai"],
		),
	)

	// XFai
	ctx.MustRegisterFactory(uniswap.NewXFaiProtocolFactory(
		ctx,
		name.XFai,
		common.HexToAddress("0xa5136eAd459F0E61C99Cec70fe8F5C24cF3ecA26"),
		common.HexToAddress("0x8D58ee2D23f7920eA32e534aAD8d6753c88bc01A"),
	))

	// SyncSwapAquaV2.1
	ctx.MustRegisterFactory(syncswap.NewSyncSwapAquaProtocolFactory(
		ctx,
		name.SyncSwapAquaV21Linea,
		common.HexToAddress("0x1080EE857D165186aF7F8d63e8ec510C28A6d1Ea"),
		common.HexToAddress("0x45b3200D691AaFD19Ebf48208F7daF8401681301"),
	))

	// Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OkuLinea,
			common.HexToAddress("0x31FAfd4889FA1269F7a13A66eE0fB458f27D72A9"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Oku,
				StateMulticall: common.HexToAddress("0x6d8e9Bd8f845F51a224E216B6Dd25D5e593D8dD3"),
			},
		),
	)

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkLinea,
		common.HexToAddress("0xfbb4E52FEcc90924c79F980eb24a9794ae4aFFA4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightLinea,
			common.HexToAddress("0x7cb1B38591021309C64f451859d79312d8Ca2789"),
			lineaTokens["usdc"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB79DD08EA68A908A97220C76d19A6aA9cBDE4376"), 6),
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightLinea,
			common.HexToAddress("0x2602848d8eB53aa9bff5b41B38656439C15Dc72A"),
			lineaTokens["usdt"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1E1F509963A6D33e169D9497b11c7DbFe73B7F13"), 6),
		),
	)

	// EtherexV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.EtherexV2,
			common.HexToAddress("0xC0b920f6f1d6122B8187c031554dc8194F644592"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, solidly.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("fee")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, big.NewInt(1_000_000)
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)
	// Etherex
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Etherex,
			common.HexToAddress("0xAe334f70A7FC44FCC2df9e6A37BC032497Cf80f1"),
			[]uint64{1, 5, 10, 50, 100, 200},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.RamsesV3,
				StateMulticall: common.HexToAddress("0xbdC0adF2107DeB61Bfacd5F4e00303F36B837d86"),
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

	//renzo
	ctx.MustRegisterFactory(
		staking.NewrenzoLineaProtocolFactory(
			ctx,
			name.RenzoLinea,
			token.EtherOnChain(ctx.ChainId()),
			token.NewPartialToken(chain.Linea, common.HexToAddress("0x2416092f143378750bb29b79eD961ab195CcEea5"), 18), //ezeth
			common.HexToAddress("0x657eaC5Dc9e0DAe2E949391377708ACb896b2999"),                                         //proxy
		),
	)
}
