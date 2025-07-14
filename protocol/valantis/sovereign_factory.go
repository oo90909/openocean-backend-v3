package valantis

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/valantis"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type SovereignProtocolFactory struct {
	protocol.BaseFactory

	protocol *sovereignProtocol
}

// 0x5365b6ef09253c7abc0a9286ec578a9f4b413b7d
func NewSovereignProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, token0, token1 token.Token) protocol.Factory {
	f := new(SovereignProtocolFactory)
	f.EnsureBaseFactory(ctx, pool, name)

	p := &sovereignProtocol{token0: token0, token1: token1}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil)
	p.EnsureBaseProtocol(f, pool)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(valantis.SovereignPoolABI)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	f.protocol = p

	return f
}

func (f *SovereignProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *SovereignProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.initialized.Load() && p.Supports(from) && p.Supports(to) {
		return []protocol.Protocol{p}
	}
	return nil
}
