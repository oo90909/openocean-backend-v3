package staking

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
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

type OethWrapperFactory struct {
	protocol.BaseFactory

	asset   token.Token
	wrapper token.Token
	w       protocol.Protocol
}

func NewOethWrapperFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token) protocol.Factory {
	f := &OethWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	w := &oethWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WoethABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = w

	return f
}

func (f *OethWrapperFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(to) && f.wrapper.Equals(from) && f.ProtocolName() != string(name.Usdx) && f.ProtocolName() != string(name.SwBera)) || (f.asset.Equals(from) && f.wrapper.Equals(to)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

func (f *OethWrapperFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.wrapper.Equals(wrapper) {
		return f.asset
	}
	return nil
}

type woethState struct {
	Supply        *big.Int `json:"s"`
	Assets        *big.Int `json:"a"`
	AssetsBalance *big.Int `json:"ab"`
}

func (s *woethState) deposit(amount *big.Int) *big.Int {
	r := new(big.Int).Mul(amount, s.Supply)
	return r.Quo(r, s.Assets)
}

func (s *woethState) redeem(amount *big.Int) *big.Int {
	r := new(big.Int).Mul(amount, s.Assets)
	out := r.Quo(r, s.Supply)
	if s.AssetsBalance != nil && s.AssetsBalance.Cmp(out) > 0 {
		return out
	}
	return constants.BigZero
}

type oethWrapper struct {
	protocol.BaseStatefulProtocol[woethState]

	asset   token.Token
	wrapper token.Token
}

func (p *oethWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &woethState{
		Supply:        raws[0].(*big.Int),
		Assets:        raws[1].(*big.Int),
		AssetsBalance: constants.BigZero,
	}
	if len(raws) == 3 {
		state.AssetsBalance = raws[2].(*big.Int)
	}
	return state
}

func (p *oethWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
	if p.Name() != string(name.Magma) {
		calls = append(calls, multicall.NewContract(p.wrapper.Address(), abis.Erc20Abi).Call("balanceOf"))
	}
	return calls
}

func (p *oethWrapper) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *oethWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(90_000)
	if p.Name() == string(name.Magma) {
		gas = big.NewInt(5_000_000)
	}
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.asset.Equals(from) {
			output = state.deposit(input)
		} else {
			output = state.redeem(input)
		}
		return output, gas, nil
	}
}

func (p *oethWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("deposit", amount, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := p.Abi.Pack("redeem", amount, receiver, b.Request.Caller)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
