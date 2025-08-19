package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/ambient"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/maverick"
	"backend.v3/protocol/name"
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
		),
	)

}
