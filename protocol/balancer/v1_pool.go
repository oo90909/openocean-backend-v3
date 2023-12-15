package balancer

import (
	"math/big"
	"slices"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/core/types"
)

type balancerV1State struct {
	Balances []*big.Int `json:"bals"`
	Weights  []*big.Int `json:"wghts"`
	SwapFee  *big.Int   `json:"fee"`
}

func (s *balancerV1State) compute(i int, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	balanceIn, weightIn := s.Balances[i], s.Weights[j]
	balanceOut, weightOut := s.Balances[j], s.Weights[j]

	weightRatio := bdiv(weightIn, weightOut)
	ajustedIn := bsub(bone, s.SwapFee)
	ajustedIn = bmul(input, ajustedIn)
	y := bdiv(balanceIn, badd(balanceIn, ajustedIn))
	y = bpow(y, weightRatio)
	y = bsub(bone, y)
	return bmul(balanceOut, y)
}

type balancerV1Protocol struct {
	protocol.BaseStatefulProtocol[balancerV1State]

	tokens []token.Token
}

func (p *balancerV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	balances := make([]*big.Int, len(p.tokens))
	weights := make([]*big.Int, len(p.tokens))
	for i := range p.tokens {
		balances[i] = raws[i*2].(*big.Int)
		weights[i] = raws[i*2+1].(*big.Int)
	}
	return &balancerV1State{
		Balances: balances,
		Weights:  weights,
		SwapFee:  raws[len(p.tokens)*2].(*big.Int),
	}
}

func (p *balancerV1Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := make([]*multicall.ContractCall, 0, len(p.tokens)*2+1)
	for _, t := range p.tokens {
		calls = append(calls, mc.Call("getBalance", t.Address()), mc.Call("getDenormalizedWeight", t.Address()))
	}
	calls = append(calls, mc.Call("getSwapFee"))
	return calls
}

func (p *balancerV1Protocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *balancerV1Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(to) })
	if i < 0 || j < 0 {
		return nil
	}
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, input), gas, nil
	}
}

func (p *balancerV1Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

}

func (p *balancerV1Protocol) processLog(s *balancerV1State, logs *types.Log, header *types.Header) (*balancerV1State, error) {
	return nil, nil
}
