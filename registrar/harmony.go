package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var harmonyTokens = map[string]token.Token{
	"usdc": token.NewPartialToken(chain.Harmony, common.HexToAddress("0x985458e523db3d53125813ed68c274899e9dfab4"), 6),
	"usdt": token.NewPartialToken(chain.Harmony, common.HexToAddress("0x3c2b8be99c50593081eaa2a724f0b8285f5aba8f"), 6),
	"dai":  token.NewPartialToken(chain.Harmony, common.HexToAddress("0xef977d2f931c1978db5f6747666fa1eacb0d0339"), 18),
	"eth":  token.NewPartialToken(chain.Harmony, common.HexToAddress("0x6983d1e6def3690c4d616b13597a09e6193ea013"), 18),
}

func registerHarmonyFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wone, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapHarmony,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// FoxSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.FoxSwap,
		common.HexToAddress("0xfA53b963A39621126bf45F647F813952cD3c5C66"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// ViperSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ViperSwap,
		common.HexToAddress("0x7D02c116b98d0965ba7B642ace0183ad8b8D2196"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// DeFiKingdoms
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DeFiKingdoms,
		common.HexToAddress("0x9014B937069918bd319f80e8B3BB4A2cf6FAA5F7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Defira
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Defira,
		common.HexToAddress("0xF166939E9130b03f721B0aE5352CCCa690a7726a"),
		&uniswap.Fee{
			Numerator:   30,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return mc.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// Synapase
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.SynapaseHarmony,
			common.HexToAddress("0xd5609cD0e1675331E4Fb1d43207C8d9D83AAb17C"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x3ea9b0ab55f34fb188824ee288ceaefc63cf908e"),
			common.HexToAddress("0xE269abBFAF52b26D2632F55B6b223A5223088B96"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xed2a7edd7413021d440b09d654f3b87712abab66"), 18),
			harmonyTokens["dai"], harmonyTokens["usdc"], harmonyTokens["usdt"],
		// ).Add(
		// 	common.HexToAddress("0x2913e812cf0dcca30fb28e6cac3d2dcff4497688"),
		// 	common.HexToAddress("0x464d121D3cA63cEEfd390D76f19364D3Bd024cD2"),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0b5740c6b4a97f90ef2f0220651cca420b868ffb"), 18),
		// 	harmonyTokens["eth"],
		// ).Add(
		// 	common.HexToAddress("0x00a4f57d926781f62d09bb05ec76e6d8ae4268da"),
		// 	common.HexToAddress("0x02f7D17f126BD54573c8EbAD9e05408A56f46452"),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd9eaa386ccd65f30b77ff175f6b52115fe454fd6"), 18),
		// 	token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb12c13e66ade1f72f71834f2fc5082db8c091358"), 18),
		),
	)

	registerHarmonyCurves(ctx)
}

func registerHarmonyCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Harmony)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveHarmony,
			common.HexToAddress("0x22cdc93F53Ee3F6b8Ad66faD6f98915a5349950E"),
		).Add(
			common.HexToAddress("0xC5cfaDA84E902aD92DD40194f0883ad49639b023"),
			harmonyTokens["dai"], harmonyTokens["usdc"], harmonyTokens["usdt"],
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Harmony,
			common.HexToAddress("0xbabe61887f1de2713c6f97e567623453d3C79f67"),
		).AddMeta(
			common.HexToAddress("0x0e3Dc2BcbFEa84072A0c794B7653d3db364154e0"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xC5cfaDA84E902aD92DD40194f0883ad49639b023"), 18), // crv3
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x3095c7557bcb296ccc6e363de01b760ba031f2d9"), 8),  // WBTC
				harmonyTokens["eth"],
			},
		),
	)
}
