package stabull

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/stabull"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type StabullProtocolFactory struct {
	protocol.BaseFactory

	protocol *stabullProtocol
}

func NewStabullProtocolFactory(ctx protocol.Context, name name.ProtocolName, curveFactory, assimilatorFactory common.Address, quote token.Token, bases []token.Token) protocol.Factory {
	f := new(StabullProtocolFactory)
	f.EnsureBaseFactory(ctx, curveFactory, name)

	p := &stabullProtocol{quote: quote, bases: bases, assimilatorFactory: assimilatorFactory}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{curveFactory}, nil)
	p.EnsureBaseProtocol(f, curveFactory)
	p.Abi = abis.Get(stabull.StabullCurveABI)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(15 * time.Second)
	f.protocol = p

	return f
}

func (f *StabullProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *StabullProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.initialized.Load() && (from.Equals(p.quote) && p.Supports(to) || to.Equals(p.quote) && p.Supports(from)) {
		return []protocol.Protocol{p}
	}
	return nil
}
