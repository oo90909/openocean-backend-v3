package registrar

import (
	"backend.v3/abis"
	uni "backend.v3/abis/generated/uniswap"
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

	// HyperJump
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.HyperJump,
		common.HexToAddress("0xaC653cE27E04C6ac565FD87F18128aD33ca03Ba2"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// Impossible
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Impossible,
		common.HexToAddress("0x918d7e714243F7d9d463C37e106235dCde294ffC"),
		&uniswap.Fee{Numerator: 6, Denominator: 10000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// Julswap
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Julswap,
		common.HexToAddress("0x553990F2CBA90272390f62C5BDb1681fFc899675"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))

	// Apeswap
	ctx.RegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Apeswap,
		common.HexToAddress("0x0841BD0B734E4F5853f0dD8d7Ea041c241fb0Da6"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		abis.Get(uni.UniswapV2FactoryABI),
	))
}
