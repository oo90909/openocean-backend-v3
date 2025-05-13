package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerApeFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wape, nil))

	// Saru
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Saru,
		common.HexToAddress("0x57bfFa72db682f7eb6C132DAE03FF36bBEB0c459"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// CamelotV2
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.CamelotApe,
		common.HexToAddress("0x7d8c6B58BA2d40FC6E34C25f9A488067Fe0D2dB4"),
		solidly.CamelotFactoryAbi,
	))

	// CamelotV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.CamelotV3Ape,
		common.HexToAddress("0x10aA510d94E094Bd643677bd2964c3EE085Daffc"),
		algebra.Config{
			Variant:             variant.CamelotV3,
			StateMulticall:      common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
			StateMulticallAbi:   algebra.V19StateMulticallAbi,
			StatePoolNormalizer: algebra.AlgebraV19StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

}
