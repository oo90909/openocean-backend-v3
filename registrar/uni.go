package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerUniFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethUni, nil))

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2Uni,
		common.HexToAddress("0x1F98400000000000000000000000000000000002"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Uni,
			common.HexToAddress("0x1F98400000000000000000000000000000000003"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0xfF4a06e3eb9561f4605E5274EA25c13060e60C37"),
			},
		),
	)

	// Dyorswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Dyor,
		common.HexToAddress("0x6c86ab200661512fDBd27Da4Bb87dF15609A2806"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

}
