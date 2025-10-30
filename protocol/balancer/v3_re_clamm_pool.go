package balancer

import (
	"math/big"

	"backend.v3/abis/generated/balancer"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type balancerV3ReClammProtocol struct {
	baseBalanceV3Protocol
	protocol.BaseStatefulProtocol[v3ReClammState]
}

// implements state.NillableStateful
func (p *balancerV3ReClammProtocol) NillableOnError(err error) bool {
	// the getReClammPoolDynamicData method could be reverted
	return true
}

func (p *balancerV3ReClammProtocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &v3ReClammState{Invalid: true}
	}

	raws := raw.([]any)
	b := buildV3State(raws)
	s := &v3ReClammState{
		Balances:       b.Balances,
		SwapFee:        b.SwapFee,
		Rates:          b.Rates,
		Paused:         b.Paused,
		ScalingFactors: b.ScalingFactors,
		Erc4626States:  p.erc4626States(raws[4:]),
	}
	var dynamic balancer.ReClammPoolDynamicData
	abi.ConvertType(raws[3], &dynamic)
	return s.ensure(dynamic)
}

func (p *balancerV3ReClammProtocol) Calls() []*multicall.ContractCall {
	if state := p.StaleState(); state != nil && state.Invalid {
		// if the getReClammPoolDynamicData method failed, do not reload state again
		return nil
	}
	vault := multicall.NewContract(p.vault, v3VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		vault.Call("getPoolConfig", p.Address()),
		vault.Call("getPoolTokenInfo", p.Address()),
		vault.Call("getPoolTokenRates", p.Address()),
		mc.Call("getReClammPoolDynamicData"),
	}
	return append(calls, p.erc4626Calls()...)
}

func (p *balancerV3ReClammProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused || state.Invalid {
		return nil
	}

	indices := p.indices(from, to)
	gas := big.NewInt(130_000) // TODO gas price

	return p.baseBalanceV3Protocol.compute(func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.I(), indices.J(), input), gas, nil
	}, state.Erc4626States, indices)
}
