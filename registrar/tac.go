package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var tacTokens = map[string]token.Token{
	"uniBTC": token.NewPartialToken(chain.Tac, common.HexToAddress("0xF9775085d726E782E83585033B58606f7731AB18"), 8),  //uniBTC
	"weth":   token.NewPartialToken(chain.Tac, common.HexToAddress("0x61D66bC21fED820938021B06e9b2291f3FB91945"), 18), //WETH
	"ton":    token.NewPartialToken(chain.Tac, common.HexToAddress("0xb76d91340F5CE3577f0a056D29f6e3Eb4E88B140"), 9),  //TON
	"cbBTC":  token.NewPartialToken(chain.Tac, common.HexToAddress("0x7048c9e4aBD0cf0219E95a17A8C6908dfC4f0Ee4"), 8),  //cbBTC
	"usdt":   token.NewPartialToken(chain.Tac, common.HexToAddress("0xAF988C3f7CB2AceAbB15f96b19388a259b6C438f"), 6),  //USDT
}

func registerTacFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wtac, nil))

	// BancorCarbon
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.BancorCarbonTac,
			common.HexToAddress("0xA4682A2A5Fe02feFF8Bd200240A41AD0E6EaF8d5"),
		),
	)

	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Snap,
		common.HexToAddress("0x10253594A832f967994b44f33411940533302ACb"),
		algebra.Config{
			Variant:        variant.Snap,
			StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	registerTacCurves(ctx)
}

func registerTacCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Tac)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveTac,
			common.HexToAddress("0x5aEa9aaDd0974e8914229a23699bB6b343c97B09"), // factory
		).AddNg(
			common.HexToAddress("0x330f1b8877ed07950448ddece9803cf9295f39f8"),
			tacTokens["uniBTC"],
			tacTokens["cbBTC"],
		).AddNg(
			common.HexToAddress("0xA554ffaF67627d00f25397896F23e816eE89b115"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaE4EFbc7736f963982aACb17EFA37fCBAb924cB3"), 18), //solvBTC
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xc99F5c922DAE05B6e2ff83463ce705eF7C91F077"), 18), //xsolvBTC
		).AddNg(
			common.HexToAddress("0x51178ce64e2518A9a9347a15157d0a5a54b9B7a1"),
			tacTokens["uniBTC"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4CBE838E2BD3B46247f80519B6aC79363298aa09"), 8), //satUniBTC
		).AddNg(
			common.HexToAddress("0x2f5febca5530676a609cd125954c44aab4cd1c48"),
			tacTokens["uniBTC"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe82dbD543FD729418613d68Cd1E8FC67b0f46E31"), 18), //M-BTC
		).AddNg(
			common.HexToAddress("0x1635d9ae7b8ef28b0aa9630a9f0a75160bd677ef"),
			tacTokens["weth"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xAf368c91793CB22739386DFCbBb2F1A9e4bCBeBf"), 18), //wstETH
		).AddNg(
			common.HexToAddress("0x9c15dc1c8991e852ceaf623b30162a98a1c83f3d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xecAc9C5F704e954931349Da37F60E39f515c11c1"), 8), //LBTC
			tacTokens["cbBTC"],
		).AddNg(
			common.HexToAddress("0xc25708ea0e8abe67a08ec39aef0dada3a25dd708"),
			tacTokens["weth"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x37D6382B6889cCeF8d6871A8b60E667115eDDBcF"), 18), //pufETH
		).AddNg(
			common.HexToAddress("0x76e28170713659bf213bd985e39c3729f9618d4c"),
			tacTokens["weth"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5448BBf60Ee2edBCd32F032f3294982f4ad1119e"), 18), //wrsETH
		).AddNg(
			common.HexToAddress("0x93DD63B4D8FD8F086ab70c71e0a160aaeddad26B"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb1b385542B6E80F77B94393Ba8342c3Af699f15c"), 18), //USR
			tacTokens["usdt"],
		).AddNg(
			common.HexToAddress("0x24894f0c4f80837d61ca21730a75fa216fed7200"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x51A30E647D33A044967FA3DBb04d6ED6F45455F6"), 18), //USN
			tacTokens["usdt"],
		).AddNg(
			common.HexToAddress("0x1436e4ca2c687335b7c5e1b446ae532b9e287160"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5Ced7F73B76A555CCB372cc0F0137bEc5665F81E"), 18), //sUSN
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x51A30E647D33A044967FA3DBb04d6ED6F45455F6"), 18), //USN
		).AddNg(
			common.HexToAddress("0xa8be149f69c23469b51891530107e282ea0dd49d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9bB6983Ca454320BD8691409690B4FCCD489EE96"), 18), //USD0
			tacTokens["usdt"],
		).AddNg(
			common.HexToAddress("0x51d701d23e1e6a58202694352e486b3614b75946"),
			tacTokens["ton"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD44F691aeD69fe43180B95b6F82f89c18Fb93094"), 9), //tsTON
		).AddNg(
			common.HexToAddress("0x3e3D5E3c098D1576112AF93598D7C55F895f83fF"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6bedE1c6009a78c222D9BDb7974bb67847fdB68c"), 18), //USBD
			tacTokens["usdt"],
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Tac,
			common.HexToAddress("0xa17b39BF1c2FE776Af38a999bE7Bb7bEa737a6EC"),
		).AddWithConfig(
			common.HexToAddress("0xaad47973427b39be737c1154f50dd6595083fa88"),
			[]token.Token{
				tacTokens["usdt"],
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
			},
			curve.V2Config{Gas: 500_000, PoolToken: common.HexToAddress("0xaad47973427b39be737c1154f50dd6595083fa88")},
		).AddWithConfig(
			common.HexToAddress("0x80ff7ca41a709bbd28252e2fb21ce47772bb1779"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9bB6983Ca454320BD8691409690B4FCCD489EE96"), 18), //USD0
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1791BAff6a5e2F2A1340e8B7C1EA2B0c1E2DD1ea"), 18), //USD0++
			},
			curve.V2Config{Gas: 180_000, PoolToken: common.HexToAddress("0x80ff7ca41a709bbd28252e2fb21ce47772bb1779")},
		).AddWithConfig(
			common.HexToAddress("0xe5948a817d7a061a0ef40128e91379046da1009e"),
			[]token.Token{
				tacTokens["usdt"],
				tacTokens["cbBTC"],
			},
			curve.V2Config{Gas: 190_000, PoolToken: common.HexToAddress("0xe5948a817d7a061a0ef40128e91379046da1009e")},
		).AddWithConfig(
			common.HexToAddress("0xE9973C24945CB4B4e87DbEe6908DB5E07484113D"),
			[]token.Token{
				tacTokens["usdt"],
				tacTokens["weth"],
			},
			curve.V2Config{Gas: 170_000, PoolToken: common.HexToAddress("0xE9973C24945CB4B4e87DbEe6908DB5E07484113D")},
		).AddWithConfig(
			common.HexToAddress("0x52297F3E1F099dA7f4fc0A66Bc8732016aB3F9b1"),
			[]token.Token{
				tacTokens["usdt"],
				tacTokens["ton"],
			},
			curve.V2Config{Gas: 181_000, PoolToken: common.HexToAddress("0x52297F3E1F099dA7f4fc0A66Bc8732016aB3F9b1")},
		).AddWithConfig(
			common.HexToAddress("0xed0CDC6363222eF823eF44d30B57f76CF980c368"),
			[]token.Token{
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
				tacTokens["ton"],
			},
			curve.V2Config{Gas: 180_000, PoolToken: common.HexToAddress("0xed0CDC6363222eF823eF44d30B57f76CF980c368")},
		).AddWithConfig(
			common.HexToAddress("0xc8228fcf835e020fd33262fd3ea720bc799c8783"),
			[]token.Token{
				tacTokens["ton"],
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x27e4Ade13d78Aad45bea31D448f5504031e4871E"), 18), //WIF
			},
			curve.V2Config{Gas: 180_000, PoolToken: common.HexToAddress("0xc8228fcf835e020fd33262fd3ea720bc799c8783")},
		),
	)
}
