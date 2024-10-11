package wombat

import (
	"math/big"
	"slices"
	"strings"

	"backend.v3/abis"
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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	statAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "pool",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "token",
                "type": "address"
            }
        ],
        "name": "wombatAssetState",
        "outputs": [
            {
                "internalType": "uint8",
                "name": "decimals",
                "type": "uint8"
            },
            {
                "internalType": "uint256",
                "name": "cash",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "liability",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "relativePrice",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "pool",
                "type": "address"
            }
        ],
        "name": "wombatPoolState",
        "outputs": [
            {
                "internalType": "bool",
                "name": "paused",
                "type": "bool"
            },
            {
                "internalType": "uint256",
                "name": "ampFactor",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "haircutRate",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))
)

type wombatProtocol struct {
	protocol.BaseStatefulProtocol[wombatState]

	dynamic bool
	tokens  []token.Token
}

func (p *wombatProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	first := raws[0].([]any)
	state := &wombatState{
		Dynamic:     p.dynamic,
		Paused:      first[0].(bool),
		Amp:         first[1].(*big.Int),
		HaircutRate: first[2].(*big.Int),
	}
	assets := make([]*wombatAssetState, len(p.tokens))
	for i, v := range raws[1 : 1+len(p.tokens)] {
		r := v.([]any)
		assets[i] = &wombatAssetState{
			Decimals:      r[0].(uint8),
			Cash:          r[1].(*big.Int),
			Liability:     r[2].(*big.Int),
			RelativePrice: r[3].(*big.Int),
		}
	}
	state.Assets = assets
	state.EndCovRatio = raws[1+len(p.tokens)].(*big.Int)
	state.StartCovRatio = raws[2+len(p.tokens)].(*big.Int)
	return state
}

func (p *wombatProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Factory().(*WombatProtocolFactory).state, &statAbi)
	calls := make([]*multicall.ContractCall, 0, len(p.tokens)+2)
	calls = append(calls, mc.Call("wombatPoolState", p.Address()))
	for _, t := range p.tokens {
		calls = append(calls, mc.Call("wombatAssetState", p.Address(), t.Address()))
	}
	// extra states
	calls = append(calls, multicall.NewContract(p.Address(), abis.Get(wombat.WombatPoolABI)).Call("endCovRatio"))
	calls = append(calls, multicall.NewContract(p.Address(), abis.Get(wombat.WombatPoolABI)).Call("startCovRatio"))
	return calls
}

func (p *wombatProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(e token.Token) bool { return e.Equals(t) }) >= 0
}

func (p *wombatProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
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

func (p *wombatProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), amount, constants.BigZero, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *wombatProtocol) processLog(s *wombatState, log *types.Log, header *types.Header) (*wombatState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Paused"].ID:
		return s.onPaused()
	case p.Abi.Events["Unpaused"].ID:
		return s.onUnpaused()
	case p.Abi.Events["SetAmpFactor"].ID:
		event := new(wombat.WombatPoolSetAmpFactor)
		if err := state.Unpack(event, "SetAmpFactor", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSetAmpFactor(event)
	case p.Abi.Events["SetHaircutRate"].ID:
		event := new(wombat.WombatPoolSetHaircutRate)
		if err := state.Unpack(event, "SetHaircutRate", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSetHaircutRate(event)
	case p.Abi.Events["FillPool"].ID:
		event := new(wombat.WombatPoolFillPool)
		if err := state.Unpack(event, "FillPool", p.Abi, log); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.Token })
		if i < 0 {
			return nil, state.ErrInvalidLogReceived
		}
		return s.onFillPool(i, event)
	case p.Abi.Events["Deposit"].ID:
		event := new(wombat.WombatPoolDeposit)
		if err := state.Unpack(event, "Deposit", p.Abi, log); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.Token })
		if i < 0 {
			return nil, state.ErrInvalidLogReceived
		}
		return s.onDeposit(i, event)
	case p.Abi.Events["Swap"].ID:
		event := new(wombat.WombatPoolSwap)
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
