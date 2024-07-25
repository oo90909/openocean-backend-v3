package velocore

import (
	"math/big"
	"slices"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/velocore"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type stableProtocol struct {
	protocol.BaseStatefulProtocol[stableState]

	tokens []token.Token
}

func (p *stableProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	typ0, _ := abi.NewType("uint96", "", nil)
	typ1, _ := abi.NewType("int256", "", nil)
	args := abi.Arguments{
		{Type: typ0},
		{Type: typ1},
	}
	param, _ := args.Unpack(raws[0].([]byte))

	scales := make([]uint8, len(p.tokens))
	balances := make([]*big.Int, len(p.tokens))
	lpBalances := make([]*big.Int, len(p.tokens))
	for i := range p.tokens {
		info := raws[i*3+1].([]any)
		scales[i] = info[1].(uint8)
		balances[i] = raws[i*3+2].(*big.Int)
		lpBalances[i] = raws[i*3+3].(*big.Int)
	}

	return &stableState{
		Fee:        param[0].(*big.Int),
		Amp:        param[1].(*big.Int),
		Scales:     scales,
		Balances:   balances,
		LpBalances: lpBalances,
	}
}

func (p *stableProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	//lens := multicall.NewContract(p.Factory().(*VelocoreStableProtocolFactory).lens, &lensAbi)
	calls := []*multicall.ContractCall{
		mc.Call("poolParams"),
	}
	// for i, t := range p.tokens {
	// 	b := [32]byte(t.Address().Hash())
	// 	lp := [32]byte(p.Address().Hash())
	// 	lp[0] = 2
	// 	lp[11] = byte(i)
	// 	calls = append(
	// 		calls,
	// 		mc.Call("tokenInfo", b),
	// 		lens.Call("getPoolBalance", p.Address(), b),
	// 		lens.Call("getPoolBalance", p.Address(), lp),
	// 	)
	// }
	return calls
}

func (p *stableProtocol) Supports(t token.Token) bool {
	return slices.ContainsFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) })
}

func (p *stableProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(to) })
	if i < 0 || j < 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 120_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		_, output := state.compute(i, j, input)
		return output, gas, nil
	}
}

func (p *stableProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	facet := p.Factory().(*VelocoreStableProtocolFactory).Address
	data, _ := facetAbi.Pack(
		"execute",
		[][32]byte{velocoreToken(to), velocoreToken(from)},
		[]*big.Int{constants.BigZero, amount},
		[]velocore.VelocoreOperation{
			{
				//PoolId: p.Address(),
				TokenInformations: [][32]byte{
					common.HexToHash("0x000100000000000000000000000000007fffffffffffffffffffffffffffffff"),
					common.HexToHash("0x010200000000000000000000000000007fffffffffffffffffffffffffffffff"),
				},
				Data: []byte{},
			},
		},
	)
	call := b.BuildCallWithTarget(data, facet)
	bias := big.NewInt(4 + 32*8)
	approve, approveBias := b.SafeApproveCall(from, facet, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *stableProtocol) processLog(s *stableState, log *types.Log, header *types.Header) (*stableState, error) {
	if log.Address == p.Factory().(*VelocoreStableProtocolFactory).Address {
		switch log.Topics[0] {
		case facetAbi.Events["Swap"].ID:
			event := new(velocore.VelocoreFacetSwap)
			if err := state.Unpack(event, "Swap", facetAbi, log); err != nil {
				return nil, err
			}
			if event.Pool == p.Address() {
				return s.swap(p, event)
			}
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["FeeChanged"].ID {
		event := new(velocore.VelocoreStablePoolFeeChanged)
		if err := state.Unpack(event, "FeeChanged", p.Abi, log); err != nil {
			return nil, err
		}
		return &stableState{
			Fee:        event.Fee1e18,
			Amp:        s.Amp,
			Scales:     s.Scales,
			Balances:   s.Balances,
			LpBalances: s.LpBalances,
		}, nil
	}

	return nil, nil
}
