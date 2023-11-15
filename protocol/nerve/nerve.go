package nerve

import (
	"fmt"
	"slices"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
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

func (f *NerveProtocolFactory) Add(address common.Address, tokens ...token.Token) *NerveProtocolFactory {
	p := &nerveProtocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = f.abi

	f.addProtocol(p, tokens)
	return f
}

func (f *NerveProtocolFactory) addProtocol(p protocol.Protocol, tokens []token.Token) {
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

type nerveProtocol struct {
	protocol.BaseStatefulProtocol[nerveState]

	tokens []token.Token
}

func (p *nerveProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *nerveProtocol) Compute(from token.Token, to token.Token, blockNumber uint64) distribution.Compute {
	return nil
}

func (p *nerveProtocol) processLog(s *nerveState, log *types.Log, header *types.Header) (*nerveState, error) {
	return nil, nil
}
