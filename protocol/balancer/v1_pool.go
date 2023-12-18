package balancer

import (
	"math/big"
	"slices"

	"backend.v3/abis/generated/balancer"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common/math"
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

	balanceIn, weightIn := s.Balances[i], s.Weights[i]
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
	if state == nil || p.Id() != "0xC697051d1C6296C24aE3bceF39acA743861D9A81" {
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
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack(
		"swapExactAmountIn",
		from.Address(),
		amount,
		to.Address(),
		constants.BigZero,
		math.MaxBig256,
	)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *balancerV1Protocol) processLog(s *balancerV1State, log *types.Log, header *types.Header) (*balancerV1State, error) {
	if log.Topics[0] == p.Abi.Events["LOG_JOIN"].ID {
		event := new(balancer.BalancerV1PoolLOGJOIN)
		if err := state.Unpack(event, "LOG_JOIN", p.Abi, log); err != nil {
			return nil, err
		}
		idx := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.TokenIn })
		balances := make([]*big.Int, len(s.Balances))
		for i := range s.Balances {
			if i == idx {
				balances[i] = new(big.Int).Add(s.Balances[i], event.TokenAmountIn)
			} else {
				balances[i] = s.Balances[i]
			}
		}
		return &balancerV1State{
			Balances: balances,
			Weights:  s.Weights,
			SwapFee:  s.SwapFee,
		}, nil
	}

	if log.Topics[0] == p.Abi.Events["LOG_EXIT"].ID {
		event := new(balancer.BalancerV1PoolLOGEXIT)
		if err := state.Unpack(event, "LOG_EXIT", p.Abi, log); err != nil {
			return nil, err
		}
		idx := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.TokenOut })
		balances := make([]*big.Int, len(s.Balances))
		for i := range s.Balances {
			if i == idx {
				balances[i] = new(big.Int).Sub(s.Balances[i], event.TokenAmountOut)
			} else {
				balances[i] = s.Balances[i]
			}
		}
		return &balancerV1State{
			Balances: balances,
			Weights:  s.Weights,
			SwapFee:  s.SwapFee,
		}, nil
	}

	if log.Topics[0] == p.Abi.Events["LOG_SWAP"].ID {
		event := new(balancer.BalancerV1PoolLOGSWAP)
		if err := state.Unpack(event, "LOG_SWAP", p.Abi, log); err != nil {
			return nil, err
		}
		in := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.TokenIn })
		out := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.TokenOut })
		balances := make([]*big.Int, len(s.Balances))
		for i := range s.Balances {
			if i == in {
				balances[i] = new(big.Int).Add(s.Balances[i], event.TokenAmountIn)
			} else if i == out {
				balances[i] = new(big.Int).Sub(s.Balances[i], event.TokenAmountOut)
			} else {
				balances[i] = s.Balances[i]
			}
		}
		return &balancerV1State{
			Balances: balances,
			Weights:  s.Weights,
			SwapFee:  s.SwapFee,
		}, nil
	}

	return nil, nil
}
