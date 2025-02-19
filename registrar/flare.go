package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerFlareFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wflr, nil))

	// Sparkdex V2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SparkDexV2,
		common.HexToAddress("0x16b619B04c961E8f4F06C10B42FDAbb328980A89"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Sparkdex V3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SparkDexV3,
			common.HexToAddress("0x8A2578d23d4C532cC9A98FaD91C0523f5efDE652"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Kodiak,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)

	// Blazeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Blazeswap,
		common.HexToAddress("0x440602f459D7Dd500a74528003e6A20A46d6e2A6"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// EnosysDex V2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.EnosysDexV2,
		common.HexToAddress("0x28b70f6Ed97429E40FE9a9CD3EB8E86BCBA11dd4"),
		&uniswap.Fee{
			Numerator:   30,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(common.HexToAddress("0x28b70f6Ed97429E40FE9a9CD3EB8E86BCBA11dd4"), uniswap.FeeFactoryAbi)
				return c.Call("feeBase")
			},
			Normalizer: func(fee any) *big.Int { return fee.(*big.Int) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// // EnosysDex V3
	// ctx.MustRegisterFactory(
	// 	uniswap.NewUniswapV3ProtocolFactory(
	// 		ctx,
	// 		name.EnosysDexV3,
	// 		common.HexToAddress("0x17AA157AC8C54034381b840Cb8f6bf7Fc355f0de"),
	// 		uniswap.DefaultV3Fees,
	// 		uniswap.UniswapV3FactoryAbi,
	// 		uniswap.V3Config{
	// 			Variant:        variant.Kodiak,
	// 			StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
	// 		},
	// 	),
	// )

}
