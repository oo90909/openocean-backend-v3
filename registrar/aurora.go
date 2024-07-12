package registrar

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/dodo"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var auroraTokens = map[string]token.Token{
	"usdc": token.NewPartialToken(chain.Aurora, common.HexToAddress("0xB12BFcA5A55806AaF64E99521918A4bf0fC40802"), 6),
	"usdt": token.NewPartialToken(chain.Aurora, common.HexToAddress("0x4988a896b1227218e4A686fdE5EabdcAbd91571f"), 6),
	"dai":  token.NewPartialToken(chain.Aurora, common.HexToAddress("0xe3520349F477A5F6EB06107066048508498A291b"), 18),
}

func registerAuroraFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethAurora, nil))

	// WannaSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.WannaSwap,
		common.HexToAddress("0x7928D4FeA7b2c90C732c10aFF59cf403f0C38246"),
		&uniswap.Fee{Numerator: 2, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Trisolaris
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Trisolaris,
		common.HexToAddress("0xc66F594268041dB60507F00703b152492fb176E7"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Amaterasu
	// ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
	// 	ctx,
	// 	name.Amaterasu,
	// 	common.HexToAddress("0x34696b6cE48051048f07f4cAfa39e3381242c3eD"),
	// 	&uniswap.Fee{Numerator: 25, Denominator: 10000},
	// 	uniswap.UniswapV2FactoryAbi,
	// ))

	// AuroraSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.AuroraSwap,
		common.HexToAddress("0xC5E1DaeC2ad401eBEBdd3E32516d90Ab251A3aA3"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Nearpad
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Nearpad,
		common.HexToAddress("0x34484b4E416f5d4B45D4Add0B6eF6Ca08FcED8f1"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// DodoV1
	ctx.MustRegisterFactory(
		dodo.NewDodoV1ProtocolFactory(
			ctx,
			name.DodoV1Aurora,
			common.HexToAddress("0xf50BDc9E90B7a1c138cb7935071b85c417C4cb8e"),
		),
	)

	// DodoV2
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Aurora,
			common.HexToAddress("0xbe9a66e49503e84ae59a4d0545365AABedf33b40"), // DSP factory
			common.HexToAddress("0x16601C94Ad6E26904a519C08a7A1fCBC8e1F9D9c"),
		),
	)
	ctx.MustRegisterFactory(
		dodo.NewDodoV2ProtocolFactory(
			ctx,
			name.DodoV2Aurora,
			common.HexToAddress("0x5515363c0412AdD5c72d3E302fE1bD7dCBCF93Fe"), // DVM factory
			common.HexToAddress("0x16601C94Ad6E26904a519C08a7A1fCBC8e1F9D9c"),
		),
	)

	// Arctic
	// ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
	// 	ctx,
	// 	name.Arctic,
	// 	common.HexToAddress("0x156d8a0bE25FA232bb637Fc76255bCd00dEae9E9"),
	// 	common.HexToAddress("0x8D2B7e5501Eb6D92F8e349f2FEbe785DD070bE74"),
	// 	izumi.DefaultFees,
	// ))

	registerAuroraCurves(ctx)
	registerAuroraNerves(ctx)
}

func registerAuroraCurves(ctx protocol.Context) {
	chain.Assert(chain.Aurora, ctx.ChainId())

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveAurora,
			common.HexToAddress("0x7EeAC6CDdbd1D0B8aF061742D41877D7F707289a"),
		).Add(
			common.HexToAddress("0xbF7E49483881C76487b0989CD7d9A8239B20CA41"),
			auroraTokens["dai"], auroraTokens["usdc"], auroraTokens["usdt"],
		),
	)

	// rose := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfF79D5bff48e1C01b722560D6ffDfCe9FC883587"), 18)

	// // Rose
	// ctx.MustRegisterFactory(
	// 	curve.NewStaticCurveV1ProtocolFactory(
	// 		ctx,
	// 		name.Rose,
	// 		common.HexToAddress("0x6ADf17424F6E68733C71209471dA50e155B5C5B2"),
	// 	).AddWithConfig(
	// 		common.HexToAddress("0xc90dB0d8713414d78523436dC347419164544A3f"),
	// 		[]token.Token{auroraTokens["dai"], auroraTokens["usdc"], auroraTokens["usdt"]},
	// 		curve.V1Config{
	// 			PoolToken:         common.HexToAddress("0xfF79D5bff48e1C01b722560D6ffDfCe9FC883587"),
	// 			CacheVirtualPrice: true,
	// 		},
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0x79B0a67a4045A7a8DC04b17456F4fe15339cBA34"),
	// 		[]token.Token{
	// 			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x19cc40283B057D6608C22F1D20F17e16C245642E"), 18), // RUSD
	// 			rose,
	// 		},
	// 		curve.V1Config{LegacyMetaPool: true},
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0x8fe44f5cce02D5BE44e3446bBc2e8132958d22B8"),
	// 		[]token.Token{
	// 			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5ce9F0B6AFb36135b5ddBF11705cEB65E634A9dC"), 18), // atUST
	// 			rose,
	// 		},
	// 		curve.V1Config{LegacyMetaPool: true},
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0xa34315F1ef49392387Dd143f4578083A9Bd33E94"),
	// 		[]token.Token{
	// 			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xDA2585430fEf327aD8ee44Af8F1f989a2A91A3d2"), 18), // FRAX
	// 			rose,
	// 		},
	// 		curve.V1Config{LegacyMetaPool: true},
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0xD6cb7Bb7D63f636d1cA72A1D3ed6f7F67678068a"),
	// 		[]token.Token{
	// 			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5C92A4A7f59A9484AFD79DbE251AD2380E589783"), 18), // BUSD
	// 			rose,
	// 		},
	// 		curve.V1Config{LegacyMetaPool: true},
	// 	).AddMetaWithConfig(
	// 		common.HexToAddress("0x65a761136815B45A9d78d9781d22d47247B49D23"),
	// 		[]token.Token{
	// 			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xdFA46478F9e5EA86d57387849598dbFB2e964b02"), 18), // MAI
	// 			rose,
	// 		},
	// 		curve.V1Config{LegacyMetaPool: true},
	// 	),
	// )
}

func registerAuroraNerves(ctx protocol.Context) {
	chain.Assert(chain.Aurora, ctx.ChainId())

	// TrisolarisStable
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.TrisolarisStable,
			common.HexToAddress("0x2CB45Edb4517d5947aFdE3BEAbF95A582506858B"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0x13e7a001EC72AB30D66E2f386f677e25dCFF5F59"),
			common.HexToAddress("0x5EB99863f7eFE88c447Bc9D52AA800421b1de6c9"),
			auroraTokens["usdc"], auroraTokens["usdt"],
		).Add(
			common.HexToAddress("0x458459E48dbAC0C8Ca83F8D0b7b29FEfE60c3970"),
			common.HexToAddress("0x87BCC091d0A7F9352728100268Ac8D25729113bB"),
			auroraTokens["usdc"], auroraTokens["usdt"],
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x5183e1B1091804BC2602586919E6880ac1cf2896"), 18), // USN
		),
	)

	// Synapse
	// ctx.MustRegisterFactory(
	// 	nerve.NewNerveProtocolFactory(
	// 		ctx,
	// 		name.SynapseAurora,
	// 		common.HexToAddress("0x104127CCd4b1378898916894EB59c97E690b6E9E"),
	// 		nerve.SynapseAbi,
	// 	).Add(
	// 		common.HexToAddress("0xcEf6C2e20898C2604886b888552CA6CcF66933B0"),
	// 		common.HexToAddress("0xEAdC3524f3F007cdC5104BF28663b1141D3e3127"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x07379565cD8B0CaE7c60Dc78e7f601b34AF2A21c"), 18), // nUSD
	// 		auroraTokens["usdc"], auroraTokens["usdt"],
	// 	),
	// )

	// Frax
	// ctx.MustRegisterFactory(
	// 	nerve.NewNerveProtocolFactory(
	// 		ctx,
	// 		name.FraxAurora,
	// 		common.HexToAddress("0xcCC1BF43BB1a226Aee3D898ACB5f2B65e181Aeb5"),
	// 		nerve.SynapseAbi,
	// 	).Add(
	// 		common.HexToAddress("0x962f8Ee7189e6b77d798BeF941951F5c65DB001E"),
	// 		common.HexToAddress("0x35Aba9B269Af8261B797f48b74195f61a68d9F45"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xE4B9e004389d91e4134a28F19BD833cBA1d994B6"), 18), // FRAX
	// 		auroraTokens["usdc"],
	// 	),
	// )

	// Bastion
	// ctx.MustRegisterFactory(
	// 	nerve.NewNerveProtocolFactory(
	// 		ctx,
	// 		name.Bastion,
	// 		common.HexToAddress("0x00000fc3E1d134BdC21E2A0dcD343CfE68e8610d"),
	// 		nerve.SynapseAbi,
	// 	).Add(
	// 		common.HexToAddress("0x6287e912a9Ccd4D5874aE15d3c89556b2a05f080"),
	// 		common.HexToAddress("0x0039f0641156cac478b0DebAb086D78B66a69a01"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x845E15A441CFC1871B7AC610b0E922019BaD9826"), 8), // cUSDT
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe5308dc623101508952948b141fD9eaBd3337D99"), 8), // cUSDC
	// 	),
	// )
}
