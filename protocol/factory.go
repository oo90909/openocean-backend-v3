package protocol

import (
	"backend.v3/constants/chain"
	pm "backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type FactoryRegistry interface {
	RegisterFactory(Factory[any]) error

	GetFactory(id string) (Factory[any], bool)
}

type FactoryRegistryCallback interface {
	AfterRegistered(FactoryRegistry)
}

// TODO
type FactoryFlags struct {
	WrapNative bool
	Rfq        bool
}

type Factory[S any] interface {
	Context() Context

	ChainId() chain.ChainId

	Id() string

	ProtocolName() string

	GetProtocols(from token.Token, to token.Token) []Protocol[S]

	Wrapping() bool
}

type WrappingFactory[S any] interface {
	Factory[S]

	UnderlyingOf(wrapper string) token.Token
}

type FactoryWithBackends[B any] interface {
	Backends() []Factory[B]
}

type BaseFactory[S any] struct {
	Ctx     Context
	Address common.Address
	Name    pm.ProtocolName
}

func (f *BaseFactory[S]) ChainId() chain.ChainId {
	return f.Ctx.ChainId()
}

func (f *BaseFactory[S]) Id() string {
	return f.Address.Hex()
}

func (f *BaseFactory[S]) ProtocolName() string {
	return string(f.Name)
}

func (f *BaseFactory[S]) Wrapping() bool {
	return false
}

type BaseWrappingFactory struct {
	Wrappings map[string]token.Token
}

func (f *BaseWrappingFactory) Wrapping() bool {
	return true
}

func (f *BaseWrappingFactory) UnderlyingOf(wrapper string) token.Token {
	return f.Wrappings[wrapper]
}
