package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerMetisFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Metis, nil))

	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(
		ctx,
		name.Wmetis,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x71802e8F394BB9d05a1b8E9d0562917609FD7325"), 18),
	))

	// Netswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Netswap,
		common.HexToAddress("0x70f51d68D16e8f9e418441280342BD43AC9Dff9f"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000}, // TODO feeRate function
		uniswap.UniswapV2FactoryAbi,
	))

	// Hercules
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(
		ctx,
		name.WmetisHercules,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x75cb093E4D61d2A2e65D8e0BBb01DE8d89b53481"), 18),
	))
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Hercules,
		common.HexToAddress("0xC5BfA92f27dF36d268422EE314a1387bB5ffB06A"),
		algebra.Config{
			Variant:             variant.Hercules,
			StateMulticall:      common.HexToAddress("0xba6c1933235fECa781fe896562895AdB59dedb8C"),
			StateMulticallAbi:   algebra.V19StateMulticallAbi,
			StatePoolNormalizer: algebra.AlgebraV19StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// HerculesV2
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.HerculesV2,
		common.HexToAddress("0xF38E7c7f8eA779e8A193B61f9155E6650CbAE095"),
		solidly.CamelotFactoryAbi,
	))

	// Wagmi
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Wagmi,
			common.HexToAddress("0x8112E18a34b63964388a3B2984037d6a2EFE5B8A"),
			append(uniswap.DefaultV3Fees, 1500),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Wagmi,
				StateMulticall: common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
			},
		),
	)

	// Tethys
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.Tethys,
		common.HexToAddress("0xD2032462fd8A45C4BE8F5b90DE25eE3631ec1c2C"),
		gambit.V1VariantDefault,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x71802e8F394BB9d05a1b8E9d0562917609FD7325"), 18),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xEA32A96608495e54156Ae48931A7c20f0dcc1a21"), 6),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x420000000000000000000000000000000000000A"), 18),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd1F0A4E5444EEd0fbcd6624DCef7Ef33043E6168"), 18),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x433E43047B95cB83517abd7c9978Bdf7005E9938"), 8),
	))

	// Elk
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ElkMetis,
		common.HexToAddress("0xfbb4E52FEcc90924c79F980eb24a9794ae4aFFA4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
}
