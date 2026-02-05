package elfomo

import (
	"math/big"
	"slices"
	"sort"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type elfomoState struct {
	Reserves []*big.Int `json:"rs"`
}

var (
	sampleSize = 15
	buffer     = big.NewInt(9998)
)

type elfomoProtocol struct {
	protocol.BaseStatefulProtocol[elfomoState]

	tokens  []token.Token
	samples [][][2]*big.Int
}

func (p *elfomoProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	idx := 0
	for i := range p.samples {
		for j := range p.samples[i] {
			if idx >= len(raws) {
				continue
			}
			out := raws[idx].(*big.Int)
			p.samples[i][j][1] = out
			if p.samples[i][j][1] != nil {
				p.samples[i][j][1] = new(big.Int).Div(new(big.Int).Mul(p.samples[i][j][1], buffer), constants.FeeDenominator)
			}
			idx++
		}
	}
	var reserves = [2]*big.Int{big.NewInt(0), big.NewInt(0)}
	for i := range p.samples {
		for _, sample := range p.samples[i] {
			if sample[1] != nil && reserves[i].Cmp(sample[1]) < 0 {
				reserves[1-i].Set(sample[1])
			}
		}
	}
	return &elfomoState{reserves[:]}
}

func (p *elfomoProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Factory().(*ElfomoProtocolFactory).Address, p.Abi)
	calls := []*multicall.ContractCall{}

	samples := make([][][2]*big.Int, len(p.tokens))
	for i := range p.tokens {
		samples[i] = make([][2]*big.Int, sampleSize)
		var start int
		if p.tokens[i].Decimals() < uint8(sampleSize/2) {
			start = 0
		} else {
			start = int(p.tokens[i].Decimals()) - sampleSize/2
		}
		index := 0
		for k := start; k <= start+sampleSize-1; k++ {
			samples[i][index] = [2]*big.Int{constants.BigPows[uint8(k)], big.NewInt(0)}
			calls = append(calls,
				mc.Call("getAmountOut",
					p.tokens[i].Address(),
					p.tokens[1-i].Address(),
					samples[i][index][0],
				))
			index++
		}
	}
	p.samples = samples
	return calls
}

func (p *elfomoProtocol) tokenIndex(a common.Address) int {
	return slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == a })
}

func (p *elfomoProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *elfomoProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || len(p.samples) == 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 300_000)
	indexIn := p.tokenIndex(from.Address())
	indexOut := p.tokenIndex(to.Address())
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		samples := p.samples[indexIn]
		idx := sort.Search(len(samples), func(i int) bool {
			return samples[i][0].Cmp(input) > 0
		})
		sampleIndex := max(idx-1, 0)
		var output *big.Int
		if sampleIndex >= len(samples) {
			output = constants.BigZero
		} else {
			output = new(big.Int).Div(new(big.Int).Mul(input, samples[sampleIndex][1]), samples[sampleIndex][0])
			if output.Cmp(state.Reserves[indexOut]) >= 0 {
				output = constants.BigZero
			}
		}
		return output, gas, nil
	}
}

func (p *elfomoProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	route := p.Factory().(*ElfomoProtocolFactory).Address
	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), amount, constants.BigZero, receiver, big.NewInt(12))
	call := b.BuildCallWithTarget(data, route)
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, route, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
