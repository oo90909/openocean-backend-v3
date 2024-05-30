package ankr

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/ankr"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type AnkrStakingProtocolFactory struct {
	protocol.BaseFactory

	protocol protocol.Protocol
}

func NewAnkrStakingProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, stake token.Token) protocol.Factory {
	f := &AnkrStakingProtocolFactory{}
	f.EnsureBaseFactory(ctx, pool, name)

	p := &ankrStakingProtocol{stake: stake}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil) // TODO
	p.EnsureBaseProtocol(f, pool)
	p.Abi = abis.Get(ankr.AnkrStakingPoolABI)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(5 * time.Minute)
	f.protocol = p

	return f
}

func (f *AnkrStakingProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if f.protocol.Supports(from) && f.protocol.Supports(to) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}
