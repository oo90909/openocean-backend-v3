package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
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
				Variant:        variant.Spark,
				StateMulticall: common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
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

	// EnosysDex V3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.EnosysDexV3,
			common.HexToAddress("0x17AA157AC8C54034381b840Cb8f6bf7Fc355f0de"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Enosys,
				StateMulticall: common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
			},
		),
	)

	// SparkDexV4
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SparkDexV4,
		common.HexToAddress("0x805488DaA81c1b9e7C5cE3f1DCeA28F21448EC6A"),
		algebra.Config{
			Variant:        variant.SparkV4,
			StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
			FlatTicks:      true,
		},
	))
}
