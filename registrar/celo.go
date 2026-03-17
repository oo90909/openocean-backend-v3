package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/mento"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerCeloFactories(ctx protocol.Context) {
	cusd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x765DE816845861e75A25fCA122bb6898B8B1282a"), 18)

	// Ubeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Ubeswap,
		common.HexToAddress("0x62d5b84bE28a183aBB507E125B384122D2C25fAE"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Celo,
			common.HexToAddress("0xAfE208a311B21f13EF87E33A90049fC17A7acDEc"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x07749429d3D9047a966B28a489500325bac9F1b6"),
			},
		),
	)

	// Mobius
	// ctx.MustRegisterFactory(
	// 	nerve.NewNerveProtocolFactory(
	// 		ctx,
	// 		name.Mobius,
	// 		common.HexToAddress("0x59A6AbC89C158ef88d5872CaB4aC3B08474883D9"), // SwapDeployer
	// 		nerve.NerveAbi,
	// 	).Add(
	// 		common.HexToAddress("0xA5037661989789d0310aC2B796fa78F1B01F195D"),
	// 		common.HexToAddress("0xd7Bf6946b740930c60131044bD2F08787e1DdBd4"),
	// 		cusd,
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2A3684e9Dc20B857375EA04235F2F7edBe818FA7"), 6), // USDC
	// 	),
	// )

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveCelo,
			common.HexToAddress("0x5277A0226d10392295E8D383E9724D6E416d6e6C"),
		).Add(
			common.HexToAddress("0xf4cab10dC19695AaCe14b7A16d7705b600ad5F73"),
			cusd,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x37f750B7cC259A2f741AF45294f6a16572CF5cAd"), 6),
		).Add(
			common.HexToAddress("0x32fD7e563c6521Ab4D59CE3277bcfBe3317CFd63"),
			cusd,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x37f750B7cC259A2f741AF45294f6a16572CF5cAd"), 6),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x617f3112bf5397D0467D315cC709EF968D9ba546"), 6),
		).Add(
			common.HexToAddress("0x9Be5da31c7A42d7e045189ac1822D1fA5838e635"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xEB466342C4d449BC9f53A865D5Cb90586f405215"), 6),
			cusd,
		),
	)

	// Mento
	ctx.MustRegisterFactory(mento.NewMentoProtocolFactory(
		ctx,
		name.Mento,
		common.HexToAddress("0x22d9db95E6Ae61c104A7B6F6C78D7993B94ec901"),
		common.HexToAddress("0x777A8255cA72412f0d706dc03C9D1987306B4CaD"),
		common.HexToAddress("0x9380fA34Fd9e4Fd14c06305fd7B6199089eD4eb9"),
	))

	// BancorCarbon
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.BancorCarbonCelo,
			common.HexToAddress("0x6619871118D144c1c28eC3b23036FC1f0829ed3a"),
		),
	)

	// UbeswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UbeswapV3,
			common.HexToAddress("0x67FEa58D5a5a4162cED847E13c2c81c73bf8aeC4"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UbeswapV3,
				StateMulticall: common.HexToAddress("0x07749429d3D9047a966B28a489500325bac9F1b6"),
			},
		),
	)

	// VelodromeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.VelodromeV3Celo,
			common.HexToAddress("0x04625B046C69577EfC40e6c0Bb83CDBAfab5a55F"),
			[]uint64{1, 50, 100, 200, 2000}, // VelodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3,
				StateMulticall: common.HexToAddress("0x2DF12f743052B0446F5a59d420675b8eBAbb8a2f"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0x04625B046C69577EfC40e6c0Bb83CDBAfab5a55F"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// MentoV3
	ctx.MustRegisterFactory(mento.NewMentoV3ProtocolFactory(
		ctx,
		name.MentoV3,
		common.HexToAddress("0xa849b475FE5a4B5C9C3280152c7a1945b907613b"),
		common.HexToAddress("0x4861840C2EfB2b98312B0aE34d86fD73E8f9B6f6"),
	))
}
