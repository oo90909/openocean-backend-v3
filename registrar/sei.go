package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerSeiFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wsei, nil))

	// DragonSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DragonSwap,
		common.HexToAddress("0x71f6b49ae1558357bBb5A6074f1143c46cBcA03d"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Jellyverse
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.Jellyverse,
		common.HexToAddress("0xfb43069f6d0473b85686a85f4ce4fc1fd8f00875"),
		"https://graph2.mainnet.jellyverse.org/subgraphs/name/jelly/verse",
		nil,
	))

}
