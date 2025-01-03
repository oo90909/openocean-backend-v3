package usdx

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/usdx"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type UsdxProtocolFactory struct {
	protocol.BaseFactory

	quote    token.Token
	protocol *usdxProtocol
}

func NewUsdxProtocolFactory(ctx protocol.Context, name name.ProtocolName, sales common.Address, quote token.Token) protocol.Factory {
	f := new(UsdxProtocolFactory)
	f.quote = quote
	f.EnsureBaseFactory(ctx, sales, name)

	p := &usdxProtocol{sales: sales}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{sales}, p.processLog)
	p.EnsureBaseProtocol(f, sales)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(usdx.UsdxSalesABI)
	if p.ChainId() == chain.Arbitrum {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(10 * time.Second)
	} else {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	}
	f.protocol = p

	return f
}

func (f *UsdxProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *UsdxProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.initialized.Load() && p.Supports(from) && to.Equals(f.quote) {
		return []protocol.Protocol{p}
	}
	return nil
}
