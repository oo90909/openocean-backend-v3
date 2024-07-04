package staking

import (
	"math/big"
	"time"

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

type RocketProtocolFactory struct {
	protocol.BaseFactory

	stake     token.Token
	unstaking protocol.Protocol
}

func NewRocketProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, stake token.Token) protocol.Factory {
	f := &RocketProtocolFactory{stake: stake}
	f.EnsureBaseFactory(ctx, pool, name)
	f.Flgs.Wrapping = true

	unstaking := &rocketUnstakingProtocol{}
	unstaking.EnsureStatefulLogSubscriber(ctx, []common.Address{stake.Address()}, nil)
	unstaking.EnsureBaseProtocol(f, stake.Address())
	unstaking.Abi = abis.Get(staking.RethABI)
	unstaking.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(time.Minute)
	f.unstaking = unstaking

	return f
}

func (f *RocketProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(f.stake) && to.Native() {
		return []protocol.Protocol{f.unstaking}
	}
	return nil
}

func (f *RocketProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.stake.Equals(wrapper) {
		return token.EtherOnChain(f.ChainId())
	}
	return nil
}

type unstakingState struct {
	Rate  *big.Int `json:"rt"`
	Total *big.Int `json:"tot"`
}

type rocketUnstakingProtocol struct {
	protocol.BaseStatefulProtocol[unstakingState]
}

func (p *rocketUnstakingProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &unstakingState{
		Rate:  raws[0].(*big.Int),
		Total: raws[1].(*big.Int),
	}
}

func (p *rocketUnstakingProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getExchangeRate"),
		mc.Call("getTotalCollateral"),
	}
}

func (p *rocketUnstakingProtocol) Supports(t token.Token) bool {
	return t.Native() || p.Factory().(*RocketProtocolFactory).stake.Equals(t)
}

func (p *rocketUnstakingProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(120_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Mul(input, state.Rate)
		output = output.Div(output, constants.BigPows[18])
		if output.Cmp(state.Total) > 0 {
			output.SetUint64(0)
		}
		return output, gas, nil
	}
}

func (p *rocketUnstakingProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("burn", amount)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	if b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}
