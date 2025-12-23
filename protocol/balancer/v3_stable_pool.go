package balancer

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
)

type balancerV3StableProtocol struct {
	baseBalanceV3Protocol
	protocol.BaseStatefulProtocol[v3StableState]
}

func (p *balancerV3StableProtocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &v3StableState{Paused: true}
	}
	raws := raw.([]any)

	b := buildV3State(raws)
	s := &v3StableState{
		Balances:       b.Balances,
		Amp:            raws[3].([]any)[0].(*big.Int),
		SwapFee:        b.SwapFee,
		Rates:          b.Rates,
		Paused:         b.Paused,
		ScalingFactors: b.ScalingFactors,
		Erc4626States:  p.erc4626States(raws[4:]),
	}
	s.ensureInvariant()
	return s
}

func (p *balancerV3StableProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v3VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		vault.Call("getPoolConfig", p.Address()),
		vault.Call("getPoolTokenInfo", p.Address()),
		vault.Call("getPoolTokenRates", p.Address()),
		mc.Call("getAmplificationParameter"),
	}
	return append(calls, p.erc4626Calls()...)
}

func (p *balancerV3StableProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused || state.Invariant == nil || state.Invariant.Sign() == 0 {
		return nil
	}

	indices := p.indices(from, to)
	gas := big.NewInt(130_000) // TODO gas price

	return p.baseBalanceV3Protocol.compute(func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.I(), indices.J(), input), gas, nil
	}, state.Erc4626States, indices)
}

type balancerV3StableSurgeProtocol struct {
	baseBalanceV3Protocol
	protocol.BaseStatefulProtocol[v3StableSurgeState]
}

func (p *balancerV3StableSurgeProtocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		var s v3StableSurgeState
		s.Paused = true
		return &s
	}
	raws := raw.([]any)

	b := buildV3State(raws)
	s := &v3StableSurgeState{
		v3StableState: v3StableState{
			Balances:       b.Balances,
			Amp:            raws[3].([]any)[0].(*big.Int),
			SwapFee:        b.SwapFee,
			Rates:          b.Rates,
			Paused:         b.Paused,
			ScalingFactors: b.ScalingFactors,
			Erc4626States:  p.erc4626States(raws[6:]),
		},
		SurgeThresholdPercentage: raws[4].(*big.Int),
		MaxSurgeFeePercentage:    raws[5].(*big.Int),
	}
	s.ensureInvariant()
	return s
}

func (p *balancerV3StableSurgeProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v3VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	hook := multicall.NewContract(p.Factory().(*BalancerV3ProtocolFactory).hook, abis.Get(balancer.BalancerV3StableSurgeHookABI))
	calls := []*multicall.ContractCall{
		vault.Call("getPoolConfig", p.Address()),
		vault.Call("getPoolTokenInfo", p.Address()),
		vault.Call("getPoolTokenRates", p.Address()),
		mc.Call("getAmplificationParameter"),
		hook.Call("getSurgeThresholdPercentage", p.Address()),
		hook.Call("getMaxSurgeFeePercentage", p.Address()),
	}
	return append(calls, p.erc4626Calls()...)
}

func (p *balancerV3StableSurgeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused || state.Invariant == nil || state.Invariant.Sign() == 0 {
		return nil
	}

	indices := p.indices(from, to)
	gas := big.NewInt(130_000) // TODO gas price

	return p.baseBalanceV3Protocol.compute(func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.I(), indices.J(), input), gas, nil
	}, state.Erc4626States, indices)
}
