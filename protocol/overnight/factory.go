package overnight

import (
	"fmt"

	"backend.v3/abis"
	"backend.v3/abis/generated/overnight"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type OvernightProtocolFactory struct {
	protocol.BaseFactory

	protocols map[string][]protocol.Protocol
}

func NewOvernightProtocolFactory(ctx protocol.Context, name name.ProtocolName, owner common.Address) *OvernightProtocolFactory {
	f := &OvernightProtocolFactory{protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, owner, name)
	return f
}

func (f *OvernightProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *OvernightProtocolFactory) Add(address common.Address, tokens ...token.Token) *OvernightProtocolFactory {
	f.add(address, tokens)
	return f
}

func (f *OvernightProtocolFactory) add(address common.Address, tokens []token.Token) {
	p := &OvernightProtocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(overnight.OvernightExchangeABI)
	p.Flgs.Sendable = true

	for i := 0; i < len(tokens); i++ {
		for j := i + 1; j < len(tokens); j++ {
			token0 := tokens[i]
			token1 := tokens[j]
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
			ps, ok := f.protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0)
			}
			ps = append(ps, p)
			f.protocols[pair] = ps
		}
	}
}
