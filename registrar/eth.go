package registrar

import (
	"backend.v3/abis"
	uni "backend.v3/abis/generated/uniswap"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerEthFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Weth, nil))

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2,
		common.HexToAddress("0x5C69bEe701ef814a2B6a3EDD4B1652CB9cc5aA6f"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwap,
		common.HexToAddress("0xC0AEe478e3658e2610c5F7A4A2E1777cE9e4f2Ac"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// ShibaSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ShibaSwap,
		common.HexToAddress("0x115934131916C8b277DD010Ee02de363c09d037c"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000, NumeratorCall: func(pool common.Address) *multicall.ContractCall {
			c := multicall.NewContract(pool, abis.Get(uni.FeePoolABI))
			return c.Call("totalFee")
		}},
		abis.Get(uni.UniswapV2FactoryABI),
	))
}
