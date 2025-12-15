package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/fluid"
	"backend.v3/protocol/name"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var plasmaTokens = map[string]token.Token{
	"usdt0": token.NewPartialToken(chain.Plasma, common.HexToAddress("0xB8CE59FC3717ada4C02eaDF9682A9e934F625ebb"), 6),  //USDT0
	"usde":  token.NewPartialToken(chain.Plasma, common.HexToAddress("0x5d3a1Ff2b6BAb83b63cd9AD0787074081a52ef34"), 18), //usde
}

func registerPlasmaFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wxpl, nil))

	// UniswapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Plasma,
			common.HexToAddress("0xcb2436774C3e191c85056d248EF4260ce5f27A9D"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x16bACedDf6422CA178EC12B7F068F0726d3e218f"),
			},
		),
	)

	// Fluid
	ctx.MustRegisterFactory(fluid.NewFluidDexProtocolFactory(
		ctx,
		name.FluidDexPlasma,
		common.HexToAddress("0x2e28FBdE85512086bF2f61477274646c06b2032b"),
	))

	// AaveV3
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Plasma,
			common.HexToAddress("0x925a2A7214Ed92428B5b1B090F80b25700095e12"),
			3,
		),
	)

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StablePlasma,
		balancer.PoolTypeStable,
		common.HexToAddress("0x81cFAE226343B24BA12EC6521Db2C79E7aeeb310"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedPlasma,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0xf23b4DB826DbA14c0e857029dfF076b1c0264843"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StablePlasma,
		common.HexToAddress("0x6B5dA774890Db7B7b96C6f44e6a4b0F657399E2e"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
		common.HexToAddress("0x6817149cb753BF529565B4D023d7507eD2ff4Bc0"),
	).Disable(
		common.HexToAddress("0xD5d4ea71F9511b55498884537A9d1acEA9a8ed65"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3ReClammPlasma,
		balancer.PoolTypeReClamm,
		common.HexToAddress("0x662112B8CB18889e81459b92CA0f894a2ef2c1B8"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroEPlasma,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0xE3881627B8DeeBCCF9c23B291430a549Fc0bE5F7"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x85a80afee867aDf27B50BdB7b76DA70f1E853062"),
	))

	// DyorSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.DyorPlasma,
		common.HexToAddress("0xA9F2c3E18E22F19E6c2ceF49A88c79bcE5b482Ac"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Lithos
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Lithos,
			common.HexToAddress("0x71a870D1c935C2146b87644DF3B5316e8756aE18"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x71a870D1c935C2146b87644DF3B5316e8756aE18"), solidly.FeeFactoryAbi)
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

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendlePlasma,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.LithosCL,
		common.HexToAddress("0x10253594A832f967994b44f33411940533302ACb"),
		algebra.Config{
			Variant:        variant.Lithos,
			StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			FlatTicks:      true,
		},
	))

	registerPlasmaCurves(ctx)
}

func registerPlasmaCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Plasma)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurvePlasma,
			common.HexToAddress("0x6B72a628099255b9492a815a39F0BF57D4D444E5"),
		).AddNg(
			common.HexToAddress("0x2D84D79C852f6842AbE0304b70bBaA1506AdD457"),
			plasmaTokens["usdt0"],
			plasmaTokens["usde"],
		).AddNg(
			common.HexToAddress("0x1e8d78e9b3f0152d54d32904b7933f1cfe439df1"),
			plasmaTokens["usdt0"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x211Cc4DD073734dA055fbF44a2b4667d5E5fE5d2"), 18), //sUSDe
		).AddNg(
			common.HexToAddress("0x3badc60c52C2A11208d8731eCcF93bf59A7997De"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4ac60586C3e245fF5593cf99241395bf42509274"), 18), //deUSD
			plasmaTokens["usdt0"],
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Plasma,
			common.HexToAddress("0xa17b39BF1c2FE776Af38a999bE7Bb7bEa737a6EC"),
		).AddWithConfig(
			common.HexToAddress("0x265C45757573BA264021E954B46bd5Df530d12D2"),
			[]token.Token{
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
				plasmaTokens["usdt0"],
			},
			curve.V2Config{Gas: 300_000, PoolToken: common.HexToAddress("0x265C45757573BA264021E954B46bd5Df530d12D2")},
		),
	)
}
