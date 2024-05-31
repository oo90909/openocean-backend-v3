package wombat

import (
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/wombat"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type WombatProtocolFactory struct {
	protocol.BaseFactory

	state     common.Address
	protocols map[string][]protocol.Protocol
}

func NewWombatProtocolFactory(ctx protocol.Context, name name.ProtocolName, owner common.Address, state common.Address) *WombatProtocolFactory {
	f := &WombatProtocolFactory{state: state, protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, owner, name)
	return f
}

func (f *WombatProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *WombatProtocolFactory) Add(address common.Address, tokens ...token.Token) *WombatProtocolFactory {
	f.add(address, false, tokens)
	return f
}

func (f *WombatProtocolFactory) AddDynamic(address common.Address, tokens ...token.Token) *WombatProtocolFactory {
	f.add(address, true, tokens)
	return f
}

func (f *WombatProtocolFactory) add(address common.Address, dynamic bool, tokens []token.Token) {
	p := &WombatProtocol{dynamic: dynamic, tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(wombat.WombatPoolABI)
	p.Flgs.Sendable = true
	if dynamic {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(5 * time.Second)
	}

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
