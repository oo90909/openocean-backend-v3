package wrapper

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type NativeWrapperFactory struct {
	protocol.BaseWrappingFactory

	ctx      protocol.Context
	name     name.ProtocolName
	native   token.Token
	wrapper  token.Token
	protocol *NativeWrapper
}

func NewNativeWrapperFactory(ctx protocol.Context, name name.ProtocolName, wrapper token.Token) protocol.Factory {
	native := token.EtherOnChain(ctx.ChainId())
	if wrapper == nil {
		wrapper = native.Wrapped()
	}
	f := &NativeWrapperFactory{
		ctx:     ctx,
		name:    name,
		native:  native,
		wrapper: wrapper,
	}
	f.Flgs.Wrapping = true
	f.Wrappings.Store(wrapper.Address(), native)
	f.protocol = newNativeWrapper(f)
	return f
}

func (f *NativeWrapperFactory) Context() protocol.Context {
	return f.ctx
}

func (f *NativeWrapperFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *NativeWrapperFactory) Id() string {
	return f.wrapper.Address().Hex()
}

func (f *NativeWrapperFactory) ProtocolName() string {
	return string(f.name)
}

func (f *NativeWrapperFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.protocol.Supports(from) && f.protocol.Supports(to) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

type NativeWrapper struct {
	protocol.BaseProtocol

	native  token.Token
	wrapper token.Token
	abi     *abi.ABI
}

func newNativeWrapper(factory *NativeWrapperFactory) *NativeWrapper {
	w := &NativeWrapper{
		native:  factory.native,
		wrapper: factory.wrapper,
		abi:     abis.Get(erc20.WethABI),
	}
	w.EnsureBaseProtocol(factory, factory.wrapper.Address())
	w.Flgs.SupportExactOutput = true
	w.Flgs.Slipless = true
	return w
}

func (w *NativeWrapper) Supports(t token.Token) bool {
	return w.native.Equals(t) || w.wrapper.Equals(t)
}

func (w *NativeWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	gas := gasstation.GetInSliceOrDefault(w, 0, 45_000)
	if to.Native() {
		if w.ChainId() == chain.Metis && from.Equals(to.Wrapped()) {
			// default metis wrapper cannot unwrap
			return nil
		}
		gas = gasstation.GetInSliceOrDefault(w, 1, 30_000)
	}
	if w.ChainId() == chain.Metis && w.wrapper.Equals(token.EtherOnChain(chain.Metis).Wrapped()) {
		// default metis wrapper will auto wrap
		gas = constants.BigZero
	}
	if !args.PrevSupportExactOutput() {
		var v struct{}
		args.Values()[protocol.InvalidateExactOutput] = v
	}
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) { return new(big.Int).Set(input), gas, nil }
}

func (w *NativeWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	if w.ChainId() == chain.Metis && w.wrapper.Equals(token.EtherOnChain(chain.Metis).Wrapped()) {
		// default metis wrapper will auto wrap
		b.Flags = b.Flags.Set(trade.ForceNextDirect)
		return
	}

	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	deposit := from.Native()

	var data []byte
	if deposit {
		data, _ = w.abi.Pack("deposit")
	} else {
		data, _ = w.abi.Pack("withdraw", amount)
	}
	value := constants.BigZero
	if deposit {
		value = amount
	}
	call := b.BuildCallWithTargetAndValue(data, w.wrapper.Address(), value)

	if b.FirstInRoute {
		b.Append(call)
	} else {
		var bias int64
		if !deposit {
			bias = 4
		}
		b.SingleDistributionCall(from, call, big.NewInt(bias))
	}
}

func (w *NativeWrapper) Underlying() token.Token {
	return w.native
}

func (w *NativeWrapper) Wrapper() token.Token {
	return w.wrapper
}
