package psm

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/psm"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type PsmProtocolFactory struct {
	protocol.BaseFactory

	psm       common.Address
	dai       token.Token
	protocols map[common.Address][]protocol.Protocol
}

func NewPsmProtocolFactory(ctx protocol.Context, name name.ProtocolName, psm common.Address, dai token.Token) *PsmProtocolFactory {
	f := &PsmProtocolFactory{
		psm:       psm,
		dai:       dai,
		protocols: make(map[common.Address][]protocol.Protocol),
	}
	f.EnsureBaseFactory(ctx, psm, name)
	return f
}

func (f *PsmProtocolFactory) Add(gem token.Token, join common.Address) *PsmProtocolFactory {
	p := &gemJoinProtocol{psm: f.psm, gem: gem}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{join}, p.processLog)
	p.LogSubscriberConfig.Transfers = []token.Token{gem}
	p.EnsureBaseProtocol(f, join)
	p.Flgs.Sendable = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(psm.PsmABI)

	ps, ok := f.protocols[gem.Address()]
	if !ok {
		ps = make([]protocol.Protocol, 0, 1)
	}
	f.protocols[gem.Address()] = append(ps, p)

	return f
}

func (f *PsmProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) || (!from.Equals(f.dai) && !to.Equals(f.dai)) {
		return nil
	}
	var gem token.Token
	if from.Equals(f.dai) {
		gem = to
	} else {
		gem = from
	}
	return f.protocols[gem.Address()]
}
