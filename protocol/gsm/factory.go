package gsm

import (
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type GsmProtocolFactory struct {
	protocol.BaseFactory

	gho       token.Token
	protocols map[common.Address]protocol.Protocol
}

func NewGsmProtocolFactory(ctx protocol.Context, name name.ProtocolName, gho token.Token) *GsmProtocolFactory {
	f := &GsmProtocolFactory{
		gho:       gho,
		protocols: make(map[common.Address]protocol.Protocol),
	}
	f.EnsureBaseFactory(ctx, gho.Address(), name)
	return f
}

func (f *GsmProtocolFactory) Add(asset token.Token, module common.Address) *GsmProtocolFactory {
	p := &gsmProtocol{gho: f.gho, asset: asset}
	p.EnsureBaseProtocol(f, module)
	p.Flgs.Sendable = true
	f.protocols[asset.Address()] = p
	return f
}

func (f *GsmProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) || (!from.Equals(f.gho) && !to.Equals(f.gho)) {
		return nil
	}
	var asset token.Token
	if from.Equals(f.gho) {
		asset = to
	} else {
		asset = from
	}
	if p := f.protocols[asset.Address()]; p != nil {
		return []protocol.Protocol{p}
	}
	return nil
}
