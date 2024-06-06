package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/kyber"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/syncswap"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/velocore"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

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
	ctx.MustRegisterFactory(
		kyber.NewVariantKyberElasticProtocolFactory(
			ctx,
			name.Horizon,
			common.HexToAddress("0x9Fe607e5dCd0Ea318dBB4D8a7B04fa553d6cB2c5"),
			common.HexToAddress("0x6dd434082EAB5Cd134B33719ec1FF05fE985B97b"),
			[]uint64{8, 10, 40, 300, 1000},
			variant.Horizon,
		),
	)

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
			StateMulticall: common.HexToAddress("0x12cfe671e9B186f21d9852D69BDBfe3F8Ac9Ecb1"),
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
				StateMulticall: common.HexToAddress("0x4E6b18217AC75A779262c20B3Cc07050cBe7282B"),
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
				StateMulticall: common.HexToAddress("0x4E6b18217AC75A779262c20B3Cc07050cBe7282B"),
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
				StateMulticall:      common.HexToAddress("0xB45373129B4220160b92bd2320869f44d48eCd01"),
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
				StateMulticall: common.HexToAddress("0x10D443594cbE2ECc2574dF8710fFC6a9A2f46c74"),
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
	ctx.MustRegisterFactory(velocore.NewVelocoreVolatileFactory(
		ctx,
		name.VelocoreVolatile,
		common.HexToAddress("0xBe6c6A389b82306e88d74d1692B67285A9db9A47"),
		common.HexToAddress("0x1d0188c4B276A09366D05d6Be06aF61a73bC7535"),
	))
}
