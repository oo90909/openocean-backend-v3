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

type balancerV2StableProtocol struct {
	baseBalanceV2Protocol
	protocol.BaseStatefulProtocol[v2StableState]
}

func (p *balancerV2StableProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)

	var rates []*big.Int
	if p.poolType == PoolTypeMetaStable {
		rates = raws[3].([]*big.Int)
	} else {
		rates = make([]*big.Int, len(p.tokens))
		for i, t := range p.tokens {
			rates[i] = constants.BigPows[36-t.Decimals()]
		}
	}

	s := &v2StableState{
		Balances: raws[0].([]any)[1].([]*big.Int),
		Amp:      raws[1].([]any)[0].(*big.Int),
		SwapFee:  raws[2].(*big.Int),
		Rates:    rates,
	}
	s.ensureInvariant()
	return s
}

func (p *balancerV2StableProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v2VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		vault.Call("getPoolTokens", p.poolId),
		mc.Call("getAmplificationParameter"),
		mc.Call("getSwapFeePercentage"),
	}
	if p.poolType == PoolTypeMetaStable {
		calls = append(calls, mc.Call("getScalingFactors"))
	}
	return calls
}

func (p *balancerV2StableProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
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

func (p *balancerV2StableProtocol) processLog(s *v2StableState, log *types.Log, header *types.Header) (*v2StableState, error) {
	if log.Address == p.Factory().(*BalancerV2ProtocolFactory).Address {
		if (log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID) && log.Topics[1] == p.poolId {
			balances := make([]*big.Int, len(s.Balances))
			copy(balances, s.Balances)
			if err := p.processBalances(balances, log); err != nil {
				return nil, err
			}
			s := &v2StableState{
				Balances: balances,
				Amp:      s.Amp,
				SwapFee:  s.SwapFee,
				Rates:    s.Rates,
			}
			s.ensureInvariant()
			return s, nil
		}
		return nil, nil
	}

	switch log.Topics[0] {
	// TODO handle AmpUpdateStarted
	case p.Abi.Events["AmpUpdateStopped"].ID:
		event := new(balancer.BalancerV2MetaStablePoolAmpUpdateStopped)
		if err := state.Unpack(event, "AmpUpdateStopped", p.Abi, log); err != nil {
			return nil, err
		}
		return &v2StableState{
			Balances:  s.Balances,
			Amp:       event.CurrentValue,
			SwapFee:   s.SwapFee,
			Rates:     s.Rates,
			Invariant: s.Invariant,
		}, nil

	case p.Abi.Events["PriceRateCacheUpdated"].ID:
		event := new(balancer.BalancerV2MetaStablePoolPriceRateCacheUpdated)
		if err := state.Unpack(event, "PriceRateCacheUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.Token })
		if i < 0 {
			return nil, state.ErrInvalidLogReceived
		}
		rates := make([]*big.Int, len(s.Rates))
		copy(rates, s.Rates)
		rates[i] = mulDown(constants.BigPows[36-p.tokens[i].Decimals()], event.Rate)
		return &v2StableState{
			Balances:  s.Balances,
			Amp:       s.Amp,
			SwapFee:   s.SwapFee,
			Rates:     rates,
			Invariant: s.Invariant,
		}, nil

	default:
		return nil, nil
	}
}
