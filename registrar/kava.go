package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/sushi"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var kavaTokens = map[string]token.Token{
	"usdt":    token.NewPartialToken(chain.Kava, common.HexToAddress("0x919c1c267bc06a7039e03fcc2ef738525769109c"), 6),
	"axlusdt": token.NewPartialToken(chain.Kava, common.HexToAddress("0x7f5373AE26c3E8FfC4c77b7255DF7eC1A9aF52a6"), 6),
}

func registerKavaFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wkava, nil))

	// Equilibre
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Equilibre,
			common.HexToAddress("0xA138FAFc30f6Ec6980aAd22656F2F11C38B56a95"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xA138FAFc30f6Ec6980aAd22656F2F11C38B56a95"), solidly.FeeFactoryAbi)
					if stable {
						return []*multicall.ContractCall{mc.Call("stableFee")}
					} else {
						return []*multicall.ContractCall{mc.Call("volatileFee")}
					}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// SushiTrident
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiTridentKava,
		common.HexToAddress("0x0769fd68dFb93167989C6f7254cd0D766Fb2841F"),
		common.HexToAddress("0x1b02dA8Cb0d097eB8D57A175b88c7D8b47997506"),
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		false,
	))
	ctx.MustRegisterFactory(sushi.NewTridentProtocolFactory(
		ctx,
		name.SushiStableKava,
		common.HexToAddress("0x9B3fF703FA9C8B467F5886d7b61E61ba07a9b51c"),
		common.HexToAddress(""),
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		true,
	))

	// Kinetix
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Kinetix,
		common.HexToAddress("0xE8E917BC80A26CDacc9aA42C0F4965d2E1Fa52da"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// KinetixV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.KinetixV3,
			common.HexToAddress("0x2dBB6254231C5569B6A4313c6C1F5Fe1340b35C2"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.KinetixV3,
				StateMulticall: common.HexToAddress("0xfE9a934A8607EF020aDf22D4431d6cE6005Aa4d3"),
			},
		).Disable(
			common.HexToAddress("0x2c0b777dBa715e41E40b2A784706c3aD9ce72684"),
		),
	)

	// KinetixPerp
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.KinetixPerp,
		common.HexToAddress("0xa721f9f61CECf902B2BCBDDbd83E71c191dEcd8b"),
		gambit.V1VariantKinetix,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x15932E26f5BD4923d46a2b205191C4b5d5f43FE3"), 6), // ATOM
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1a35EE4640b0A3B87705B0A4B45D227Ba60Ca2ad"), 8), // axlWBTC
		kavaTokens["usdt"],
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb829b68f57CC546dA7E5806A929e53bE32a4625D"), 18), // axlETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2DfD4dE5AE386Cd3f4fC8e2cb39240852E47F5E8"), 18), // WETH
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xb5c4423a65B953905949548276654C96fcaE6992"), 8),  // WBTC
	))

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveKava,
			common.HexToAddress("0x40bc62805471eF53DdD5C5cF99ed3d9e5aa81b48"),
		).Add(
			common.HexToAddress("0x7A0e3b70b1dB0D6CA63Cac240895b2D21444A7b9"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x765277EebeCA2e31912C9946eAe1021199B39C61"), 18), // multiDAI
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfA9343C3897324496A05fC75abeD6bAC29f8A40f"), 6),  // multiUSDC
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB44a9B6905aF7c801311e8F4E76932ee959c663C"), 6),  // multiUSDT
		).Add(
			common.HexToAddress("0x29C623E1Cc593864bB3E41E31a8f72ed262F38e5"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5C7e299CF531eb66f2A1dF637d37AbB78e6200C7"), 18), // axlDAI
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xEB466342C4d449BC9f53A865D5Cb90586f405215"), 6),  // axlUSDC
			kavaTokens["axlusdt"],
		).Add(
			common.HexToAddress("0xaa3b055186f96dd29d0c2a17710d280bc54290c7"),
			kavaTokens["axlusdt"], kavaTokens["usdt"],
		).Add(
			common.HexToAddress("0x591199e16e006dec3edcf79ae0fcea1dd0f5b69d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x471ee749ba270eb4c1165b5ad95e614947f6fceb"), 18), // MIM
			kavaTokens["usdt"],
		),
	)

	// Abracadabra MIMSwap
	ctx.MustRegisterFactory(
		dodo.NewAbracadabraMIMProtocolFactory(
			ctx,
			name.MIMSwapKava,
			common.HexToAddress("0x7Ad0e580d8458BbeF71EC6A1755c59651E1EAaa7"), // MIM Factory
			common.HexToAddress("0x0d62F99AC1Fd8B9aA51762a207e9E92Fe353C4F7"),
		),
	)
}
