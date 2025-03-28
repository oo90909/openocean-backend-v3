package gambit

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/gambit"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var (
	vaultAbi          = abis.Get(gambit.VaultABI)
	metavaultAbi      = abis.Get(gambit.MetavaultABI)
	equityAbi         = abis.Get(gambit.EquityABI)
	kinetixAbi        = abis.Get(gambit.KinetixABI)
	quickAbi          = abis.Get(gambit.QuickABI)
	navigatorAbi      = abis.Get(gambit.NavigatorABI)
	vaultPriceFeedAbi = abis.Get(gambit.VaultPriceFeedABI)
	fastPriceFeedAbi  = abis.Get(gambit.FastPriceFeedABI)
)

type V1Variant string

const (
	V1VariantDefault   V1Variant = "Usdg"
	V1VariantMetavault V1Variant = "Usdm"
	V1VariantEquity    V1Variant = "Usde"
	V1VariantQuick     V1Variant = "Usdq"
	V1VariantKinetix   V1Variant = "Usdk"
	V1VariantNavigator V1Variant = "Usdn"
	V1VariantAmped     V1Variant = "Usdg"
)

func (v V1Variant) abi() *abi.ABI {
	switch v {
	case V1VariantMetavault:
		return metavaultAbi
	case V1VariantEquity:
		return equityAbi
	case V1VariantKinetix:
		return kinetixAbi
	case V1VariantQuick:
		return quickAbi
	case V1VariantNavigator:
		return navigatorAbi
	default:
		return vaultAbi
	}
}

type GambitV1ProtocolFactory struct {
	protocol.BaseFactory

	protocol *gambitV1Protocol
}

func NewGambitV1ProtocolFactory(
	ctx protocol.Context,
	name name.ProtocolName,
	vault common.Address,
	variant V1Variant,
	tokens ...token.Token,
) protocol.Factory {
	f := new(GambitV1ProtocolFactory)
	f.EnsureBaseFactory(ctx, vault, name)

	p := &gambitV1Protocol{
		variant: variant,
		tokens:  tokens,
	}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{vault}, p.processLog)
	p.EnsureBaseProtocol(f, vault)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	p.Abi = variant.abi()
	f.protocol = p

	return f
}

func (f *GambitV1ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *GambitV1ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.initialized.Load() && p.Supports(from) && p.Supports(to) {
		return []protocol.Protocol{p}
	}
	return nil
}
