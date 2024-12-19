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

type LitePsmProtocolFactory struct {
	protocol.BaseFactory

	dai token.Token
	gem token.Token
	p   protocol.Protocol
}

func NewLitePsmProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool, pocket common.Address, dai, gem token.Token) *LitePsmProtocolFactory {
	f := &LitePsmProtocolFactory{dai: dai, gem: gem}
	f.EnsureBaseFactory(ctx, pool, name)

	p := &litePsmProtocol{pocket: pocket, dai: dai, gem: gem}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{pool}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
	p.EnsureBaseProtocol(f, pool)
	p.Flgs.Sendable = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(psm.LitePsmABI)
	f.p = p

	return f
}

func (f *LitePsmProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.dai.Equals(from) && f.gem.Equals(to)) || (f.dai.Equals(to) && f.gem.Equals(from)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}
