package pendle

import (
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/pendle"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type JackProtocolFactory struct {
	protocol.BaseFactory

	protocols map[string][]protocol.Protocol
}

func NewJackProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address) *JackProtocolFactory {
	f := &JackProtocolFactory{protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *JackProtocolFactory) Add(address, rateProvider common.Address, base, pt, yt token.Token, groupKey pendle.DTokenRegistryGroupCore, version uint8) *JackProtocolFactory {
	p := &jackProtocol{router: address, rateProvider: rateProvider, base: base, pt: pt, yt: yt, groupKey: groupKey, version: version}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{base.Address()}, nil)
	p.EnsureBaseProtocol(f, base.Address())
	p.Abi = abis.Get(pendle.JackABI)
	p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(3 * time.Second)
	f.add(p, []token.Token{base, yt, pt})
	return f
}

func (f *JackProtocolFactory) add(p protocol.Protocol, tokens []token.Token) {
	for i := 0; i < 1; i++ {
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

func (f *JackProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}
