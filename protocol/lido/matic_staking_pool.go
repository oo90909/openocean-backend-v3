package lido

import (
	"math/big"
	"slices"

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

type LidoMaticStakingProtocol struct {
	protocol.BaseStatefulProtocol[stakingMaticState]

	tokens []token.Token
}

func (p *LidoMaticStakingProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &stakingMaticState{
		totalSupply: raws[0].(*big.Int),
		poolMatic:   raws[1].(*big.Int),
	}
	return state
}

func (p *LidoMaticStakingProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *LidoMaticStakingProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("totalSupply"),         //stMatic
		mc.Call("getTotalPooledMatic"), //stMatic
	}
	return calls
}

func (p *LidoMaticStakingProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 700_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, p.tokens[0].Equals(to)), gas, nil
	}
}

func (p *LidoMaticStakingProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("submit", amount, common.HexToAddress(p.Factory().Id()))
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
