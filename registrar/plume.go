package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/ambient"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerPlumeFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wplume, nil))

	// Rooster
	ctx.MustRegisterFactory(maverick.NewMaverickV2ProtocolFactory(
		ctx,
		name.Rooster,
		common.HexToAddress("0x056A588AfdC0cdaa4Cab50d8a4D2940C5D04172E"),
		common.HexToAddress("0xBf0D89E67351f68a0a921943332c5bE0f7a0FF8A"),
	))

	// Ambient
	ctx.MustRegisterFactory(ambient.NewAmbientProtocolFactory(
		ctx,
		name.AmbientPlume,
		common.HexToAddress("0xAaAaAAAA81a99d2a05eE428eC7a1d8A3C2237D85"),
		common.HexToAddress("0x62223e90605845Cf5CC6DAE6E0de4CDA130d6DDf"),
	))

	// RoosterV2
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.RoosterV2,
		common.HexToAddress("0x1eB9822d5176C88B1d4eec353fa956C896D77Df9"),
		algebra.Config{
			Variant:        variant.Rooster,
			StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	registerPlumeCurves(ctx)
}

func registerPlumeCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Plume)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurvePlume,
			common.HexToAddress("0x5aEa9aaDd0974e8914229a23699bB6b343c97B09"), // factory
		).AddNg(
			common.HexToAddress("0xc25708EA0E8ABe67A08eC39AEF0dAdA3a25dD708"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1271656F45e251f588847721BA2C561dd1F0223F"), 18), //deUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6),  //pUSD
		).AddNg(
			common.HexToAddress("0xe1c93c26393330116163539402C9434F878aF86D"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x11113Ff3a60C2450F4b22515cB760417259eE94B"), 6), //nBASIS
		).AddNg(
			common.HexToAddress("0x9d1f8C6A86feA1bA60b837dd97C34F7dB178352d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4772D2e014F9fC3a820C444e3313968e9a5C8121"), 18), //yUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6),  //pUSD
		).AddNg(
			common.HexToAddress("0x8ADE2BD877813B807bcf7835734aA7B310B6a507"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x593cCcA4c4bf58b7526a4C164cEEf4003C6388db"), 6), //nALPHA
		).AddNg(
			common.HexToAddress("0xdD0b960b7B2e1bc592C2919e3a16A6E4f1b73A5a"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA5f78B2A0Ab85429d2DfbF8B60abc70F4CeC066c"), 6), //nCREDIT
		).AddNg(
			common.HexToAddress("0x26BECE28f4Cc08730D7b1C103a0a3cE13DAa5968"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE72Fe64840F4EF80E3Ec73a1c749491b5c938CB9"), 6), //nTBILL
		).AddNg(
			common.HexToAddress("0x2124959EEd1331A0a0E527e16CDa06E7068a7854"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x78adD880A697070c1e765Ac44D65323a0DcCE913"), 6), //USDC.e
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Plume,
			common.HexToAddress("0xa17b39BF1c2FE776Af38a999bE7Bb7bEa737a6EC"),
		).AddWithConfig(
			common.HexToAddress("0x287ff3396837384b2DB3B53bA541be6Bd62906C1"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6),  //pUSD
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaFB068838136358CFa6B54BEa580B86DF70BBA7f"), 18), //esBTC
			},
			curve.V2Config{Gas: 240_000, PoolToken: common.HexToAddress("0x287ff3396837384b2DB3B53bA541be6Bd62906C1")},
		).AddWithConfig(
			common.HexToAddress("0xceaF9A74CB507206608d0c7FeC23A3dCd47f2c6c"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
			},
			curve.V2Config{Gas: 260_000, PoolToken: common.HexToAddress("0xceaF9A74CB507206608d0c7FeC23A3dCd47f2c6c")},
		).AddWithConfig(
			common.HexToAddress("0xBEa38f5A6601E557Be947253ABe0F37602f31057"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdddD73F5Df1F0DC31373357beAC77545dC5A6f3F"), 6), //pUSD
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2cd3CdB3bd68Eea0d3BE81DA707bC0c8743D7335"), 8), //YBTC.B
			},
			curve.V2Config{Gas: 280_000, PoolToken: common.HexToAddress("0xBEa38f5A6601E557Be947253ABe0F37602f31057")},
		),
	)
}
