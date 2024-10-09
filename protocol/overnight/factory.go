package overnight

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/overnight"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type OvernightProtocolFactory struct {
	protocol.BaseFactory

	asset    token.Token
	rebase   token.Token
	protocol *overnightProtocol
}

func NewOvernightProtocolFactory(ctx protocol.Context, name name.ProtocolName, exchange common.Address, asset, rebase token.Token) *OvernightProtocolFactory {
	f := &OvernightProtocolFactory{asset: asset, rebase: rebase}
	f.EnsureBaseFactory(ctx, exchange, name)
	f.Flgs.Wrapping = true

	p := &overnightProtocol{asset: asset, rebase: rebase}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{exchange}, p.processLog)
	p.EnsureBaseProtocol(f, exchange)
	p.Flgs.Slipless = true
	p.Abi = abis.Get(overnight.OvernightExchangeABI)

	f.protocol = p
	return f
}

func (f *OvernightProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(from) && f.rebase.Equals(to)) || (f.asset.Equals(to) && f.rebase.Equals(from)) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

func (f *OvernightProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.rebase.Equals(wrapper) {
		return f.asset
	}
	return nil
}
