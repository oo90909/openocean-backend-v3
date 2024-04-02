package mantis

import (
	"slices"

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
	protocol.BaseFactory

	ctx      protocol.Context
	name     name.ProtocolName
	assets   []token.Token
	protocol protocol.Protocol
}

func NewMantisProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, tokens []MantisToken) *MantisProtocolFactory {
	f := new(MantisProtocolFactory)
	f.EnsureBaseFactory(ctx, address, name)

	var (
		assets      []token.Token
		lpTokens    []token.Token
		feeds       []common.Address
		aggregators []common.Address
	)
	for i := 0; i < len(tokens); i++ {
		assets = append(assets, tokens[i].Asset)
		lpTokens = append(lpTokens, tokens[i].LpToken)
		feeds = append(feeds, tokens[i].Feed)
		aggregators = append(aggregators, tokens[i].Aggregator)
	}
	f.assets = assets

	p := &MantisProtocol{
		assets:      assets,
		lpTokens:    lpTokens,
		feeds:       feeds,
		aggregators: aggregators,
	}
	addresses := []common.Address{address}
	for i, token := range lpTokens {
		addresses = append(addresses, token.Address(), aggregators[i])
	}
	p.EnsureStatefulLogSubscriber(ctx, addresses, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	p.Abi = abis.Get(mantis.MantisPoolABI)
	f.protocol = p

	return f
}

func (f *MantisProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.involvesToken(from) && f.involvesToken(to) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

func (f *MantisProtocolFactory) involvesToken(t token.Token) bool {
	return slices.IndexFunc(f.assets, func(v token.Token) bool { return v.Equals(t) }) >= 0
}
