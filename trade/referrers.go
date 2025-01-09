package trade

import "github.com/ethereum/go-ethereum/common"

var (
	Defillama = common.HexToAddress("0x5521c3dfd563d48ca64e132324024470f3498526")
	Symbiosis = common.HexToAddress("0x3254ae00947e44b7fd03f50b93b9acfed59f9620")
	Squid     = common.HexToAddress("0xd05d3c14d543cebafde7184d7951ac97947ce2ee")
	Metamask  = common.HexToAddress("0xef53a4bd0e16ccc9116770a41c4bd3ad1147bd4f")
	Web       = common.HexToAddress("0x3487ef9f9b36547e43268b8f0e2349a226c70b53")
	Mobile    = common.HexToAddress("0x40603469c577b1db3d401155901a276f604436f4")
	Mtop      = common.HexToAddress("0xc4f9da423abc6927997838153ea18f1abf9d5a98")
	Degen     = common.HexToAddress("0xB8E8553E7a7DD8aF4aE7349E93c5ED07c22d3cCf")
)

func FlagsOfReferrer(flags SwapFlags, referrer common.Address) SwapFlags {
	if referrer == Defillama {
		flags = flags.Set(DisableGasOptimization)
	}
	if referrer == Symbiosis {
		flags = flags.Set(DisableDirectRoute, DisableEffectiveInput)
	}
	if referrer == Squid {
		flags = flags.Set(DisableDirectRoute)
	}
	// if referrer == Web || referrer == Mobile {
	// 	flags = flags.Set(EnableGmxV2)
	// }
	if disableRfqForReferrer(referrer) {
		flags = flags.Set(DisableRfqProtocols)
	}
	if referrer == Degen {
		flags = flags.Set(EnableDegen)
	}
	return flags
}

func disableRfqForReferrer(referrer common.Address) bool {
	return referrer == Defillama || referrer == Symbiosis || referrer == Squid || referrer == Metamask
}
