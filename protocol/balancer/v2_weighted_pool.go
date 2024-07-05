package balancer

import (
	"math/big"
	"slices"

	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/core/types"
)

type balancerV2WeightedProtocol struct {
	baseBalanceV2Protocol
	protocol.BaseStatefulProtocol[v2WeightedState]
}

func (p *balancerV2WeightedProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	rates := make([]*big.Int, len(p.tokens))
	for i, t := range p.tokens {
		rates[i] = constants.BigPows[36-t.Decimals()]
	}
	return &v2WeightedState{
		Balances: raws[0].([]any)[1].([]*big.Int),
		Weights:  raws[1].([]*big.Int),
		SwapFee:  raws[2].(*big.Int),
		Rates:    rates,
	}
}

func (p *balancerV2WeightedProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v2VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		vault.Call("getPoolTokens", p.poolId),
		mc.Call("getNormalizedWeights"),
		mc.Call("getSwapFeePercentage"),
	}
}

func (p *balancerV2WeightedProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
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

	var compute distribution.Compute = func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.i, indices.j, input), gas, nil
	}
	if indices.i < 0 {
		if c, ok := p.composableBackend(); ok && indices.j >= 0 {
			indices.i = slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == c.Address() })
			return c.computeJoin(from, blockNumber, compute)
		}
		return nil
	}
	if indices.j < 0 {
		if c, ok := p.composableBackend(); ok && indices.i >= 0 {
			indices.j = slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == c.Address() })
			return c.computeExit(to, blockNumber, compute)
		}
		return nil
	}
	return compute
}

func (p *balancerV2WeightedProtocol) processLog(s *v2WeightedState, log *types.Log, header *types.Header) (*v2WeightedState, error) {
	if log.Address == p.Factory().(*BalancerV2ProtocolFactory).Address {
		if (log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID) && log.Topics[1] == p.poolId {
			balances := make([]*big.Int, len(s.Balances))
			copy(balances, s.Balances)
			if err := p.processBalances(balances, log); err != nil {
				return nil, err
			}
			return &v2WeightedState{
				Balances: balances,
				Weights:  s.Weights,
				SwapFee:  s.SwapFee,
				Rates:    s.Rates,
			}, nil
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["SwapFeePercentageChanged"].ID {
		event := new(balancer.BalancerV2WeightedPoolSwapFeePercentageChanged)
		if err := state.Unpack(event, "SwapFeePercentageChanged", p.Abi, log); err != nil {
			return nil, err
		}
		return &v2WeightedState{
			Balances: s.Balances,
			Weights:  s.Weights,
			SwapFee:  event.SwapFeePercentage,
			Rates:    s.Rates,
		}, nil
	}

	return nil, nil
}
