package registrar

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/ambient"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/name"
	"backend.v3/protocol/overnight"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerBlastFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethBlast, nil))

	// Thruster
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Thruster,
		common.HexToAddress("0xb4A7D971D0ADea1c73198C97d7ab3f9CE4aaFA13"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// ThrusterV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ThrusterV2,
		common.HexToAddress("0x37836821a2c03c171fB1a595767f4a16e2b93Fc4"),
		&uniswap.Fee{Numerator: 10, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	).Disable(common.HexToAddress("0x05d941A5CFec19326BBDBEB72Cd6eAdC6E101555")))

	// BlasterSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.BlasterSwap,
		common.HexToAddress("0x9CC1599D4378Ea41d444642D18AA9Be44f709ffD"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiBlast,
		common.HexToAddress("0x5162f29E9626CF7186ec40ab97D92230B428ff2d"),
		common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
		izumi.ExtendedFees,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Blast,
			common.HexToAddress("0x792edAdE80af5fC680d96a2eD80A44247D2Cf6Fd"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
			},
		),
	)

	// ThrusterV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ThrusterV3,
			common.HexToAddress("0x71b08f13B3c3aF35aAdEb3949AFEb1ded1016127"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Thruster,
				StateMulticall: common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
			},
		),
	)

	// FenixV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.FenixV3,
		common.HexToAddress("0x7a44CD060afC1B6F4c80A2B9b37f4473E74E25Df"),
		algebra.Config{
			Variant:             variant.Fenix,
			StateMulticall:      common.HexToAddress("0x2B5F704aB7061FB4DBfc5876B024F4BDB2f5E8b6"),
			StatePoolNormalizer: algebra.AlgebraStatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// Fenix
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Fenix,
			common.HexToAddress("0xa19C51D91891D3DF7C13Ed22a2f89d328A82950f"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xa19C51D91891D3DF7C13Ed22a2f89d328A82950f"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{new(big.Int).Set(result[0].(*big.Int))}, constants.BigPows[4]
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// BladeSwapV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.BladeSwapV3,
		common.HexToAddress("0xA87DbF5082Af26c9A6Ab2B854E378f704638CCa5"),
		algebra.Config{
			Variant:             variant.Blade,
			StateMulticall:      common.HexToAddress("0x2B5F704aB7061FB4DBfc5876B024F4BDB2f5E8b6"),
			StatePoolNormalizer: algebra.AlgebraStatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// Ring
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.Ring,
	// 	common.HexToAddress("0x24F5Ac9A706De0cF795A8193F6AB3966B14ECfE6"),
	// 	&uniswap.Fee{Numerator: 3, Denominator: 1000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))
	// ctx.MustRegisterFactory(
	// 	uniswap.NewUniswapV3ProtocolFactory(
	// 		ctx,
	// 		name.Ring,
	// 		common.HexToAddress("0x890509Fab3dD11D4Ff57d8471b5eAC74687E4C75"),
	// 		uniswap.DefaultV3Fees,
	// 		uniswap.UniswapV3FactoryAbi,
	// 		uniswap.V3Config{
	// 			Variant:        variant.Ring,
	// 			StateMulticall: common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
	// 		},
	// 	),
	// )

	// Overnight
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBlast,
			common.HexToAddress("0x46B0Bc31238195fBdc7258f91fE848FFFDe5d123"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4300000000000000000000000000000000000003"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4fEE793d435c6D2c10C135983BB9d6D4fC7B9BBd"), 18),
		),
	)
	ctx.MustRegisterFactory(
		overnight.NewOvernightProtocolFactory(
			ctx,
			name.OvernightBlast,
			common.HexToAddress("0x756D97C96aE80796C4c7A0ba4BfE607119366789"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4300000000000000000000000000000000000003"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x870a8F46b62B8BDeda4c02530C1750CddF2ED32e"), 18),
		),
	)

	// Ambient
	ctx.MustRegisterFactory(ambient.NewAmbientProtocolFactory(
		ctx,
		name.AmbientBlast,
		common.HexToAddress("0xaAaaaAAAFfe404EE9433EEf0094b6382D81fb958"),
		common.HexToAddress("0xA3BD3bE19012De72190c885FB270beb93e36a8A7"),
	))
}
