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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var maxInt128Hash = common.HexToHash("0x000000000000000000000000000000007fffffffffffffffffffffffffffffff")

type volatileProtocol struct {
	protocol.BaseStatefulProtocol[volatileState]

	tokens []token.Token
}

func (p *volatileProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	weights := raws[2].([]*big.Int)
	balances := raws[3].([]*big.Int)
	return &volatileState{
		Fee:           new(big.Int).SetUint64(uint64(raws[0].(uint32))),
		FeeMultiplier: raws[1].(*big.Int),
		Weights:       weights[1:],
		Weight:        weights[0],
		Balances:      balances[1:],
	}
}

func (p *volatileProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("fee1e9"),
		mc.Call("feeMultiplier"),
		mc.Call("tokenWeights"),
		mc.Call("poolBalances"),
	}
}

func (p *volatileProtocol) Supports(t token.Token) bool {
	return slices.ContainsFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) })
}

func (p *volatileProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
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

func (p *volatileProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var tokenRef [][32]byte
	if from.Native() {
		tokenRef = append(tokenRef, velocoreToken(to))
	} else {
		tokenRef = append(tokenRef, velocoreToken(from))
	}
	if from.Native() || to.Native() {
		tokenRef = append(tokenRef, velocoreToken(token.EtherOnChain(p.ChainId())))
	} else {
		tokenRef = append(tokenRef, velocoreToken(to))
	}

	deposit := []*big.Int{constants.BigZero, constants.BigZero}
	if !from.Native() {
		deposit[0] = amount
	}

	var b0, b1 [32]byte
	copy(b0[:], maxInt128Hash[:])
	copy(b1[:], maxInt128Hash[:])
	b1[0] = 1
	if from.Native() {
		b0[1] = 1 // 0x000100000000000000000000000000007fffffffffffffffffffffffffffffff
		b1[1] = 2 // 0x010200000000000000000000000000007fffffffffffffffffffffffffffffff
	} else {
		b0[1] = 2 // 0x000200000000000000000000000000007fffffffffffffffffffffffffffffff
		b1[1] = 1 // 0x010100000000000000000000000000007fffffffffffffffffffffffffffffff
	}

	data, _ := facetAbi.Pack(
		"execute",
		tokenRef,
		deposit,
		[]velocore.VelocoreOperation{
			{
				//PoolId:            p.Address().Hash(),
				TokenInformations: [][32]byte{b0, b1},
				Data:              []byte{},
			},
		},
	)

	facet := p.Factory().(*VelocoreVolatileFactory).facet
	if from.Native() {
		call := b.BuildCallWithTargetAndValue(data, facet, amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		call := b.BuildCallWithTarget(data, facet)
		bias := big.NewInt(4 + 32*7)
		approve, approveBias := b.SafeApproveCall(from, facet, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *volatileProtocol) processLog(s *volatileState, log *types.Log, header *types.Header) (*volatileState, error) {
	if log.Address == p.Factory().(*VelocoreVolatileFactory).facet {
		switch log.Topics[0] {
		case facetAbi.Events["Swap"].ID:
			if p.Address() == common.BytesToAddress(log.Topics[1][:]) {
				event := new(velocore.VelocoreFacetSwap)
				if err := state.Unpack(event, "Swap", facetAbi, log); err != nil {
					return nil, err
				}
				return s.delta(p.indicesOfTokenRef(event.TokenRef), event.Delta), nil
			}
		case facetAbi.Events["Gauge"].ID:
			if p.Address() == common.BytesToAddress(log.Topics[1][:]) {
				event := new(velocore.VelocoreFacetGauge)
				if err := state.Unpack(event, "Gauge", facetAbi, log); err != nil {
					return nil, err
				}
				return s.delta(p.indicesOfTokenRef(event.TokenRef), event.Delta), nil
			}
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["FeeChanged"].ID {
		event := new(velocore.ConstantProductPoolFeeChanged)
		if err := state.Unpack(event, "FeeChanged", p.Abi, log); err != nil {
			return nil, err
		}
		return &volatileState{
			Fee:           new(big.Int).Div(event.Fee1e18, constants.BigPows[8]),
			FeeMultiplier: s.FeeMultiplier,
			Weights:       s.Weights,
			Weight:        s.Weight,
			Balances:      s.Balances,
		}, nil
	}

	return nil, nil
}

func (p *volatileProtocol) indicesOfTokenRef(tokens [][32]byte) []int {
	indices := make([]int, len(tokens))
	for i, t := range tokens {
		indices[i] = slices.IndexFunc(p.tokens, func(v token.Token) bool {
			return v.Address() == common.BytesToAddress(t[:])
		})
	}
	return indices
}
