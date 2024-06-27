package registrar

import (
	"backend.v3/protocol"
	"backend.v3/protocol/izumi"
	"backend.v3/protocol/name"
	"backend.v3/protocol/wrapper"
	"github.com/ethereum/go-ethereum/common"
)

func registerOntEvmFactories(ctx protocol.Context) {
	ctx.MustRegisterFactory(wrapper.NewNativeWrapperFactory(ctx, name.Wone, nil))

	// iZUMi
	ctx.MustRegisterFactory(izumi.NewIzumiProtocolFactory(
		ctx,
		name.IzumiOnt,
		common.HexToAddress("0x8c7d3063579BdB0b90997e18A770eaE32E1eBb08"),
		common.HexToAddress("0x2B5F704aB7061FB4DBfc5876B024F4BDB2f5E8b6"),
		izumi.DefaultFees,
	))
}
