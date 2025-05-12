package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/gambit"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerModeFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethMode, nil))

	// SupSwapV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SupSwapV2,
		common.HexToAddress("0x557f46f67a36e16ff27e0a39c5da6bfcb4ff89c0"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// SwapModeV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SwapModeV2,
		common.HexToAddress("0xfb926356BAf861c93C3557D7327Dbe8734A71891"),
		&uniswap.Fee{Numerator: 3, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// KimV2
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.KimV2,
		common.HexToAddress("0xc02155946dd8C89D3D3238A6c8A64D04E2CD4500"),
		solidly.CamelotFactoryAbi,
	))

	// VelodromeV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.VelodromeV2Mode,
			common.HexToAddress("0x31832f2a97Fd20664D76Cc421207669b55CE4BC0"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x31832f2a97Fd20664D76Cc421207669b55CE4BC0"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// SupSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SupSwapV3,
			common.HexToAddress("0xa0b018Fe0d00ed075fb9b0eEe26d25cf72e1F693"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.SupSwapV3,
				StateMulticall:      common.HexToAddress("0x170100a288dc3d7e83fea20441F98166B15b6dF0"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// SwapModeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SwapModeV3,
			common.HexToAddress("0x6E36FC34eA123044F278d3a9F3819027B21c9c32"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SwapModeV3,
				StateMulticall: common.HexToAddress("0x12cfe671e9B186f21d9852D69BDBfe3F8Ac9Ecb1"),
			},
		),
	)

	// KimV4
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.KimV4,
		common.HexToAddress("0xb5f00c2c5f8821155d8ed27e31932cfd9db3c5d5"),
		algebra.Config{
			Variant:             variant.KimV4,
			StateMulticall:      common.HexToAddress("0x6dd434082EAB5Cd134B33719ec1FF05fE985B97b"),
			StatePoolNormalizer: algebra.AlgebraStatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// Morphex
	ctx.MustRegisterFactory(gambit.NewGambitV1ProtocolFactory(
		ctx,
		name.MorphexMode,
		common.HexToAddress("0xff745bdB76AfCBa9d3ACdCd71664D4250Ef1ae49"),
		gambit.V1VariantDefault,
		token.EtherOnChain(ctx.ChainId()).Wrapped(),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xDfc7C877a950e49D2610114102175A06C2e3167a"), 18), // MODE
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcDd475325D6F564d27247D1DddBb0DAc6fA0a5CF"), 8),  // WBTC
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xd988097fb8612cc24eeC14542bC03424c656005f"), 6),  // USDC
	))

	// VelodromeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.VelodromeV3Mode,
			common.HexToAddress("0x04625b046c69577efc40e6c0bb83cdbafab5a55f"),
			[]uint64{1, 50, 100, 200, 2000}, // VelodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3,
				StateMulticall: common.HexToAddress("0x4E6b18217AC75A779262c20B3Cc07050cBe7282B"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0x04625b046c69577efc40e6c0bb83cdbafab5a55f"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)
}
