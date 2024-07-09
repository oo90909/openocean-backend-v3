package woo

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/woo"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type WooV2ProtocolFactory struct {
	protocol.BaseFactory

	protocol *wooV2Protocol
}

func NewWooV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool, helper common.Address) protocol.Factory {
	f := new(WooV2ProtocolFactory)
	f.EnsureBaseFactory(ctx, pool, name)

	p := &wooV2Protocol{helper: helper}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, p.processLog)
	p.EnsureBaseProtocol(f, pool)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(woo.WooPoolV2ABI)
	if p.ChainId() == chain.Arbitrum {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(10 * time.Second)
	} else {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	}
	f.protocol = p

	return f
}

func (f *WooV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *WooV2ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.initialized.Load() && p.Supports(from) && p.Supports(to) {
		return []protocol.Protocol{p}
	}
	return nil
}
