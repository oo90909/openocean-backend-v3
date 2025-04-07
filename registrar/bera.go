package registrar

import (
	"context"
	"time"

	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/name"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/shurcooL/graphql"
)

func registerBeraFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wbera, nil))

	// kodiakV2
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.KodiakV2,
		common.HexToAddress("0x5e705e184d233ff2a7cb1553793464a9d0c3028f"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// kodiakV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.KodiakV3,
			common.HexToAddress("0xD84CBf0B02636E7f53dB9E5e45A616E05d710990"),
			append(uniswap.DefaultV3Fees, 20000),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Kodiak,
				StateMulticall:      common.HexToAddress("0x81f30003e1d02901b160dd9c9a4f4209febdac39"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// Bulla
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Bulla,
		common.HexToAddress("0x79164EA9C1AA75d19DDFc71eBEAEA8092D1e71CE"),
		algebra.Config{
			Variant:             variant.Bulla,
			StateMulticall:      common.HexToAddress("0xCb1A2bf32759fF8214D8F96EE032db7624E59fb5ss"),
			StateMulticallAbi:   algebra.SpiritV3StateMultciallAbi,
			StatePoolNormalizer: algebra.SpiritV3StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

	// HoneySwap
	ctx.MustRegisterFactory(staking.NewHoneyProtocolFactory(
		ctx,
		name.HoneySwap,
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x549943e04f40284185054145c6e4e9568c1d3241"), 6),  // USDC.e
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfcbd14dc51f0a4d49d5e53c2e0950e0bc26d0dce"), 18), // Honey
		common.HexToAddress("0xA4aFef880F5cE1f63c9fb48F661E27F8B4216401"),
	))

	// BeraSwap
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BeraSwap,
		common.HexToAddress("0x4Be03f781C497A489E3cB0287833452cA9B9E80B"),
		"https://chgbtcc9ffu7rbdw2kmu4urwy.stellate.sh/",
		func(c *graphql.Client, skip int) ([]balancer.V2GraphPool, error) {
			var q struct {
				PoolGetPools []balancer.V2BeraGraphPool `graphql:"poolGetPools(first: 1000, skip: $skip, where: {chainIn: BERACHAIN})"`
			}
			ctxq, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			err := c.Query(ctxq, &q, map[string]any{"skip": graphql.Int(skip)})
			if err != nil {
				return nil, err
			}
			return balancer.PoolGetPoolsToPools((q.PoolGetPools), common.HexToAddress("0x4Be03f781C497A489E3cB0287833452cA9B9E80B"), ctx.ChainId()), nil
		},
	))

	// burrbear
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.Burrbear,
		common.HexToAddress("0xBE09E71BDc7b8a50A05F7291920590505e3C7744"),
		"https://api.goldsky.com/api/public/project_cluukfpdrw61a01xag6yihcuy/subgraphs/berachain/prod/gn",
		nil,
	))

	// Memeswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MemeSwap,
		common.HexToAddress("0x80DA434B49b4d3481aF81D58Eaa3817c888377d4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

}
