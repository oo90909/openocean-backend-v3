package registrar

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/angle"
	"backend.v3/protocol/balancer"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/name"
	"backend.v3/protocol/pendle"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/staking"
	"backend.v3/protocol/traderjoe"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/valantis"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var hyperTokens = map[string]token.Token{
	"USDe":  token.NewPartialToken(chain.Hyper, common.HexToAddress("0x5d3a1Ff2b6BAb83b63cd9AD0787074081a52ef34"), 18),
	"usdt0": token.NewPartialToken(chain.Hyper, common.HexToAddress("0xB8CE59FC3717ada4C02eaDF9682A9e934F625ebb"), 6),
	"USH":   token.NewPartialToken(chain.Hyper, common.HexToAddress("0x8fF0dd9f9C40a0d76eF1BcFAF5f98c1610c74Bd8"), 18),
}

func registerHyperFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Whyper, nil))

	// HyperSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.HyperSwapV2,
		common.HexToAddress("0x724412C00059bf7d6ee7d4a1d0D5cd4de3ea1C48"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	).Disable(
		common.HexToAddress("0xe107Ed81e16dd31099839C98A8575c41907d9a68"),
	))

	// HyperSwapV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.HyperSwapV3,
			common.HexToAddress("0xB1c0fa0B789320044A6F623cFe5eBda9562602E3"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.HyperSwap,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)

	// Hypurr
	ctx.MustRegisterFactory(
		wrapper.NewAaveProtocolFactory(
			ctx,
			name.Hypurr,
			common.HexToAddress("0xceCcE0EB9DD2Ef7996e01e25DD70e461F918A14b"),
			3,
		),
	)

	// KittenSwap
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.KittenSwap,
			common.HexToAddress("0xDa12F450580A4cc485C3b501BAB7b0B3cbc3B31B"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xDa12F450580A4cc485C3b501BAB7b0B3cbc3B31B"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)
	// KittenSwapCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.KittenSwapCL,
			common.HexToAddress("0x2E08F5Ff603E4343864B14599CAeDb19918BDCaF"),
			[]uint64{1, 200, 2000},
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.VelodromeV3,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(common.HexToAddress("0x2E08F5Ff603E4343864B14599CAeDb19918BDCaF"), uniswap.CanonicalFactoryAbi)
						return mc.Call("getSwapFee", pool)
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// Laminar
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Laminar,
		common.HexToAddress("0x8f45c2143a875de1e31b1c3f523b4c6529e11615"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.LaminarV3,
			common.HexToAddress("0x40059a6f242c3de0e639693973004921b04d96ad"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Laminar,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)

	// Valantis
	ctx.MustRegisterFactory(
		valantis.NewSovereignProtocolFactory(
			ctx,
			name.Valantis,
			common.HexToAddress("0x5365b6ef09253c7abc0a9286ec578a9f4b413b7d"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfFaa4a3D97fE9107Cef8a3F48c069F577Ff76cC1"), 18), //stHYPE
			token.EtherOnChain(ctx.ChainId()).Wrapped(),
		),
	)
	// ctx.MustRegisterFactory(
	// 	valantis.NewSovereignProtocolFactory(
	// 		ctx,
	// 		name.Valantis,
	// 		common.HexToAddress("0x88B214eC94276B825E641820D5C97a9042F9Dd60"),
	// 		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xfD739d4e423301CE9385c1fb8850539D657C296D"), 18), //kHYPE
	// 		token.EtherOnChain(ctx.ChainId()).Wrapped(),
	// 	),
	// )

	// Gliquid
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.Gliquid,
		common.HexToAddress("0x10253594A832f967994b44f33411940533302ACb"),
		algebra.Config{
			Variant:        variant.Gliquid,
			StateMulticall: common.HexToAddress("0x5d5064f5Fd1cfd15Ec708Dca99A94256b28054ef"),
			FlatTicks:      true,
		},
	))

	// HyperChonk
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.HyperChonk,
		balancer.PoolTypeStable,
		common.HexToAddress("0xcb2dcB9905c6844EF33586A75402d6431b151418"),
		common.HexToAddress("0xbc198EBF1eBDdE1209716B149b11713CC7F40B83"),
		common.HexToAddress("0x6c63890351189086CADE327b7cB6b853dF933072"),
	))

	// HybraV2
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Hybra,
			common.HexToAddress("0x9c7397c9C5ecC400992843408D3A283fE9108009"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x9c7397c9C5ecC400992843408D3A283fE9108009"), solidly.FeeFactoryAbi)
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

	// HybraCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.HybraCL,
			common.HexToAddress("0x2dC0Ec0F0db8bAF250eCccF268D7dFbF59346E5E"),
			append(uniswap.DefaultV3Fees, 200, 2500, 7500),
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Hybra,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)

	// Ramses
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.RamsesV3Hyper,
			common.HexToAddress("0x83341F891f898cb5E0cacC8a70501BBa83d9CecF"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x83341F891f898cb5E0cacC8a70501BBa83d9CecF"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("pairFee", pool)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, big.NewInt(1_000_000)
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)

	// RamsesCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.RamsesV3CLHyper,
			common.HexToAddress("0xA87c8308722237F6442Ef4762B7287afB84fB191"),
			[]uint64{1, 5, 10, 50, 100, 200},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.RamsesV3,
				StateMulticall: common.HexToAddress("0xA9f983a0D33a6Fa782ddD29C93649F7D65dF4DD9"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
						return mc.Call("fee")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// ProjectX
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.ProjectX,
			common.HexToAddress("0xFf7B3e8C00e57ea31477c32A5B52a58Eea47b072"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.ProjectX,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)

	ctx.MustRegisterFactory(traderjoe.NewTraderJoeV21ProtocolFactory(
		ctx,
		name.HyperBrick,
		common.HexToAddress("0x4A1EFb00B4Ad1751FC870C6125d917C3f1586600"),
		common.HexToAddress("0x45756f017FD85563a1761B89EAF69B2E5D06aAaA"),
		traderjoe.DefaultBinSteps,
	))

	// BalancerV3
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableHyper,
		common.HexToAddress("0x3f170631ed9821Ca51A59D996aB095162438DC10"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x9dd5Db2d38b50bEF682cE532bCca5DfD203915E1"),
		common.HexToAddress("0x5DbAd78818D4c8958EfF2d5b95b28385A22113Cd"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3GyroEHyper,
		balancer.PoolTypeGyroE,
		common.HexToAddress("0x6817149cb753BF529565B4D023d7507eD2ff4Bc0"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x9dd5Db2d38b50bEF682cE532bCca5DfD203915E1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3StableHyper,
		balancer.PoolTypeStable,
		common.HexToAddress("0x96484f2aBF5e58b15176dbF1A799627B53F13B6d"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x9dd5Db2d38b50bEF682cE532bCca5DfD203915E1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3ProtocolFactory(
		ctx,
		name.BalancerV3WeightedHyper,
		balancer.PoolTypeWeighted,
		common.HexToAddress("0xE3881627B8DeeBCCF9c23B291430a549Fc0bE5F7"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x9dd5Db2d38b50bEF682cE532bCca5DfD203915E1"),
	))
	ctx.MustRegisterFactory(balancer.NewBalancerV3StableSurgeProtocolFactory(
		ctx,
		name.BalancerV3StableHyper,
		common.HexToAddress("0xBDbADc891BB95DEE80eBC491699228EF0f7D6fF1"),
		common.HexToAddress("0xbA1333333333a1BA1108E8412f11850A5C319bA9"),
		common.HexToAddress("0x9dd5Db2d38b50bEF682cE532bCca5DfD203915E1"),
		common.HexToAddress("0x5DbAd78818D4c8958EfF2d5b95b28385A22113Cd"),
	))

	// Pendle
	ctx.MustRegisterFactory(
		pendle.NewPendleProtocolFactory(
			ctx,
			name.PendleHyper,
			common.HexToAddress("0x888888888889758F76e7103c6CbF23ABbF58F946"),
			"https://api-v2.pendle.finance",
		),
	)

	// HX
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.HX,
		common.HexToAddress("0x41ba59415eC75AC4242dd157F2a7A282F1e75652"),
		algebra.Config{
			Variant:        variant.Hx,
			StateMulticall: common.HexToAddress("0x5d5064f5Fd1cfd15Ec708Dca99A94256b28054ef"),
			FlatTicks:      true,
		},
	))

	// Upheaval
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UpheavalV3,
			common.HexToAddress("0x2566163ea012C9E67c1C7080e0a073f20B548030"),
			uniswap.DefaultPancakeV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:             variant.Upheaval,
				StateMulticall:      common.HexToAddress("0x8b8a05D65a9d69d463eAA3197ce1FB96f51b36f6"),
				StateMulticallAbi:   uniswap.PancakeV3StateMulticallAbi,
				StatePoolNormalizer: uniswap.PancakeV3StatePoolNormalizer,
			},
		),
	)

	// KittenSwapV4
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.KittenSwapV4,
		common.HexToAddress("0x5f95E92c338e6453111Fc55ee66D4AafccE661A7"),
		algebra.Config{
			Variant:        variant.KittenSwap,
			StateMulticall: common.HexToAddress("0x5d5064f5Fd1cfd15Ec708Dca99A94256b28054ef"),
			FlatTicks:      true,
		},
	))

	// Hyperpie
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactoryWithVariant(
			ctx,
			name.Hyperpie,
			common.HexToAddress("0xeaf40318453a81993569b14b898aac31df6133fa"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xeaf40318453a81993569b14b898aac31df6133fa"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
			solidly.VariantHyperpie,
		),
	)

	// Parallel
	ctx.MustRegisterFactory(
		angle.NewAngleTransmuterFactory(
			ctx,
			name.ParallelHyper,
			common.HexToAddress("0x1250304F66404cd153fA39388DDCDAec7E0f1707"),
		),
	)
	ctx.MustRegisterFactory(
		staking.NewOethWrapperFactory(
			ctx,
			name.ParallelHyper,
			token.NewPartialToken(chain.Hyper, common.HexToAddress("0xBE65F0F410A72BeC163dC65d46c83699e957D588"), 18), // USDp
			token.NewPartialToken(chain.Hyper, common.HexToAddress("0x9B3a8f7CEC208e247d97dEE13313690977e24459"), 18), // sUSDp
		),
	)

	// UltraSolidV3
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.UltraSolidV3,
			common.HexToAddress("0xD883a0B7889475d362CEA8fDf588266a3da554A1"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.UltraSolid,
				StateMulticall: common.HexToAddress("0x81f30003E1D02901b160dd9c9a4F4209FebDAC39"),
			},
		),
	)

	// HybraCLV4
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.HybraCLV4,
			common.HexToAddress("0x32b9dA73215255d50D84FeB51540B75acC1324c2"),
			[]uint64{1, 4, 10, 50, 100, 150, 200},
			uniswap.CanonicalFactoryAbi,
			uniswap.V3Config{
				Variant:        variant.HybraCL,
				StateMulticall: common.HexToAddress("0xd82b41ea4E9dd955A87d2Bf6d4087926e377Bb66"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
						return mc.Call("fee")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// RamsesCL
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.RamsesV3CLNewHyper,
			common.HexToAddress("0x07E60782535752be279929e2DFfDd136Db2e6b45"),
			[]uint64{1, 5, 10, 50, 100, 200},
			uniswap.SolidlyV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.RamsesV3New,
				StateMulticall: common.HexToAddress("0xA9f983a0D33a6Fa782ddD29C93649F7D65dF4DD9"),
				Fee: &uniswap.Fee{
					NumeratorCall: func(pool common.Address) *multicall.ContractCall {
						mc := multicall.NewContract(pool, uniswap.UniswapV3PoolAbi)
						return mc.Call("fee")
					},
					Normalizer: func(fee any) *big.Int {
						return fee.(*big.Int)
					},
				},
			},
		),
	)

	// Nest
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.NestV2,
			common.HexToAddress("0x889Fd0aDA8453C7619cD7f11E9029a1f0848Fdf5"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0x889Fd0aDA8453C7619cD7f11E9029a1f0848Fdf5"), solidly.FeeFactoryAbi)
					return []*multicall.ContractCall{mc.Call("getFee", pool, stable)}
				},
				Normalizer: func(result []any, stable bool) ([]*big.Int, *big.Int) {
					return []*big.Int{result[0].(*big.Int)}, solidly.DefaultFeeDenominator
				},
			},
			solidly.SolidlyFactoryAbi,
		),
	)
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.NestV3,
		common.HexToAddress("0xF77Bd082c627aA54591cF2f2EaA811fd1AB3b1F3"),
		algebra.Config{
			Variant:        variant.Nest,
			StateMulticall: common.HexToAddress("0x5d5064f5Fd1cfd15Ec708Dca99A94256b28054ef"),
			FlatTicks:      true,
		},
	))

	registerHyperCurves(ctx)
}

func registerHyperCurves(ctx protocol.Context) {
	chain.Assert(ctx.ChainId(), chain.Hyper)

	// Curve
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.CurveHyper,
			common.HexToAddress("0xc79D1624Cb4119F9AaB8c522f31b3f0F229C39E9"), // factory
		).AddNg(
			common.HexToAddress("0xAA00BF46394774938922E282f6C4B07F5059651F"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x02c6a2fA58cC01A18B8D9E00eA48d65E4dF26c70"), 18), //feUSD
			hyperTokens["USDe"],
		).AddNg(
			common.HexToAddress("0xC8819A6cE017139CceB5710b44be104667187A7C"),
			hyperTokens["usdt0"],
			hyperTokens["USDe"],
		).AddNg(
			common.HexToAddress("0x35d5854E6697396129395Ba0a41149d4057174C2"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x211Cc4DD073734dA055fbF44a2b4667d5E5fE5d2"), 18), //sUSDe
			hyperTokens["USDe"],
		).AddNg(
			common.HexToAddress("0x70ac2feeB9ab4417591a97AD2607DD0E87bb3e33"),
			hyperTokens["USH"],
			hyperTokens["usdt0"],
		).AddNg(
			common.HexToAddress("0x3Bee53e887D52d9CBa177396AA44810904D501fF"),
			hyperTokens["USH"],
			hyperTokens["USDe"],
		).AddNg(
			common.HexToAddress("0xD60BD6a2771fb1201edADb5B0a5C5b1134C44120"),
			token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x0aD339d66BF4AeD5ce31c64Bc37B3244b6394A77"), 18), //USR
			hyperTokens["usdt0"],
		),
	)

	// CurveV2
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV2ProtocolFactory(
			ctx,
			name.CurveV2Hyper,
			common.HexToAddress("0x5EF72230578b3e399E6C6F4F6360edF95e83BBfd"),
		).AddWithConfig(
			common.HexToAddress("0x3bfD9b2bC7F536CDC1179371AF9d46Abd1A457be"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x9b498C3c8A0b8CD8BA1D9851d40D186F1872b44E"), 18), //PURR
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
			},
			curve.V2Config{Gas: 160_000, PoolToken: common.HexToAddress("0x3bfD9b2bC7F536CDC1179371AF9d46Abd1A457be")},
		).AddWithConfig(
			common.HexToAddress("0x513Fd781e908540030FbFfB88BeBf0f21FFfd4E0"),
			[]token.Token{
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x52e444545fbE9E5972a7A371299522f7871aec1F"), 18), //JEFF
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
			},
			curve.V2Config{Gas: 140_000, PoolToken: common.HexToAddress("0x513Fd781e908540030FbFfB88BeBf0f21FFfd4E0")},
		).AddWithConfig(
			common.HexToAddress("0x2421176AeA0dEF263805a9C87F6c9d10147b8A93"),
			[]token.Token{
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x11735dBd0B97CfA7Accf47d005673BA185f7fd49"), 18), //CATBAL
			},
			curve.V2Config{Gas: 140_000, PoolToken: common.HexToAddress("0x2421176AeA0dEF263805a9C87F6c9d10147b8A93")},
		).AddWithConfig(
			common.HexToAddress("0x749eF4ab10aef61151E14C9336B07727ffA5a323"),
			[]token.Token{
				hyperTokens["USH"],
				token.EtherOnChain(ctx.ChainId()).Wrapped(),
			},
			curve.V2Config{Gas: 180_000, PoolToken: common.HexToAddress("0x749eF4ab10aef61151E14C9336B07727ffA5a323")},
		),
	)

}
