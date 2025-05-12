package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/ambient"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerSwellFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethSwell, nil))

	// Ambient
	ctx.MustRegisterFactory(ambient.NewAmbientProtocolFactory(
		ctx,
		name.AmbientScroll,
		common.HexToAddress("0xaAAaAaaa82812F0a1f274016514ba2cA933bF24D"),
		common.HexToAddress("0xaab17419F062bB28CdBE82f9FC05E7C47C3F6194"),
	))

	// VelodromeV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.VelodromeV2Swell,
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

	// VelodromeV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.VelodromeV3Swell,
			common.HexToAddress("0x04625B046C69577EfC40e6c0Bb83CDBAfab5a55F"),
			[]uint64{1, 50, 100, 200, 2000}, // VelodromeV3 identifies pool with tickSpacing instead of fee
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3,
				StateMulticall: common.HexToAddress("0x703855C7BE44426f4c1C70976979f1EF3a6E58e6"),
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
}
