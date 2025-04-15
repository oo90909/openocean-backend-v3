package balancer

import (
	"math/big"
	"slices"

	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
)

type balancerV3WeightedProtocol struct {
	baseBalanceV3Protocol
	protocol.BaseStatefulProtocol[v3WeightedState]
}

func (p *balancerV3WeightedProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)

	b := buildV3State(raws)
	s := &v3WeightedState{
		Balances:       b.Balances,
		Weights:        raws[3].([]*big.Int),
		SwapFee:        b.SwapFee,
		Rates:          b.Rates,
		Paused:         b.Paused,
		ScalingFactors: b.ScalingFactors,
	}
	return s.ensure()
}

func (p *balancerV3WeightedProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v3VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		vault.Call("getPoolConfig", p.Address()),
		vault.Call("getPoolTokenInfo", p.Address()),
		vault.Call("getPoolTokenRates", p.Address()),
		mc.Call("getNormalizedWeights"),
	}
}

func (p *balancerV3WeightedProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}

	var indices = &struct {
		i int
		j int
	}{
		i: slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) }),
		j: slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) }),
	}
	gas := big.NewInt(130_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.i, indices.j, input), gas, nil
	}
}
