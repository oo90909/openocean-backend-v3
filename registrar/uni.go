package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/euler"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/aegis"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerUniFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethUni, nil))

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2Uni,
		common.HexToAddress("0x1F98400000000000000000000000000000000002"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Uni,
			common.HexToAddress("0x1F98400000000000000000000000000000000003"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x2B5F704aB7061FB4DBfc5876B024F4BDB2f5E8b6"),
			},
		),
	)

	// Dyorswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Dyor,
		common.HexToAddress("0x6c86ab200661512fDBd27Da4Bb87dF15609A2806"),
		&uniswap.Fee{Numerator: 30, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// VelodromeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.VelodromeV3Uni,
			common.HexToAddress("0x04625B046C69577EfC40e6c0Bb83CDBAfab5a55F"),
			[]uint64{1, 50, 100, 200, 2000}, // VelodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3,
				StateMulticall: common.HexToAddress("0x8D2B7e5501Eb6D92F8e349f2FEbe785DD070bE74"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0x04625B046C69577EfC40e6c0Bb83CDBAfab5a55F"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// UniswapV4
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithLens(
		ctx,
		name.UniswapV4Uni,
		common.HexToAddress("0x1f98400000000000000000000000000000000004"),
		common.HexToAddress("0x86e8631a016f9068c3f085faf484ee3f5fdee8f2"),
		common.HexToAddress("0xef740bf23acae26f6492b10de645d6b98dc8eaf3"),
		config.TheGraphUrl("EoCvJ5tyMLMJcTnLQwWpjAtPdn74PcrZgzfcT5bYxNBH"),
		nil,
		common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
	))
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactoryWithHooksBuilder(
		ctx,
		name.UniswapV4AegisUni,
		common.HexToAddress("0x1f98400000000000000000000000000000000004"),
		common.HexToAddress("0x86e8631a016f9068c3f085faf484ee3f5fdee8f2"),
		common.HexToAddress("0xef740bf23acae26f6492b10de645d6b98dc8eaf3"),
		config.TheGraphUrl("EoCvJ5tyMLMJcTnLQwWpjAtPdn74PcrZgzfcT5bYxNBH"),
		nil,
		common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
		aegis.NewAegisSpotBuilder(
			ctx,
			common.HexToAddress("0xA0b0D2d00fD544D8E0887F1a3cEDd6e24Baf10cc"),
			common.HexToAddress("0xaaf29f2C9516062dc43c4465EF6d43cE8397CDDa"),
			common.HexToAddress("0xe6768629156d4B713e266b87502fbeccc218a028"),
		),
	))

	// EulerSwap
	ctx.MustRegisterFactory(
		euler.NewEulerSwapProtocolFactory(
			ctx,
			name.EulerswapUni,
			common.HexToAddress("0x45b146BC07c9985589B52df651310e75C6BE066A"),
			common.HexToAddress("0xdAAF468d84DD8945521Ea40297ce6c5EEfc7003a"),
		),
	)

}
