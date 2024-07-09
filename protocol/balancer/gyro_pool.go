package balancer

import (
	"fmt"
	"math/big"
	"slices"

	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

// type gyro2Protocol struct {
// 	baseBalanceV2Protocol
// 	protocol.BaseStatefulProtocol[gyro2State]
// }

// func (p *gyro2Protocol) NormalizeState(raw any, blockNumber uint64) any {
// 	raws := raw.([]any)
// 	rates := make([]*big.Int, len(p.tokens))
// 	for i, t := range p.tokens {
// 		rates[i] = constants.BigPows[36-t.Decimals()]
// 	}
// 	st := &gyro2State{
// 		Balances: raws[0].([]any)[1].([]*big.Int),
// 		SwapFee:  raws[1].(*big.Int),
// 		Rates:    rates,
// 		Sqrts:    raws[2].([2]*big.Int),
// 	}
// 	return st.ensure()
// }

// func (p *gyro2Protocol) Calls() []*multicall.ContractCall {
// 	vault := multicall.NewContract(p.vault, v2VaultAbi)
// 	mc := multicall.NewContract(p.Address(), p.Abi)
// 	return []*multicall.ContractCall{
// 		vault.Call("getPoolTokens", p.poolId),
// 		mc.Call("getSwapFeePercentage"),
// 		mc.Call("getSqrtParameters"),
// 	}
// }

// func (p *gyro2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
// 	state := p.State(blockNumber)
// 	if state == nil {
// 		return nil
// 	}

// 	var indices = &struct {
// 		i int
// 		j int
// 	}{
// 		i: slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) }),
// 		j: slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) }),
// 	}
// 	gas := big.NewInt(130_000) // TODO gas price

// 	var compute distribution.Compute = func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
// 		return state.compute(indices.i, indices.j, input), gas, nil
// 	}
// 	if indices.i < 0 {
// 		if c, ok := p.composableBackend(); ok && indices.j >= 0 {
// 			indices.i = slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == c.Address() })
// 			return c.computeJoin(from, blockNumber, compute)
// 		}
// 		return nil
// 	}
// 	if indices.j < 0 {
// 		if c, ok := p.composableBackend(); ok && indices.i >= 0 {
// 			indices.j = slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == c.Address() })
// 			return c.computeExit(to, blockNumber, compute)
// 		}
// 		return nil
// 	}
// 	return compute
// }

// func (p *gyro2Protocol) processLog(s *gyro2State, log *types.Log, header *types.Header) (*gyro2State, error) {
// 	if log.Address == p.Factory().(*BalancerV2ProtocolFactory).Address {
// 		if (log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID) && log.Topics[1] == p.poolId {
// 			balances := make([]*big.Int, len(s.Balances))
// 			copy(balances, s.Balances)
// 			if err := p.processBalances(balances, log); err != nil {
// 				return nil, err
// 			}
// 			st := &gyro2State{
// 				Balances: balances,
// 				SwapFee:  s.SwapFee,
// 				Rates:    s.Rates,
// 				Sqrts:    s.Sqrts,
// 			}
// 			return st.ensure(), nil
// 		}
// 		return nil, nil
// 	}

// 	if log.Topics[0] == p.Abi.Events["SwapFeePercentageChanged"].ID {
// 		event := new(balancer.BalancerV2Gyro2PoolSwapFeePercentageChanged)
// 		if err := state.Unpack(event, "SwapFeePercentageChanged", p.Abi, log); err != nil {
// 			return nil, err
// 		}
// 		return &gyro2State{
// 			Balances:       s.Balances,
// 			SwapFee:        event.SwapFeePercentage,
// 			Rates:          s.Rates,
// 			Sqrts:          s.Sqrts,
// 			VirtualOffsets: s.VirtualOffsets,
// 		}, nil
// 	}

// 	return nil, nil
// }

// type gyro3Protocol struct {
// 	baseBalanceV2Protocol
// 	protocol.BaseStatefulProtocol[gyro3State]
// }

// func (p *gyro3Protocol) NormalizeState(raw any, blockNumber uint64) any {
// 	raws := raw.([]any)
// 	rates := make([]*big.Int, len(p.tokens))
// 	for i, t := range p.tokens {
// 		rates[i] = constants.BigPows[36-t.Decimals()]
// 	}
// 	st := &gyro3State{
// 		Balances:   raws[0].([]any)[1].([]*big.Int),
// 		SwapFee:    raws[1].(*big.Int),
// 		Rates:      rates,
// 		Root3Alpha: raws[2].(*big.Int),
// 	}
// 	return st.ensure()
// }

// func (p *gyro3Protocol) Calls() []*multicall.ContractCall {
// 	vault := multicall.NewContract(p.vault, v2VaultAbi)
// 	mc := multicall.NewContract(p.Address(), p.Abi)
// 	return []*multicall.ContractCall{
// 		vault.Call("getPoolTokens", p.poolId),
// 		mc.Call("getSwapFeePercentage"),
// 		mc.Call("getRoot3Alpha"),
// 	}
// }

// func (p *gyro3Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
// 	state := p.State(blockNumber)
// 	if state == nil {
// 		return nil
// 	}

// 	var indices = &struct {
// 		i int
// 		j int
// 	}{
// 		i: slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) }),
// 		j: slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) }),
// 	}
// 	gas := big.NewInt(130_000) // TODO gas price

// 	var compute distribution.Compute = func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
// 		return state.compute(indices.i, indices.j, input), gas, nil
// 	}
// 	if indices.i < 0 {
// 		if c, ok := p.composableBackend(); ok && indices.j >= 0 {
// 			indices.i = slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == c.Address() })
// 			return c.computeJoin(from, blockNumber, compute)
// 		}
// 		return nil
// 	}
// 	if indices.j < 0 {
// 		if c, ok := p.composableBackend(); ok && indices.i >= 0 {
// 			indices.j = slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == c.Address() })
// 			return c.computeExit(to, blockNumber, compute)
// 		}
// 		return nil
// 	}
// 	return compute
// }

// func (p *gyro3Protocol) processLog(s *gyro3State, log *types.Log, header *types.Header) (*gyro3State, error) {
// 	if log.Address == p.Factory().(*BalancerV2ProtocolFactory).Address {
// 		if (log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID) && log.Topics[1] == p.poolId {
// 			balances := make([]*big.Int, len(s.Balances))
// 			copy(balances, s.Balances)
// 			if err := p.processBalances(balances, log); err != nil {
// 				return nil, err
// 			}
// 			st := &gyro3State{
// 				Balances:   balances,
// 				SwapFee:    s.SwapFee,
// 				Rates:      s.Rates,
// 				Root3Alpha: s.Root3Alpha,
// 			}
// 			return st.ensure(), nil
// 		}
// 		return nil, nil
// 	}

// 	if log.Topics[0] == p.Abi.Events["SwapFeePercentageChanged"].ID {
// 		event := new(balancer.BalancerV2Gyro3PoolSwapFeePercentageChanged)
// 		if err := state.Unpack(event, "SwapFeePercentageChanged", p.Abi, log); err != nil {
// 			return nil, err
// 		}
// 		return &gyro3State{
// 			Balances:      s.Balances,
// 			SwapFee:       event.SwapFeePercentage,
// 			Rates:         s.Rates,
// 			Root3Alpha:    s.Root3Alpha,
// 			VirtualOffset: s.VirtualOffset,
// 		}, nil
// 	}

// 	return nil, nil
// }

type gyroEProtocol struct {
	baseBalanceV2Protocol
	protocol.BaseStatefulProtocol[gyroEState]
}

func (p *gyroEProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	rates := make([]*big.Int, len(p.tokens))
	for i, t := range p.tokens {
		rates[i] = constants.BigPows[36-t.Decimals()]
		if r := raws[2].([]any)[i].(*big.Int); r.Cmp(constants.BigPows[18]) != 0 {
			rates[i] = mulDown(rates[i], r)
		}
	}
	st := &gyroEState{
		Balances: raws[0].([]any)[1].([]*big.Int),
		SwapFee:  raws[1].(*big.Int),
		Rates:    rates,
	}
	params := raws[3].([]any)
	abi.ConvertType(params[0], &st.Params)
	abi.ConvertType(params[1], &st.DerivedParams)
	return st.ensure()
}

func (p *gyroEProtocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.vault, v2VaultAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		vault.Call("getPoolTokens", p.poolId),
		mc.Call("getSwapFeePercentage"),
		mc.Call("getTokenRates"),
		mc.Call("getECLPParams"),
	}
}

func (p *gyroEProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	fmt.Println(state.Invariant.Y)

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

func (p *gyroEProtocol) processLog(s *gyroEState, log *types.Log, header *types.Header) (*gyroEState, error) {
	if log.Address == p.Factory().(*BalancerV2ProtocolFactory).Address {
		if (log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID) && log.Topics[1] == p.poolId {
			balances := make([]*big.Int, len(s.Balances))
			copy(balances, s.Balances)
			if err := p.processBalances(balances, log); err != nil {
				return nil, err
			}
			st := &gyroEState{
				Balances:      balances,
				SwapFee:       s.SwapFee,
				Rates:         s.Rates,
				Params:        s.Params,
				DerivedParams: s.DerivedParams,
			}
			return st.ensure(), nil
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["SwapFeePercentageChanged"].ID {
		event := new(balancer.BalancerV2Gyro3PoolSwapFeePercentageChanged)
		if err := state.Unpack(event, "SwapFeePercentageChanged", p.Abi, log); err != nil {
			return nil, err
		}
		return &gyroEState{
			Balances:       s.Balances,
			SwapFee:        event.SwapFeePercentage,
			Rates:          s.Rates,
			Params:         s.Params,
			DerivedParams:  s.DerivedParams,
			Invariant:      s.Invariant,
			MaxBalances:    s.MaxBalances,
			VirtualOffsets: s.VirtualOffsets,
		}, nil
	}

	return nil, nil
}
