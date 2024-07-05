package nerve

import (
	"fmt"

	"backend.v3/abis"
	"backend.v3/abis/generated/nerve"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var (
	NerveAbi   = abis.Get(nerve.NerveABI)
	SynapseAbi = abis.Get(nerve.SynapseABI)
	OneBeamAbi = abis.Get(nerve.OneBeamABI)
)

type NerveProtocolFactory struct {
	protocol.BaseFactory

	abi       *abi.ABI
	protocols map[string][]protocol.Protocol
}

func NewNerveProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, abi *abi.ABI) *NerveProtocolFactory {
	f := &NerveProtocolFactory{abi: abi, protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *NerveProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *NerveProtocolFactory) Add(address, poolToken common.Address, tokens ...token.Token) *NerveProtocolFactory {
	p := &nerveProtocol{poolToken: poolToken, tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = f.abi

	f.add(p, tokens)
	return f
}

func (f *NerveProtocolFactory) add(p protocol.Protocol, tokens []token.Token) {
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
