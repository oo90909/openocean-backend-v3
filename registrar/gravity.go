package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/algebra"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/name"
	"backend.v3/protocol/solidly"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerGravityFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wg, nil))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiGravity,
		common.HexToAddress("0x8c7d3063579bdb0b90997e18a770eae32e1ebb08"),
		common.HexToAddress("0x81f30003e1d02901b160dd9c9a4f4209febdac39"),
		izumi.ExtendedFees,
	))

	// CamelotV2
	ctx.MustRegisterFactory(solidly.NewCamelotLikeProtocolFactory(
		ctx,
		name.CamelotGravity,
		common.HexToAddress("0x7d8c6b58ba2d40fc6e34c25f9a488067fe0d2db4"),
		solidly.CamelotFactoryAbi,
	))

	// CamelotV3
	ctx.MustRegisterFactory(algebra.NewAlgebraProtocolFactory(
		ctx,
		name.CamelotV3Gravity,
		common.HexToAddress("0x10aA510d94E094Bd643677bd2964c3EE085Daffc"),
		algebra.Config{
			Variant:             variant.CamelotV3,
			StateMulticall:      common.HexToAddress("0x6dd434082EAB5Cd134B33719ec1FF05fE985B97b"),
			StateMulticallAbi:   algebra.V19StateMulticallAbi,
			StatePoolNormalizer: algebra.AlgebraV19StatePoolNormalizer,
			FlatTicks:           true,
		},
	))

}
