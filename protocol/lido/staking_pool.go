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

type LidoStakingProtocol struct {
	protocol.BaseStatefulProtocol[stakingState]

	tokens []token.Token
}

func (p *LidoStakingProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &stakingState{
		Ratio: raws[0].(*big.Int),
	}
	return state
}

func (p *LidoStakingProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.tokens[1].Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("getSharesByPooledEth", constants.BigPows[18]),
	}
	return calls
}

func (p *LidoStakingProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *LidoStakingProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 180_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, from.Native(), p.tokens[1].Equals(to)), gas, nil
	}
}

func (p *LidoStakingProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte // = []byte{0x0}
	stEth := p.tokens[1].Equals(to)
	var contractAddress common.Address
	bias := big.NewInt(4)
	value := constants.BigZero
	if from.Native() {
		if stEth {
			data, _ = p.Abi.Pack("submit", common.HexToAddress(p.Factory().Id()))
			contractAddress = p.Address()
		} else {
			contractAddress = p.tokens[2].Address()
		}
		bias = constants.BigZero
		value = amount
	} else {
		method := "unwrap"
		if !stEth {
			method = "wrap"
		}
		data, _ = wrapingAbi.Pack(method, amount)
		contractAddress = p.tokens[2].Address()
	}

	call := b.BuildCallWithTargetAndValue(data, contractAddress, value)

	if from.Native() || stEth {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, contractAddress, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
