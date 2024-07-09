package wrapper

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/lido"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type LidoWrapperFactory struct {
	protocol.BaseFactory

	underlying token.Token
	wrapper    token.Token
	protocol   protocol.Protocol
}

func NewLidoWrapperFactory(ctx protocol.Context, name name.ProtocolName, underlying, wrapper token.Token) protocol.Factory {
	f := &LidoWrapperFactory{underlying: underlying, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	p := &lidoWrapper{underlying: underlying, wrapper: wrapper}
	p.EnsureBaseProtocol(f, wrapper.Address())
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	p.Abi = abis.Get(lido.LidoWrapperABI)
	p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
	f.protocol = p

	return f
}

func (f *LidoWrapperFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (from.Equals(f.underlying) && to.Equals(f.wrapper)) || (from.Equals(f.wrapper) && to.Equals(f.underlying)) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

func (f *LidoWrapperFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.wrapper.Equals(wrapper) {
		return f.underlying
	}
	return nil
}

type lidoRates struct {
	Wrap   *big.Int `json:"w"`
	Unwrap *big.Int `json:"uw"`
}

type lidoWrapper struct {
	protocol.BaseStatefulProtocol[lidoRates]

	underlying token.Token
	wrapper    token.Token
}

func (w *lidoWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &lidoRates{
		Wrap:   raws[0].(*big.Int),
		Unwrap: raws[1].(*big.Int),
	}
}

func (w *lidoWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(w.Address(), w.Abi)
	return []*multicall.ContractCall{
		mc.Call("tokensPerStEth"),
		mc.Call("stEthPerToken"),
	}
}

func (w *lidoWrapper) Supports(t token.Token) bool {
	return w.underlying.Equals(t) || w.wrapper.Equals(t)
}

func (w *lidoWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := w.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(100_000)
	rate := state.Wrap
	if from.Equals(w.wrapper) {
		rate = state.Unwrap
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Mul(input, rate)
		return output.Div(output, constants.BigPows[18]), gas, nil
	}
}

func (w *lidoWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if from.Equals(w.underlying) {
		data, _ = w.Abi.Pack("wrap", amount)
	} else {
		data, _ = w.Abi.Pack("unwrap", amount)
	}
	call := b.BuildCallWithTarget(data, w.Address())
	bias := big.NewInt(4)

	if from.Equals(w.underlying) {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, w.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (w *lidoWrapper) Underlying() token.Token {
	return w.underlying
}

func (w *lidoWrapper) Wrapper() token.Token {
	return w.wrapper
}
