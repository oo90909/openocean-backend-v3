package mantis

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/mantis"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type MantisToken struct {
	Asset      token.Token
	LpToken    token.Token
	Feed       common.Address
	Aggregator common.Address
}

type MantisProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	protocol *mantisProtocol
}

func NewMantisProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, tokens ...token.Token) *MantisProtocolFactory {
	f := new(MantisProtocolFactory)
	f.EnsureBaseFactory(ctx, pool, name)
	assets := make([]*mantisAsset, len(tokens))
	for i, t := range tokens {
		assets[i] = &mantisAsset{asset: t}
	}
	p := &mantisProtocol{assets: assets}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, p.processLog)
	p.EnsureBaseProtocol(f, pool)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(mantis.MantisPoolABI)
	f.protocol = p
	return f
}

func (f *MantisProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *MantisProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.protocol.initialized.Load() && f.protocol.Supports(from) && f.protocol.Supports(to) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}
