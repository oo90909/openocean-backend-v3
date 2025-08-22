package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/name"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/woo"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerMantleFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wmnt, nil))

	// Izumi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiMantle,
		common.HexToAddress("0x45e5F26451CDB01B0fA1f8582E0aAD9A6F27C218"),
		common.HexToAddress("0x8C7Ba8F245aEF3216698087461e05B85483F791f"),
		izumi.ExtendedFees,
	))

	// MerchantMoe
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MerchantMoe,
		common.HexToAddress("0x5bEf015CA9424A7C07B68490616a4C1F094BEdEc"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Velocimeter
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.VelocimeterMantle,
			common.HexToAddress("0x99F9a4A96549342546f9DAE5B2738EDDcD43Bf4C"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x99F9a4A96549342546f9DAE5B2738EDDcD43Bf4C"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee0", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{new(big.Int).Set(result[0].(*big.Int))}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// CleoV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.CleoV2,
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

	// AgniFinance
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.AgniFinance,
			common.HexToAddress("0x25780dc8Fc3cfBD75F33bFDAB65e969b603b2035"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Agni,
				StateMulticall:      common.HexToAddress("0xB45373129B4220160b92bd2320869f44d48eCd01"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// FusionX
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.FusionX,
			common.HexToAddress("0x530d2766D1988CC1c000C8b7d00334c14B69AD71"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.FusionX,
				StateMulticall:      common.HexToAddress("0xB45373129B4220160b92bd2320869f44d48eCd01"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// SwapSicle
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SwapSicleMantle,
		common.HexToAddress("0xc848bc597903b4200b9427a3d7f61e3ff0553913"),
		algebra.Config{
			Variant:        variant.SwapSicle,
			StateMulticall: common.HexToAddress("0x07749429d3D9047a966B28a489500325bac9F1b6"),
			FlatTicks:      true,
		},
	))

	// Cleo
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Cleo,
			common.HexToAddress("0xAAA32926fcE6bE95ea2c51cB4Fcb60836D320C42"),
			append(uniswap.DefaultV3Fees, 250),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Pharaoh,
				StateMulticall: common.HexToAddress("0x10D443594cbE2ECc2574dF8710fFC6a9A2f46c74"),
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

	// MethLab
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.MethLab,
			common.HexToAddress("0x8f140Fc3e9211b8DC2fC1D7eE3292F6817C5dD5D"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Methlab,
				StateMulticall: common.HexToAddress("0xdeC876911cBE9428265af0D12132c52ee8642a99"),
			},
		),
	)

	// MerchantMoeV22
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.MerchantMoeV22,
		common.HexToAddress("0xa6630671775c4EA2743840F9A5016dCf2A104054"),
		common.HexToAddress("0x2d6b88E2B1f8F69c039375fcea4DEB0f5CBe3A71"),
		traderjoe.DefaultBinSteps,
	))

	// Native
	// ctx.MustRegisterFactory(native.NewNativeRfqProtocolFactory(
	// 	ctx,
	// 	name.NativeMantle,
	// 	common.HexToAddress("0xc6f7a7ba5388bFB5774bFAa87D350b7793FD9ef1"),
	// 	"https://newapi.native.org",
	// 	"589a9336226d9847a2e798314245cb11a030746d",
	// ))

	// WooV2
	ctx.MustRegisterFactory(woo.NewWooV2ProtocolFactory(
		ctx,
		name.WooV2Mantle,
		common.HexToAddress("0x5520385bFcf07Ec87C4c53A7d8d65595Dff69FA4"),
		common.HexToAddress("0x86b223E83D2FA43456b433687c8F47A35a9bE24C"),
	))

	// FusionX V2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.FusionXV2,
		common.HexToAddress("0xe5020961fa51ffd3662cdf307def18f9a87cce7c"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Mantle,
			common.HexToAddress("0x0d922Fb1Bc191F64970ac40376643808b4B74Df9"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0xdeC876911cBE9428265af0D12132c52ee8642a99"),
			},
		),
	)

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleMantle,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)
}
