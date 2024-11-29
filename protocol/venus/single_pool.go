package venus

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/venus"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
)

type venusSingleTokenState struct {
	Paused       bool     `json:"p"`
	BasePrice    *big.Int `json:"bp"`
	QuotePrice   *big.Int `json:"qp"`
	Incentive    *big.Int `json:"inc"`
	QuoteBalance *big.Int `json:"qb"`
}

func (s *venusSingleTokenState) compute(input *big.Int) *big.Int {
	incentive := new(big.Int).Add(s.Incentive, constants.BigPows[18])
	conversion := incentive.Mul(s.BasePrice, incentive).Quo(incentive, s.QuotePrice)
	output := conversion.Mul(input, conversion).Quo(conversion, constants.BigPows[18])
	if output.Cmp(s.QuoteBalance) > 0 {
		output.SetUint64(0)
	}
	return output
}

type venusSingleTokenProtocol struct {
	protocol.BaseStatefulProtocol[venusSingleTokenState]

	base  token.Token
	quote token.Token
}

func (p *venusSingleTokenProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &venusSingleTokenState{
		Paused:       raws[0].(bool),
		BasePrice:    raws[1].(*big.Int),
		QuotePrice:   raws[2].(*big.Int),
		Incentive:    raws[3].([]any)[0].(*big.Int),
		QuoteBalance: raws[4].(*big.Int),
	}
}

func (p *venusSingleTokenProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	oracle := multicall.NewContract(p.Factory().(*VenusSingleTokenFactory).oracle, abis.Get(venus.ResilientOracleABI))
	return []*multicall.ContractCall{
		mc.Call("conversionPaused"),
		oracle.Call("getPrice", p.base.Address()),
		oracle.Call("getPrice", p.quote.Address()),
		mc.Call("conversionConfigurations", p.base.Address(), p.quote.Address()),
		multicall.NewContract(p.quote.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *venusSingleTokenProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *venusSingleTokenProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 240_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input), gas, nil
	}
}

func (p *venusSingleTokenProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("convertExactTokens", amount, constants.BigZero, from.Address(), to.Address(), receiver)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
