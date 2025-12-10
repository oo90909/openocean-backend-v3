package registrar

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerInjectiveFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Winj, nil))

	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Pumex,
			common.HexToAddress("0x105A0A9c1D9e29e0D68B746538895c94468108d2"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
					return []*multicall.ContractCall{mc.Call("getFee")}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{new(big.Int).Set(result[0].(*big.Int))}, constants.BigPows[5]
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// YeiSwap
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.YeiSwap,
			common.HexToAddress("0x201B3162b6DD72Eb4a6743E5912C6D7B56e2d5BD"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.YeiSwap,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)
	// YeiSwapStata
	ctx.MustRegisterFactory(
		wrapper.NewAaveStataProtocolFactory(
			ctx,
			name.YeiSwapStata,
			common.HexToAddress("0xA0b2da4fc66612215D35e8FB8feaA48a14a1637C"),
			common.HexToAddress("0x7Cdc98F1d5aF5cF797347078214420eb430448D6"),
			1,
		),
	)
}
