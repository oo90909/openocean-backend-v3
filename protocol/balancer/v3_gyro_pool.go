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

type v3GyroEProtocol struct {
	baseBalanceV3Protocol
	protocol.BaseStatefulProtocol[v3GyroEState]
}

func (p *v3GyroEProtocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &v3GyroEState{Paused: true}
	}
	raws := raw.([]any)

	b := buildV3State(raws)
	s := &v3GyroEState{
		gyroEState: gyroEState{
			Balances: b.Balances,
			SwapFee:  b.SwapFee,
			Rates:    b.Rates,
		},
		Paused:         b.Paused,
		ScalingFactors: b.ScalingFactors,
		Erc4626States:  p.erc4626States(raws[4:]),
	}
	params := raws[3].([]any)
	abi.ConvertType(params[0], &s.Params)
	abi.ConvertType(params[1], &s.DerivedParams)
	s.ensure()
	return s
}

func (p *v3GyroEProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v3VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		vault.Call("getPoolConfig", p.Address()),
		vault.Call("getPoolTokenInfo", p.Address()),
		vault.Call("getPoolTokenRates", p.Address()),
		mc.Call("getECLPParams"),
	}
	return append(calls, p.erc4626Calls()...)
}

func (p *v3GyroEProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}

	indices := p.indices(from, to)
	gas := big.NewInt(130_000) // TODO gas price

	return p.baseBalanceV3Protocol.compute(func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.I(), indices.J(), input), gas, nil
	}, state.Erc4626States, indices)
}

type v3Gyro2Protocol struct {
	baseBalanceV3Protocol
	protocol.BaseStatefulProtocol[v3Gyro2State]
}

func (p *v3Gyro2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &v3Gyro2State{Paused: true}
	}
	raws := raw.([]any)

	b := buildV3State(raws)
	s := &v3Gyro2State{
		gyro2State: gyro2State{
			Balances: b.Balances,
			SwapFee:  b.SwapFee,
			Rates:    b.Rates,
		},
		Paused:         b.Paused,
		ScalingFactors: b.ScalingFactors,
		Erc4626States:  p.erc4626States(raws[4:]),
	}
	var data balancer.Gyro2CLPPoolImmutableData
	abi.ConvertType(raws[3], &data)
	s.Sqrts[0] = data.SqrtAlpha
	s.Sqrts[1] = data.SqrtBeta
	s.ensure()
	return s
}

func (p *v3Gyro2Protocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v3VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		vault.Call("getPoolConfig", p.Address()),
		vault.Call("getPoolTokenInfo", p.Address()),
		vault.Call("getPoolTokenRates", p.Address()),
		mc.Call("getGyro2CLPPoolImmutableData"),
	}
	return append(calls, p.erc4626Calls()...)
}

func (p *v3Gyro2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}

	indices := p.indices(from, to)
	gas := big.NewInt(130_000) // TODO gas price

	return p.baseBalanceV3Protocol.compute(func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(indices.I(), indices.J(), input), gas, nil
	}, state.Erc4626States, indices)
}
