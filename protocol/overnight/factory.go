package overnight

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/overnight"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type OvernightProtocolFactory struct {
	protocol.BaseWrappingFactory

	ctx      protocol.Context
	name     name.ProtocolName
	pool     common.Address
	usdc     token.Token
	usd      token.Token
	protocol protocol.Protocol
}

func NewOvernightProtocolFactory(ctx protocol.Context, name name.ProtocolName, owner common.Address, address common.Address, tokens ...token.Token) *OvernightProtocolFactory {
	f := &OvernightProtocolFactory{
		ctx:  ctx,
		name: name,
		pool: address,
		usdc: tokens[0],
		usd:  tokens[1],
	}
	f.Flgs.Wrapping = true
	f.Wrappings.Store(f.usd.Address(), f.usdc)
	f.protocol = newOvernightProtocol(f)
	return f
}

func (f *OvernightProtocolFactory) Context() protocol.Context {
	return f.ctx
}

func (f *OvernightProtocolFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *OvernightProtocolFactory) Id() string {
	return f.pool.Hex()
}

func (f *OvernightProtocolFactory) ProtocolName() string {
	return string(f.name)
}

func (f *OvernightProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if to.Equals(f.UnderlyingOf(from)) || from.Equals(f.UnderlyingOf(to)) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

func newOvernightProtocol(f *OvernightProtocolFactory) *OvernightProtocol {
	p := &OvernightProtocol{
		usdc: f.usdc,
		usd:  f.usd,
		Abi:  abis.Get(overnight.OvernightExchangeABI),
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.pool}, p.processLog)
	p.EnsureBaseProtocol(f, f.pool)
	return p
}
