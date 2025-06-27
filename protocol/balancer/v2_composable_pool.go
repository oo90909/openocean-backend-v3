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

type balancerV2ComposableStableProtocol struct {
	baseBalanceV2Protocol
	protocol.BaseStatefulProtocol[v2ComposableStableState]
}

func (p *balancerV2ComposableStableProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &v2ComposableStableState{
		v2StableState: v2StableState{
			Balances: raws[0].([]any)[1].([]*big.Int),
			Amp:      raws[1].([]any)[0].(*big.Int),
			SwapFee:  raws[2].(*big.Int),
			Rates:    raws[3].([]*big.Int),
		},
		BptIndex: int(raws[4].(*big.Int).Int64()),
		Supply:   raws[5].(*big.Int),
	}
	s.ensureInvariant()
	return s
}

func (p *balancerV2ComposableStableProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v2VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		vault.Call("getPoolTokens", p.poolId),
		mc.Call("getAmplificationParameter"),
		mc.Call("getSwapFeePercentage"),
		mc.Call("getScalingFactors"),
		mc.Call("getBptIndex"),
		mc.Call("getActualSupply"),
	}
}

func (p *balancerV2ComposableStableProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Invariant == nil || state.Invariant.Cmp(constants.BigZero) == 0 {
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

func (p *balancerV2ComposableStableProtocol) processLog(s *v2ComposableStableState, log *types.Log, header *types.Header) (*v2ComposableStableState, error) {
	if log.Address == p.Factory().(*BalancerV2ProtocolFactory).Address {
		if (log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID) && log.Topics[1] == p.poolId {
			balances := make([]*big.Int, len(s.Balances))
			copy(balances, s.Balances)
			if err := p.processBalances(balances, log); err != nil {
				return nil, err
			}
			s := &v2ComposableStableState{
				v2StableState: v2StableState{
					Balances: balances,
					Amp:      s.Amp,
					SwapFee:  s.SwapFee,
					Rates:    s.Rates,
				},
				BptIndex: s.BptIndex,
				Supply:   s.Supply,
			}
			s.ensureInvariant()
			return s, nil
		}
		return nil, nil
	}

	switch log.Topics[0] {
	// TODO handle AmpUpdateStarted
	case p.Abi.Events["AmpUpdateStopped"].ID:
		event := new(balancer.BalancerV2ComposableStablePoolAmpUpdateStopped)
		if err := state.Unpack(event, "AmpUpdateStopped", p.Abi, log); err != nil {
			return nil, err
		}
		return &v2ComposableStableState{
			v2StableState: v2StableState{
				Balances:  s.Balances,
				Amp:       event.CurrentValue,
				SwapFee:   s.SwapFee,
				Rates:     s.Rates,
				Invariant: s.Invariant,
			},
			BptIndex: s.BptIndex,
			Supply:   s.Supply,
		}, nil

	default:
		return nil, nil
	}
}

func (p *balancerV2ComposableStableProtocol) computeJoin(t token.Token, blockNumber uint64, compute distribution.Compute) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) })
	if i < 0 {
		return nil
	}
	return func(idx uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := state.compute(i, state.BptIndex, input)
		output, gas, err := compute(idx, output)
		return output, new(big.Int).Add(gas, new(big.Int).Div(gas, constants.BigTwo)), err
	}
}

func (p *balancerV2ComposableStableProtocol) computeExit(t token.Token, blockNumber uint64, compute distribution.Compute) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) })
	if j < 0 {
		return nil
	}
	return func(idx uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, gas, err := compute(idx, input)
		if err != nil {
			return output, gas, err
		}
		output = state.compute(state.BptIndex, j, output)
		return output, new(big.Int).Add(gas, new(big.Int).Div(gas, constants.BigTwo)), err
	}
}
