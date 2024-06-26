package wombat

import (
	"math/big"
	"slices"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/wombat"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

type vooiProtocol struct {
	protocol.BaseStatefulProtocol[vooiState]

	tokens []token.Token
}

func (p *vooiProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	assets := make([]*vooiAssetState, len(p.tokens))
	for i, v := range raws[3:] {
		raw := v.([]any)
		assets[i] = &vooiAssetState{
			Decimals:  raw[4].(uint8),
			Cash:      raw[0].(*big.Int),
			Liability: raw[1].(*big.Int),
			MaxSupply: raw[2].(*big.Int),
			Active:    raw[6].(bool),
		}
	}
	return &vooiState{
		Paused: raws[0].(bool),
		Amp:    raws[1].(*big.Int),
		LpFee:  raws[2].(*big.Int),
		Assets: assets,
	}
}

func (p *vooiProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("paused"),
		mc.Call("a"),
		mc.Call("lpFee"),
	}
	for i := range p.tokens {
		calls = append(calls, mc.Call("indexToAsset", big.NewInt(int64(i))))
	}
	return calls
}

func (p *vooiProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(e token.Token) bool { return e.Equals(t) }) >= 0
}

func (p *vooiProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, input), gas, nil
	}
}

func (p *vooiProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	data, _ := p.Abi.Pack("swap", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *vooiProtocol) processLog(s *vooiState, log *types.Log, header *types.Header) (*vooiState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Paused"].ID:
		return &vooiState{
			Paused: true,
			Amp:    s.Amp,
			LpFee:  s.LpFee,
			Assets: s.Assets,
		}, nil

	case p.Abi.Events["Unpaused"].ID:
		return &vooiState{
			Paused: false,
			Amp:    s.Amp,
			LpFee:  s.LpFee,
			Assets: s.Assets,
		}, nil

	case p.Abi.Events["NewA"].ID:
		event := new(wombat.VooiPoolNewA)
		if err := state.Unpack(event, "NewA", p.Abi, log); err != nil {
			return nil, err
		}
		return &vooiState{
			Paused: s.Paused,
			Amp:    event.Value,
			LpFee:  s.LpFee,
			Assets: s.Assets,
		}, nil

	case p.Abi.Events["NewLPFee"].ID:
		event := new(wombat.VooiPoolNewLPFee)
		if err := state.Unpack(event, "NewLPFee", p.Abi, log); err != nil {
			return nil, err
		}
		return &vooiState{
			Paused: s.Paused,
			Amp:    s.Amp,
			LpFee:  event.Value,
			Assets: s.Assets,
		}, nil

	case p.Abi.Events["FillPool"].ID:
		event := new(wombat.VooiPoolFillPool)
		if err := state.Unpack(event, "FillPool", p.Abi, log); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.Token })
		if i < 0 {
			return nil, state.ErrInvalidLogReceived
		}
		return s.onFillPool(i, event)

	case p.Abi.Events["Deposit"].ID:
		event := new(wombat.VooiPoolDeposit)
		if err := state.Unpack(event, "Deposit", p.Abi, log); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.Token })
		if i < 0 {
			return nil, state.ErrInvalidLogReceived
		}
		return s.onDeposit(i, event)

	case p.Abi.Events["Swap"].ID:
		event := new(wombat.VooiPoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.FromToken })
		j := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.ToToken })
		if i < 0 || j < 0 {
			return nil, state.ErrInvalidLogReceived
		}
		return s.onSwap(i, j, event)

	case p.Abi.Events["Withdraw"].ID, p.Abi.Events["SetFee"].ID:
		// TODO update states
		return nil, state.ErrInvalidLogReceived
	default:
		return nil, nil
	}
}
