package wrapper

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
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
	f.Wrappings = map[common.Address]token.Token{wrapper.Address(): native}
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
	if (from.Native() && from.Wrapped().Equals(to)) || (to.Native() && to.Wrapped().Equals(from)) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

type NativeWrapper struct {
	protocol.BaseProtocol

	native  token.Token
	wrapper token.Token
}

func newNativeWrapper(factory *NativeWrapperFactory) *NativeWrapper {
	w := &NativeWrapper{
		native:  factory.native,
		wrapper: factory.wrapper,
	}
	w.EnsureBaseProtocol(factory, constants.ZeroAddress)
	return w
}

func (w *NativeWrapper) Supports(t token.Token) bool {
	return w.native.Equals(t) || w.wrapper.Equals(t)
}

func (w *NativeWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	gas := constants.BigZero // TODO
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) { return input, gas, nil }
}

func (w *NativeWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

}

func (w *NativeWrapper) Underlying() token.Token {
	return w.native
}

func (w *NativeWrapper) Wrapper() token.Token {
	return w.wrapper
}

func (w *NativeWrapper) Rate() *big.Int {
	return big.NewInt(1)
}
