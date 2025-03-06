package trade

import (
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

var (
	Defillama = common.HexToAddress("0x5521c3dfd563d48ca64e132324024470f3498526")
	Symbiosis = common.HexToAddress("0x3254ae00947e44b7fd03f50b93b9acfed59f9620")
	Squid     = common.HexToAddress("0xd05d3c14d543cebafde7184d7951ac97947ce2ee")
	Metamask  = common.HexToAddress("0xef53a4bd0e16ccc9116770a41c4bd3ad1147bd4f")
	Web       = common.HexToAddress("0x3487ef9f9b36547e43268b8f0e2349a226c70b53")
	Mobile    = common.HexToAddress("0x40603469c577b1db3d401155901a276f604436f4")
	Mtop      = common.HexToAddress("0xc4f9da423abc6927997838153ea18f1abf9d5a98")
	Euler     = common.HexToAddress("0xcAD001c30E96765aC90307669d578219D4fb1DCe")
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
	return flags
}

func ConnectorsOfReferrer(chainId chain.ChainId, referrer common.Address) []common.Address {
	if chainId == chain.Eth && referrer == Euler {
		return []common.Address{
			common.HexToAddress("0xD9A442856C234a39a81a089C06451EBAa4306a72"), // pufETH
			common.HexToAddress("0x35fA164735182de50811E8e2E824cFb9B6118ac2"), // eETH
			common.HexToAddress("0xbf5495Efe5DB9ce00f80364C8B423567e58d2110"), // ezETH
			common.HexToAddress("0x657e8C867D8B37dCC18fA4Caead9C45EB088C642"), // eBTC
			common.HexToAddress("0xF469fBD2abcd6B9de8E169d128226C0Fc90a012e"), // pumpBTC
			common.HexToAddress("0x1202F5C7b4B9E47a1A484E8B270be34dbbC75055"), // wstUSR
		}
	}
	return nil
}

func disableRfqForReferrer(referrer common.Address) bool {
	return referrer == Defillama || referrer == Symbiosis || referrer == Squid || referrer == Metamask
}
