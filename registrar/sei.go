package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/bancor"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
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
		"https://graph.jellyverse.org/",
		nil,
	))

	// Yaka
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Yaka,
			common.HexToAddress("0xd45dAff288075952822d5323F1d571e73435E929"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xd45dAff288075952822d5323F1d571e73435E929"), solidly.FeeFactoryAbi)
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

	// Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.OkuSei,
			common.HexToAddress("0x75FC67473A91335B5b8F8821277262a13B38c9b3"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Oku,
				StateMulticall: common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
			},
		),
	)

	// BancorCarbon
	ctx.MustRegisterFactory(
		bancor.NewBancorCarbonProtocolFactory(
			ctx,
			name.BancorCarbonSei,
			common.HexToAddress("0xe4816658ad10bF215053C533cceAe3f59e1f1087"),
		),
	)

	// Dragonswap
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.DragonSwapV2,
			common.HexToAddress("0x179D9a5592Bc77050796F7be28058c51cA575df4"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Dragon,
				StateMulticall: common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
			},
		),
	)

	// Sailor
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.Sailor,
			common.HexToAddress("0xA51136931fdd3875902618bF6B3abe38Ab2D703b"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Sailor,
				StateMulticall:      common.HexToAddress("0x396871457fC7769F7eB850A096527eD7e8652Ade"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// YakaV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.YakaV3,
		common.HexToAddress("0xEdbBc263C74865e67C6b16F47740Fa3901b95Ae1"),
		algebra.Config{
			Variant:             variant.Yaka,
			StateMulticall:      common.HexToAddress("0xB87ebe523b4D58e34fEE0CB62158fD92CbD6970d"),
			StateMulticallAbi:   algebra.SpiritV3StateMultciallAbi,
			StatePoolNormalizer: algebra.SpiritV3StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

}
