package angle

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/angle"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type AngleTransmuterProtocolFactory struct {
	protocol.BaseFactory

	protocol *angleTransmuterProtocol
}

func NewAngleTransmuterFactory(ctx protocol.Context, name name.ProtocolName, address common.Address) protocol.Factory {
	f := new(AngleTransmuterProtocolFactory)
	f.EnsureBaseFactory(ctx, address, name)

	p := &angleTransmuterProtocol{}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(angle.AngleTransmuterABI)
	if p.ChainId() == chain.Arbitrum {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(10 * time.Second)
	} else {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	}
	f.protocol = p

	return f
}

func (f *AngleTransmuterProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *AngleTransmuterProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.initialized.Load() && p.Supports(from) && p.Supports(to) {
		return []protocol.Protocol{p}
	}
	return nil
}
