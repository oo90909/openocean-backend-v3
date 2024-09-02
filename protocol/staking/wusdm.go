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

type WUsdmWrapperFactory struct {
	protocol.BaseFactory

	asset   token.Token
	wrapper token.Token
	w       protocol.Protocol
}

func NewWUsdmWrapperFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token) protocol.Factory {
	f := &WUsdmWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	w := &WUsdmWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WusdmABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(time.Minute)
	w.Flgs.Sendable = true
	f.w = w

	return f
}

func (f *WUsdmWrapperFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(to) && f.wrapper.Equals(from)) || (f.asset.Equals(from) && f.wrapper.Equals(to)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

func (f *WUsdmWrapperFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.wrapper.Equals(wrapper) {
		return f.asset
	}
	return nil
}

type wWUsdmState struct {
	Supply *big.Int `json:"s"`
	Assets *big.Int `json:"a"`
}

// previewDeposit
// assets.mulDiv(totalSupply() + 10 ** _decimalsOffset(), totalAssets() + 1, rounding)
func (s *wWUsdmState) deposit(amount *big.Int) *big.Int {
	r := new(big.Int).Quo(new(big.Int).Mul(amount, new(big.Int).Add(s.Supply, constants.BigOne)),
		new(big.Int).Add(s.Assets, constants.BigOne))
	return r
}

// previewWithdraw
func (s *wWUsdmState) redeem(share *big.Int) *big.Int {
	r := new(big.Int).Quo(new(big.Int).Mul(share, new(big.Int).Add(s.Assets, constants.BigOne)),
		new(big.Int).Add(s.Supply, constants.BigOne))
	return r
}

type WUsdmWrapper struct {
	protocol.BaseStatefulProtocol[wWUsdmState]

	asset   token.Token
	wrapper token.Token
}

func (p *WUsdmWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &wWUsdmState{
		Supply: raws[0].(*big.Int),
		Assets: raws[1].(*big.Int),
	}
}

func (p *WUsdmWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
}

func (p *WUsdmWrapper) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *WUsdmWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(90_000)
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

func (p *WUsdmWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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
		data, _ := p.Abi.Pack("redeem", amount, receiver, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
