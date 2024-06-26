package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/curve"
	"backend.v3/protocol/name"
	"backend.v3/protocol/nerve"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func registerCronosFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wcro, nil))

	// Vvs
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Vvs,
		common.HexToAddress("0x3b44b2a187a7b3824131f8db5a74194d0a42fc15"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// MMFinance
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MmfCronos,
		common.HexToAddress("0xd590cC180601AEcD6eeADD9B7f2B7611519544f4"),
		&uniswap.Fee{
			Numerator:   17,
			Denominator: 10000,
			NumeratorCall: func(pool common.Address) *multicall.ContractCall {
				mc := multicall.NewContract(pool, uniswap.FeePoolAbi)
				return mc.Call("swapFee")
			},
			Normalizer: func(fee any) *big.Int { return big.NewInt(int64(fee.(uint32))) },
		},
		uniswap.UniswapV2FactoryAbi,
	))

	// CronaSwap
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.CronaSwap,
		common.HexToAddress("0x73A48f8f521EB31c55c0e1274dB0898dE599Cb11"),
		&uniswap.Fee{Numerator: 25, Denominator: 10000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Crodex
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Crodex,
		common.HexToAddress("0xe9c29cB475C0ADe80bE0319B74AD112F1e80058F"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	usdc := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xc21223249CA28397B4B6541dfFaEcC539BfF0c59"), 6)
	usdt := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x66e428c3f67a68878562e79A0234c1F83c208770"), 6)
	dai := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xF2001B145b43032AAF5Ee2884e456CCd805F677D"), 18)

	// Ferro
	ctx.MustRegisterFactory(
		nerve.NewNerveProtocolFactory(
			ctx,
			name.Ferro,
			common.HexToAddress("0xc6E71700c53F8687959C4D79Df0efeD47A4b11F5"),
			nerve.SynapseAbi,
		).Add(
			common.HexToAddress("0xe8d13664a42B338F009812Fa5A75199A865dA5cD"),
			common.HexToAddress("0x71923713685770D04d69d103008aafFeeBC31BDe"),
			dai, usdc, usdt,
		),
	)

	// Annex
	ctx.MustRegisterFactory(
		curve.NewStaticCurveV1ProtocolFactory(
			ctx,
			name.AnnexCronos,
			common.HexToAddress("0x50086caf6a8b4aEF941D6512aD0d2a25c48469A9"),
		).AddWithPoolToken(
			common.HexToAddress("0xC0465289ffd82cd1200e64629866da0042b9bcFe"),
			[]token.Token{
				usdc,
				usdt,
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x6aB6d61428fde76768D7b45D8BFeec19c6eF91A8"), 18), // BUSD
				token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x87EFB3ec1576Dec8ED47e58B832bEdCd86eE186e"), 18), // TUSD
				dai,
			},
			common.HexToAddress("0xa19Eb451c24cB5D1475628F8fA08fA0F2D56A661"),
		),
	)
}
