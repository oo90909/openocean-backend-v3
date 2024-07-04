package staking

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type StakeWiseProtocolFactory struct {
	protocol.BaseFactory

	stake token.Token
	p     protocol.Protocol
}

func NewStakeWiseProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, stake token.Token) protocol.Factory {
	f := &StakeWiseProtocolFactory{stake: stake}
	f.EnsureBaseFactory(ctx, pool, name)
	f.Flgs.Wrapping = true

	p := &stakeWiseProtocol{}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil)
	p.EnsureBaseProtocol(f, pool)
	p.Flgs.Sendable = true
	p.Flgs.SupportExactOutput = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(staking.StakeWiseABI)
	f.p = p

	return f
}

func (f *StakeWiseProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() && to.Equals(f.stake) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

func (f *StakeWiseProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.stake.Equals(wrapper) {
		return token.EtherOnChain(f.ChainId())
	}
	return nil
}

type stateWiseState struct {
	Paused bool `json:"pd"`
}

type stakeWiseProtocol struct {
	protocol.BaseStatefulProtocol[stateWiseState]
}

func (p *stakeWiseProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &stateWiseState{Paused: raws[0].(bool)}
}

func (p *stakeWiseProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{mc.Call("paused")}
}

func (p *stakeWiseProtocol) Supports(t token.Token) bool {
	return t.Native() || p.Factory().(*StakeWiseProtocolFactory).stake.Equals(t)
}

func (p *stakeWiseProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	gas := big.NewInt(120_000)
	if !args.PrevSupportExactOutput() {
		var v struct{}
		args.Values()[protocol.InvalidateExactOutput] = v
	}
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) { return new(big.Int).Set(input), gas, nil }
}

func (p *stakeWiseProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	data, _ := p.Abi.Pack("stakeOnBehalf", receiver)
	call := b.BuildCallWithTargetAndValue(data, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, constants.BigZero)
	}
}
