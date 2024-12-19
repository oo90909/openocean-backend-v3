package registrar

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerSonicFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Ws, nil))

	// Equalizer
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactoryWithVariant(
			ctx,
			name.EqualizerSonic,
			common.HexToAddress("0xDDD9845Ba0D8f38d3045f804f67A1a8B9A528FcC"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xDDD9845Ba0D8f38d3045f804f67A1a8B9A528FcC"), solidly.FeeFactoryAbi)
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

	// SilverSwap
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.SilverSwap,
		common.HexToAddress("0xb860200BD68dc39cEAfd6ebb82883f189f4CdA76"),
		algebra.Config{
			Variant:             variant.SpiritSwapV3,
			StateMulticall:      common.HexToAddress(""),
			StateMulticallAbi:   algebra.SpiritV3StateMultciallAbi,
			StatePoolNormalizer: algebra.SpiritV3StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	//MetropolisV1
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MetropolisV1,
		common.HexToAddress("0x1570300e9cFEC66c9Fb0C8bc14366C86EB170Ad0"),
		&uniswap.Fee{
			Numerator:   300,
			Denominator: 100000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("feeAmount")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	//Metropolis
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.Metropolis,
		common.HexToAddress("0x39D966c1BaFe7D3F1F53dA4845805E15f7D6EE43"),
		common.HexToAddress(""),
		[]uint64{1, 2, 5, 10, 15, 20, 25, 30, 50, 100},
	))

	// SpookySwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SpookySwapSonic,
		common.HexToAddress("0xEE4bC42157cf65291Ba2FE839AE127e3Cc76f741"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SpookyV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SpookyV3Sonic,
			common.HexToAddress("0x3D91B700252e0E3eE7805d12e048a988Ab69C8ad"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SpookyV3,
				StateMulticall: common.HexToAddress(""),
			},
		),
	)

	// Wagmi
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.WagmiSonic,
			common.HexToAddress("0x56CFC796bC88C9c7e1b38C2b0aF9B7120B079aef"),
			append(uniswap.DefaultV3Fees, 1500),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Wagmi,
				StateMulticall: common.HexToAddress(""),
			},
		),
	)

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Sonic,
			common.HexToAddress("0xcb2436774C3e191c85056d248EF4260ce5f27A9D"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress(""),
			},
		),
	)

}
