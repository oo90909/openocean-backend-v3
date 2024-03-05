package nerve

import (
	"math/big"
	"slices"

	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type nerveProtocol struct {
	protocol.BaseStatefulProtocol[nerveState]

	tokens []token.Token
}

func (p *nerveProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &nerveState{}
	swap := raws[0].([]any)
	if p.Abi == NerveAbi {
		s.InitialA = swap[0].(*big.Int)
		s.FutureA = swap[1].(*big.Int)
		s.InitialATime = swap[2].(*big.Int)
		s.FutureATime = swap[3].(*big.Int)
		s.SwapFee = swap[4].(*big.Int)
		s.LpToken = swap[9].(common.Address)
	}
	if p.Abi == SynapseAbi {
		s.InitialA = swap[0].(*big.Int)
		s.FutureA = swap[1].(*big.Int)
		s.InitialATime = swap[2].(*big.Int)
		s.FutureATime = swap[3].(*big.Int)
		s.SwapFee = swap[4].(*big.Int)
		s.LpToken = swap[6].(common.Address)
	}
	s.Balances = make([]*big.Int, len(raws)-1)
	for i, v := range raws[1:] {
		s.Balances[i] = v.(*big.Int)
	}
	s.Constants = newConstants(p.tokens)
	return s
}

func (p *nerveProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{mc.Call("swapStorage")}
	for i := range p.tokens {
		calls = append(calls, mc.Call("getTokenBalance", uint8(i)))
	}
	return calls
}

func (p *nerveProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *nerveProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	fromIndex := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	toIndex := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.calculateSwap(fromIndex, toIndex, input), gas, nil
	}
}

func (p *nerveProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

}

func (p *nerveProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		state.(*nerveState).Constants = newConstants(p.tokens)
	}
	return state, blockNumber, err
}

func (p *nerveProtocol) processLog(s *nerveState, log *types.Log, header *types.Header) (*nerveState, error) {
	return nil, nil
}
