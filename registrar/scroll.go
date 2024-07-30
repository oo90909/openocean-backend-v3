package registrar

import (
	"math/big"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/syncswap"
	"backend.v3/protocol/uniswap"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerScrollFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.WethScroll, nil))

	// SyncSwapClassic
	ctx.MustRegisterFactory(syncswap.NewSyncSwapClassicProtocolFactory(
		ctx,
		name.SyncSwapClassicScroll,
		common.HexToAddress("0x37BAc764494c8db4e54BDE72f6965beA9fa0AC2d"),
		common.HexToAddress("0x7160570BB153Edd0Ea1775EC2b2Ac9b65F1aB61B"),
	))

	// SyncSwapStable
	ctx.MustRegisterFactory(syncswap.NewSyncSwapStableProtocolFactory(
		ctx,
		name.SyncSwapStableScroll,
		common.HexToAddress("0xE4CF807E351b56720B17A59094179e7Ed9dD3727"),
		common.HexToAddress("0x7160570BB153Edd0Ea1775EC2b2Ac9b65F1aB61B"),
	))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiScroll,
		common.HexToAddress("0x8c7d3063579BdB0b90997e18A770eaE32E1eBb08"),
		common.HexToAddress("0x9F92b2706c643ae6FDF2e9ca472f0E48497385f1"),
		izumi.ExtendedFees,
	))

	// Metavault
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.MetavaultScroll,
		common.HexToAddress("0xCc570Ec20eCB62cd9589FA33724514BDBc98DC7E"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))
	ctx.MustRegisterFactory(
		uniswap.NewUniswapV3ProtocolFactory(
			ctx,
			name.MetavaultLinea,
			common.HexToAddress("0x9367c561915f9D062aFE3b57B18e30dEC62b8488"),
			uniswap.DefaultV3Fees,
			uniswap.UniswapV3FactoryAbi,
			uniswap.V3Config{
				Variant:        variant.Metavault,
				StateMulticall: common.HexToAddress("0xba6c1933235fECa781fe896562895AdB59dedb8C"),
			},
		),
	)

	// Zebra
	ctx.MustRegisterFactory(uniswap.NewUniswapV2LikeProtocolFactory(
		ctx,
		name.Zebra,
		common.HexToAddress("0xa63eb44c67813cad20A9aE654641ddc918412941"),
		&uniswap.Fee{Numerator: 3, Denominator: 1000},
		uniswap.UniswapV2FactoryAbi,
	))

	// Keller
	ctx.MustRegisterFactory(
		solidly.NewSolidlyLikeProtocolFactory(
			ctx,
			name.Keller,
			common.HexToAddress("0xbc83f7dF70aE8A3e4192e1916d9D0F5C2ee86367"),
			&solidly.Fee{
				FeeCalls: func(pool common.Address, stable bool) []*multicall.ContractCall {
					mc := multicall.NewContract(common.HexToAddress("0xbc83f7dF70aE8A3e4192e1916d9D0F5C2ee86367"), solidly.FeeFactoryAbi)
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

	// SyncSwapAquaV2.1
	ctx.MustRegisterFactory(syncswap.NewSyncSwapAquaProtocolFactory(
		ctx,
		name.SyncSwapAquaV21Scroll,
		common.HexToAddress("0x87aeb51d606056F48D241C4072f55ACd9D937018"),
		common.HexToAddress("0xdfB26ACd0C1754194b0FbC9BCA681c4321132611"),
	))

}
