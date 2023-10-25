package registrar

import (
	abis "backend.v3/abi"
	uni "backend.v3/abi/generated/uniswap"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerBscFactories(ctx protocol.Context) {
	// WBNB
	ctx.RegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WBNB, nil))

	// Pancake
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Pancake,
		common.HexToAddress("0xBCfCcbde45cE874adCB698cC183deBcF17952812"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// PancakeV2
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2,
		common.HexToAddress("0xcA143Ce32Fe78f1f7019d7d551a6402fC5350c73"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// Bakery
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Bakery,
		common.HexToAddress("0x01bF7C66c6BD861915CdaaE475042d3c4BaE16A7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))
}
