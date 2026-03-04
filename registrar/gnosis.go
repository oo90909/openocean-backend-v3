package registrar

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/name"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerGnosisFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wxdai, nil))

	// SushiSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SushiSwapGnosis,
		common.HexToAddress("0xc35DADB65012eC5796536bD9864eD8773aBc74C4"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Honeyswap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Honeyswap,
		common.HexToAddress("0xA818b4F111Ccac7AA31D0BCc0806d64F2E0737D7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Swapr
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.SwaprGnosis,
		common.HexToAddress("0x5D48C95AdfFD4B40c1AAADc4e08fc44117E02179"),
		&uniswap.Fee{
			Numerator:   25,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				c := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return c.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// BalancerV2
	ctx.MustRegisterFactory(balancer.NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2Gnosis,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		config.TheGraphUrl("EJezH1Cp31QkKPaBDerhVPRWsKVZLrDfzjrLqpmv6cGg"),
		nil,
	))

	// UniswapV3 == Oku
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Gnosis,
			common.HexToAddress("0xe32F7dD7e3f098D518ff19A22d5f028e076489B1"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x4E6b18217AC75A779262c20B3Cc07050cBe7282B"),
			},
		),
	)

	// AaveV3
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.AaveV3Gnosis,
			common.HexToAddress("0xb50201558b00496a145fe76f7424749556e326d8"),
			3,
		),
	)

	// Protocolink
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.Protocolink,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe91D153E0b41518A2Ce8Dd3D7944Fa863463a97d"), 18), // WXDAI
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xaf204776c7245bF4147c2612BF6e5972Ee483701"), 18), // sDAI
		),
	)

	// USDC Transmuter
	ctx.MustRegisterFactory(
		staking.NewUsdcTransmuterProtocolFactory(
			ctx,
			name.USDCTransmuter,
			common.HexToAddress("0x0392A2F5Ac47388945D8c84212469F545fAE52B2"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xDDAfbb505ad214D7b80b1f830fcCc89B60fb7A83"), 6), // usdc
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x2a22f9c3b484c3629090feed35f17ff8f88f76f0"), 6), // usdc.e
		),
	)

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableGnosis,
		balancer.PoolTypeStable,
		common.HexToAddress("0x22625eEDd92c81a219A83e1dc48f88d54786B017"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xe2fa4e1d17725e72dcdAfe943Ecf45dF4B9E285b"),
	).Disable(
		common.HexToAddress("0x30f94009b65778b36122a5bbdf5dfcae4d0aff25"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedGnosis,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0xEB1eeaBF0126d813589C3D2CfeFFE410D9aE3863"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xe2fa4e1d17725e72dcdAfe943Ecf45dF4B9E285b"),
	).Disable(
		common.HexToAddress("0xD1D7Fa8871d84d0E77020fc28B7Cd5718C446522"),
		common.HexToAddress("0x272d6BE442E30D7c87390eDEb9B96f1E84cEcD8d"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3ReClammGnosis,
		balancer.PoolTypeReClamm,
		common.HexToAddress("0xc86eF81E57492BE65BFCa9b0Ed53dCBAfDBe6100"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xe2fa4e1d17725e72dcdAfe943Ecf45dF4B9E285b"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableGnosis,
		balancer.PoolTypeStable,
		common.HexToAddress("0x9338F9484120FdFe8f8abEa8E5d6d9D8D055962D"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xe2fa4e1d17725e72dcdAfe943Ecf45dF4B9E285b"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableGnosis,
		common.HexToAddress("0x45fB5aF0a1aD80Ea16C803146eb81844D9972373"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0xe2fa4e1d17725e72dcdAfe943Ecf45dF4B9E285b"),
		common.HexToAddress("0x90BD26fbb9dB17D75b56E4cA3A4c438FA7C93694"),
	))

	// ZCHF
	ctx.MustRegisterFactory(
		staking.NewSavingsFactory(
			ctx,
			name.ZCHF,
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xD4dD9e2F021BB459D5A5f6c24C12fE09c5D45553"), 18), // ZCHF
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6165946250DD04740aB1409217E95a4f38374fE9"), 18), // svZCHF
			common.HexToAddress("0xbF594D0feD79AE56d910Cb01b5dD4f4c57B04402"),
		),
	)

	// SushiSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.SushiSwapV3Gnosis,
			common.HexToAddress("0xf78031CBCA409F2FB6876BDFDBc1b2df24cF9bEf"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.SushiSwapV3,
				StateMulticall: common.HexToAddress("0x4E6b18217AC75A779262c20B3Cc07050cBe7282B"),
			},
		),
	)

	registerGnosisCurves(ctx)
}

func registerGnosisCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Gnosis)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveGnosis,
			common.HexToAddress("0xD19Baeadc667Cf2015e395f2B08668Ef120f41F5"),
		).AddWithPoolToken(
			common.HexToAddress("0x7f90122BF0700F9E7e1F688fe926940E8839F353"),
			[]token.Token{
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xDDAfbb505ad214D7b80b1f830fcCc89B60fb7A83"), 6),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4ECaBa5870353805a9F068101A40E0f32ed605C6"), 6),
			},
			common.HexToAddress("0x1337BedC9D22ecbe766dF105c9623922A27963EC"),
		).Add(
			common.HexToAddress("0xBdF4488Dcf7165788D438b62B4C8A333879B7078"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xA4eF9Da5BA71Cc0D2e5E877a910A37eC43420445"), 18),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9C58BAcC331c9aa871AFD802DB6379a98e80CEdb"), 18),
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Gnosis,
			common.HexToAddress("0xCBAf0A32F5a16B326F00607421857F68FC72e508"),
		).AddMeta(
			common.HexToAddress("0x056C6C5e684CeC248635eD86033378Cc444459B0"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xcB444e90D8198415266c6a2724b7900fb12FC56E"), 18),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x1337BedC9D22ecbe766dF105c9623922A27963EC"), 18),
			},
		),
	)
}
