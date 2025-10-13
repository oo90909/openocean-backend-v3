package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/clober"
	"backend.v3/protocol/kuru"
	"backend.v3/protocol/name"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerMonadTestFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wmon, nil))

	// UniswapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.UniswapV2MonadTest,
		common.HexToAddress("0x733e88f248b742db6c14c0b1713af5ad7fdd59d0"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3MonadTest,
			common.HexToAddress("0x961235a9020b05c44df1026d956d1f4d78014276"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x2B5F704aB7061FB4DBfc5876B024F4BDB2f5E8b6"),
			},
		),
	)

	// PancakeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PancakeV2MonadTest,
		common.HexToAddress("0xCE3478A9E0167a6Bc5716DC39DbbbfAc38F27623"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// BeanV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.BeanV2MonadTest,
		common.HexToAddress("0x0085388Da29e74b66ac6b6fF690973bE05403f67"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// LFJ V2.2
	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.LfjV22MonadTest,
		common.HexToAddress("0xb43120c4745967fa9b93E79C149E66B0f2D6Fe0c"),
		common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
		traderjoe.DefaultBinSteps,
	))

	// PurpsExchange
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.PurpsExchangeMonadTest,
		common.HexToAddress("0xC921877BEcB785fDFbb96B6D8354Bb443C015995"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// CloberV2
	ctx.MustRegisterFactory(
		clober.NewCloberV2ProtocolFactory(
			ctx,
			name.CloberV2MonadTest,
			common.HexToAddress("0x08feDaACe14EB141E51282441b05182519D853D1"),
			common.HexToAddress("0xAA9575d63dFC224b9583fC303dB3188C08d5C85A"),
			common.HexToAddress("0x3e22d091F90ae759733B7CB06a6f7b440d84a425"),
			"https://api.goldsky.com/api/public/project_clsljw95chutg01w45cio46j0/subgraphs/v2-subgraph-monad-testnet/latest/gn",
			true,
			100,
		),
	)

	// Atlantis
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.AtlantisMonadTest,
		common.HexToAddress("0x10253594A832f967994b44f33411940533302ACb"),
		algebra.Config{
			Variant:        variant.Atlantis,
			StateMulticall: common.HexToAddress("0xb5486f71C902fe0844Bb07221Fa8f47834d90B1b"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	// Morpheus
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Morpheus,
		common.HexToAddress("0x7D465CBCDdA70120e120c2dE32F7e3Dcfb829752"),
		algebra.Config{
			Variant:        variant.Morpheus,
			StateMulticall: common.HexToAddress("0xb5486f71C902fe0844Bb07221Fa8f47834d90B1b"),
			FlatTicks:      true,
			FullState:      true,
		},
	))

	// ZkSwapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.ZkSwapMonadTest,
		common.HexToAddress("0x095f464B7A6A45b4f03abB32E7C42e05F0c58E9b"),
		&uniswap.Fee{
			Numerator:   100,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(common.HexToAddress("0x095f464B7A6A45b4f03abB32E7C42e05F0c58E9b"), uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// ZkSwapV2
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ZkSwapV3MonadTest,
			common.HexToAddress("0x14df23F5DFC0d0Cf781fBc552443ab9FF33Bb9d4"),
			append(uniswap.DefaultV3Fees, 400, 1000, 2000, 5000, 20000, 30000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.ZkSwap,
				StateMulticall:      common.HexToAddress("0x0659189848da6C3124Df1E3E56b08817F171F8Ab"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Kuru
	ctx.MustRegisterFactory(kuru.NewKuruProtocolFactory(
		ctx,
		name.KuruMonadTest,
		common.HexToAddress("0xc816865f172d640d93712C68a7E1F83F3fA63235"),
		"https://api.testnet.kuru.io",
	))

}
