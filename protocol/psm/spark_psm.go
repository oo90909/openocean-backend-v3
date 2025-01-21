package psm

import (
	"math/big"
	"slices"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/psm"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type SparkPsmProtocolFactory struct {
	protocol.BaseFactory

	rateProvider common.Address
	tokens       []token.Token
	p            *sparkPsmProtocol
}

func NewSparkPsmProtocolFactory(ctx protocol.Context, name name.ProtocolName, psm3, rateProvider common.Address, tokens []token.Token) protocol.Factory {
	f := &SparkPsmProtocolFactory{rateProvider: rateProvider, tokens: tokens}
	f.EnsureBaseFactory(ctx, psm3, name)
	f.Flgs.Wrapping = true

	p := &sparkPsmProtocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{psm3}, nil)
	p.EnsureBaseProtocol(f, psm3)
	p.Flgs.Sendable = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(psm.SparkPSMABI)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	f.p = p

	return f
}

func (f *SparkPsmProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	} else if f.p.Supports(from) && f.p.Supports(to) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

type sparkPsmState struct {
	Rate       *big.Int   `json:"r"`
	Balances   []*big.Int `json:"bs"`
	Precisions []*big.Int `json:"p"`
}

type sparkPsmProtocol struct {
	protocol.BaseStatefulProtocol[sparkPsmState]

	tokens []token.Token
}

func (p *sparkPsmProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &sparkPsmState{
		Rate: raws[0].(*big.Int),
	}
	s.Balances = make([]*big.Int, len(p.tokens))
	s.Precisions = make([]*big.Int, len(p.tokens))

	for i := range p.tokens {
		s.Balances[i] = raws[i+1].(*big.Int)
		s.Precisions[i] = constants.BigPows[p.tokens[i].Decimals()]
	}
	return s
}

func (p *sparkPsmProtocol) Calls() []*multicall.ContractCall {
	rateProviderC := multicall.NewContract(p.Factory().(*SparkPsmProtocolFactory).rateProvider, p.Abi)
	calls := []*multicall.ContractCall{
		rateProviderC.Call("getConversionRate"),
	}
	for i := range p.tokens {
		calls = append(calls, multicall.NewContract(p.tokens[i].Address(), abis.Erc20Abi).Call("balanceOf", p.Address()))
	}
	return calls
}

func (p *sparkPsmProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *sparkPsmProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(120_000)
	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := state.getSwapQuote(i, j, input)

		if state.Balances[j].Cmp(output) < 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

// index: usdc, usds, susds
func (s *sparkPsmState) getSwapQuote(i, j int, amount *big.Int) *big.Int {
	if i < 2 && j < 2 {
		return convertOneToOne(amount, s.Precisions[i], s.Precisions[j])
	} else if j == 2 {
		return convertToSUsds(amount, s.Rate, s.Precisions[i], s.Precisions[j])
	} else if i == 2 {
		return convertFromSUsds(amount, s.Rate, s.Precisions[j], s.Precisions[i])
	}
	return constants.BigZero
}

func (p *sparkPsmProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	data, _ := p.Abi.Pack("swapExactIn", from.Address(), to.Address(), amount, constants.BigZero, receiver, constants.BigTwo)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func convertOneToOne(amount, assetPrecision, convertAssetPrecision *big.Int) *big.Int {
	o := new(big.Int).Mul(amount, convertAssetPrecision)
	return o.Div(o, assetPrecision)
}

func convertToSUsds(amount, rate, assetPrecision, susdsPrecision *big.Int) *big.Int {
	s := new(big.Int).Mul(amount, constants.BigPows[27])
	return s.Div(s.Mul(s.Div(s, rate), susdsPrecision), assetPrecision)
}

func convertFromSUsds(amount, rate, assetPrecision, susdsPrecision *big.Int) *big.Int {
	s := new(big.Int).Mul(amount, rate)
	return s.Div(s.Mul(s.Div(s, constants.BigPows[27]), assetPrecision), susdsPrecision)
}
