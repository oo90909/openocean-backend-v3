package lido

import (
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/lido"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var stakingAbi = abis.Get(lido.LidoStakingABI)

var wrapingAbi = abis.Get(lido.LidoWrapingABI)
var stakingMaticAbi = abis.Get(lido.LidoABI)

type LidoStakingProtocolFactory struct {
	protocol.BaseFactory

	protocols map[string][]protocol.Protocol
}

func NewLidoStakingProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address) *LidoStakingProtocolFactory {
	f := &LidoStakingProtocolFactory{protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *LidoStakingProtocolFactory) Test() {

}

// ETH -> stETH wstETH
func (f *LidoStakingProtocolFactory) AddStaking(address common.Address, tokens []token.Token) *LidoStakingProtocolFactory {
	p := &LidoStakingProtocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil) // TODO
	p.EnsureBaseProtocol(f, address)
	p.Abi = stakingAbi
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(5 * time.Minute)

	f.add(p, tokens)
	return f
}

func (f *LidoStakingProtocolFactory) AddMaticStaking(address common.Address, tokens []token.Token) *LidoStakingProtocolFactory {
	p := &LidoMaticStakingProtocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil) // TODO
	p.EnsureBaseProtocol(f, address)
	p.Abi = stakingMaticAbi
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(5 * time.Minute)

	f.add(p, tokens)
	return f
}

func (f *LidoStakingProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if to.Native() {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

// func (f *LidoStakingProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
// 	if from.Equals(to) {
// 		return nil
// 	}
// 	if from.Native() && (f.protocol.Supports(to) || f.protocol.Supports(to)) ||
// 		(f.protocol.Supports(from) && f.protocol.Supports(to)) {
// 		return []protocol.Protocol{f.protocol}
// 	}
// 	return nil
// }

func (f *LidoStakingProtocolFactory) add(p protocol.Protocol, tokens []token.Token) {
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
