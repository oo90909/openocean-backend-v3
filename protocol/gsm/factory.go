package gsm

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/gsm"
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
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{module}, p.processLog)
	p.LogSubscriberConfig.Transfers = []token.Token{f.gho, asset}
	p.EnsureBaseProtocol(f, module)
	p.Flgs.Sendable = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(gsm.GsmABI)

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
	if p, ok := f.protocols[asset.Address()]; ok {
		return []protocol.Protocol{p}
	}
	return nil
}
