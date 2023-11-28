package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var ethTokens = map[string]token.Token{
	"dai":  token.NewPartialToken(chain.Eth, common.HexToAddress("0x6b175474e89094c44da98b954eedeac495271d0f"), 18),
	"usdc": token.NewPartialToken(chain.Eth, common.HexToAddress("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"), 6),
	"usdt": token.NewPartialToken(chain.Eth, common.HexToAddress("0xdac17f958d2ee523a2206206994597c13d831ec7"), 6),
	"frax": token.NewPartialToken(chain.Eth, common.HexToAddress("0x853d955aCEf822Db058eb8505911ED77F175b99e"), 18),
}

func registerEthFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Weth, nil))

	// // UniswapV2
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.UniswapV2,
	// 	common.HexToAddress("0x5C69bEe701ef814a2B6a3EDD4B1652CB9cc5aA6f"),
	// 	&uniswap.Fee{Numerator: 3, Denominator: 1000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// // SushiSwap
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.SushiSwap,
	// 	common.HexToAddress("0xC0AEe478e3658e2610c5F7A4A2E1777cE9e4f2Ac"),
	// 	&uniswap.Fee{Numerator: 3, Denominator: 1000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// // ShibaSwap
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.ShibaSwap,
	// 	common.HexToAddress("0x115934131916C8b277DD010Ee02de363c09d037c"),
	// 	&uniswap.Fee{Numerator: 3, Denominator: 1000, NumeratorCall: func(pool common.Address) *multicall.ContractCall {
	// 		c := multicall.NewContract(pool, uniswap.FeePoolAbi)
	// 		return c.Call("totalFee")
	// 	}},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// // Curve
	// ctx.MustRegisterFactory(
	// 	curve.NewStaticCurveV1ProtocolFactory(
	// 		ctx,
	// 		name.Curve,
	// 		common.HexToAddress("0xbabe61887f1de2713c6f97e567623453d3C79f67"),
	// 	).AddWithPoolToken(
	// 		common.HexToAddress("0xbebc44782c7db0a1a60cb6fe97d0b483032ff1c7"),
	// 		[]token.Token{ethTokens["dai"], ethTokens["usdc"], ethTokens["usdt"]},
	// 		common.HexToAddress("0x6c3F90f043a72FA612cbac8115EE7e52BDe6E490"),
	// 	).AddMeta(
	// 		common.HexToAddress("0xd632f22692fac7611d2aa1c0d552930d43caed3b"),
	// 		ethTokens["frax"],
	// 		common.HexToAddress("0xbebc44782c7db0a1a60cb6fe97d0b483032ff1c7"),
	// 	),
	// )

	// // Solidly
	// ctx.MustRegisterFactory(
	// 	solidly.NewSolidlyLikeProtocolFactory(
	// 		ctx,
	// 		name.Thena,
	// 		common.HexToAddress("0x777de5Fe8117cAAA7B44f396E93a401Cf5c9D4d6"),
	// 		&solidly.Fee{
	// 			FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
	// 				mc := multicall.NewContract(pool, solidly.FeePoolAbi)
	// 				return []*multicall.ContractCall{mc.Call("feeRatio")}
	// 			},
	// 			Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
	// 				fn := result[0].(*big.Int)
	// 				return []*big.Int{fn.Div(fn, big.NewInt(100))}, solidly.DefaultFeeDenominator
	// 			},
	// 		},
	// 		solidly.SolidlyFactoryAbi,
	// 	),
	// )

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3,
			common.HexToAddress("0x1F98431c8aD98523631AE4a59f267346ea31F984"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x9c764D2e92dA68E4CDfD784B902283A095ff8b63"),
			},
		),
	)

}
