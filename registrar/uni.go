package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap"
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
				StateMulticall: common.HexToAddress("0xfF4a06e3eb9561f4605E5274EA25c13060e60C37"),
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
				StateMulticall: common.HexToAddress("0xb5486f71C902fe0844Bb07221Fa8f47834d90B1b"),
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
	ctx.MustRegisterFactory(uniswap.NewUniswapV4ProtocolFactory(
		ctx,
		name.UniswapV4,
		common.HexToAddress("0x1f98400000000000000000000000000000000004"),
		common.HexToAddress("0x86e8631a016f9068c3f085faf484ee3f5fdee8f2"),
		common.HexToAddress("0xef740bf23acae26f6492b10de645d6b98dc8eaf3"),
		"https://gateway.thegraph.com/api/46d94493a192947117e93d4b5d4fe562/subgraphs/id/EoCvJ5tyMLMJcTnLQwWpjAtPdn74PcrZgzfcT5bYxNBH",
		nil,
	))

}
