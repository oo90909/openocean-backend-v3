package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerMoonriverFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wmovr, nil))

	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(
		ctx,
		name.Wmovr,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xf50225a84382c74CbdeA10b0c176f71fc3DE0C4d"), 18),
	))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapMovr,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Zenlink
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Zenlink,
		common.HexToAddress("0xf36AE63d89983E3aeA8AaaD1086C3280eb01438D"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Huckleberry
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Huckleberry,
		common.HexToAddress("0x017603C8f29F7f6394737628a93c57ffBA1b7256"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Solarbeam
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Solarbeam,
		common.HexToAddress("0x049581aEB6Fe262727f290165C29BDAB065a1B68"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// DodoV1
	ctx.MustRegisterFactory(
		dodo.NewDodoV1ProtocolFactory(
			ctx,
			name.DodoV1Movr,
			common.HexToAddress("0x02fCB21dc1cf221939C1d4277fB54016b5d32bC7"),
		),
	)

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Movr,
			common.HexToAddress("0xB76de21f04F677f07D9881174a1D8E624276314C"), // DSP factory
			common.HexToAddress("0x048B8926bb0eE9c52e05D61fDffbCCffbeE06Fc2"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Movr,
			common.HexToAddress("0x738Ebf387A0CE0eb46b0eF8Fa5DEa2EaE6B1Df51"), // DVM factory
			common.HexToAddress("0x048B8926bb0eE9c52e05D61fDffbCCffbeE06Fc2"),
		),
	)

	registerMoonriverNerves(ctx)
}

func registerMoonriverNerves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Moonriver)

	usdc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe3f5a90f9cb311505cd691a46596599aa1a0ad7d"), 6)
	usdt := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb44a9b6905af7c801311e8f4e76932ee959c663c"), 6)
	busd := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5d9ab5522c64e1f6ef5e3627eccc093f56167818"), 18)
	dai := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x80A16016cC4A2E6a2CACA8a4a498b1699fF0f844"), 18)

	// Solarbeam
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.Solarbeam,
			common.HexToAddress("0xa0a1EBf6bd49e455de2302a86584FD8A0eDD3344"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x9785478135BaFe3dCafe4BBa4C8311674D4E826E"),
			common.HexToAddress("0xfb29918d393AaAa7dD118B51A8b7fCf862F5f336"),
			usdc, busd, usdt,
		),
	)

	// FraxFinance
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.FraxMovr,
			common.HexToAddress("0x7A4AEffd671e160e5fECd5E571F5a529CfeCA3Bb"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x7bE2D3fee573fE1A865799e746fE1ceb93301fe6"),
			common.HexToAddress("0x7BA574cf7f40d4df1a7b2DdeF8106557490976fA"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1A93B23281CC1CDE4C4741353F3064709A16197d"), 18), // FRAX
			usdc,
		),
	)

	// 1Beam
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.OneBeam,
			common.HexToAddress("0xB1aC902b5D81D58739a1404b05ff34722c4d3C71"),
			nerve.OneBeamAbi,
		).Add(
			common.HexToAddress("0xb578a396e56388CbF398a12Dea9eb6B01b7c777f"),
			common.HexToAddress("0x17da5445F3Cd02b3F1cD820E6DE55983fe80CF85"),
			usdc, usdt, dai,
		),
	)
}
