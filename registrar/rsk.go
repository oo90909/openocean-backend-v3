package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerRootstockFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wrbtc, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapRsk,
		common.HexToAddress("0xB45e53277a7e0F1D35f2a77160e91e25507f1763"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3Rsk,
			common.HexToAddress("0x46B3fDF7b5CDe91Ac049936bF0bDb12c5d22202e"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
			},
		),
	)

	// Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OkuRsk,
			common.HexToAddress("0xaF37EC98A00FD63689CF3060BF3B6784E00caD82"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Oku,
				StateMulticall: common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
			},
		).Disable(
			common.HexToAddress("0xB2F82FE9B7499D7502C0fe20dbEbB4b53EfE07c0"),
		),
	)

	// Sovryn
	ctx.MustRegisterFactory(bancor.NewSovrynProtocolFactory(
		ctx,
		name.Sovryn,
		common.HexToAddress("0x31A0f8400c75D52FdB413372233f28E3BDFb1c06"),
		common.HexToAddress("0x98ace08d2b759a265ae326f010496bcd63c15afc"),
		common.HexToAddress("0x2bEE6167f91d10Db23252e03dE039dA6B9047D49"),
		common.HexToAddress("0x0659189848da6C3124Df1E3E56b08817F171F8Ab"),
		token.EtherOnChain(ctx.ChainId()),
	))

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkRsk,
		common.HexToAddress("0x69D10bc18cD588A4b70F836a471D4e9C2FD86092"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
}
