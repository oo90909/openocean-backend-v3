package psm

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/psm"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type SUsdsProtocolFactory struct {
	protocol.BaseFactory

	usds  token.Token
	susds token.Token
	p     protocol.Protocol
}

func NewSUsdsProtocolFactory(ctx protocol.Context, name name.ProtocolName, usds, susds token.Token) *SUsdsProtocolFactory {
	f := &SUsdsProtocolFactory{usds: usds, susds: susds}
	f.EnsureBaseFactory(ctx, susds.Address(), name)

	p := &susdsProtocol{usds: usds, susds: susds}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{susds.Address()}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
	p.EnsureBaseProtocol(f, susds.Address())
	p.Flgs.Sendable = true
	p.Abi = abis.Get(psm.SUsdsABI)
	f.p = p

	return f
}

func (f *SUsdsProtocolFactory) UnderlyingOf(susds token.Token) token.Token {
	if f.susds.Equals(susds) {
		return f.usds
	}
	return nil
}

func (f *SUsdsProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.usds.Equals(from) && f.susds.Equals(to)) || (f.usds.Equals(to) && f.susds.Equals(from)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}
