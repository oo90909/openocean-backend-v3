package protocol

import (
	"backend.v3/constants/chain"
	pm "backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type FactoryRegistry interface {
	RegisterFactory(Factory) error

	GetFactory(id string) (Factory, bool)
}

type FactoryRegistryCallback interface {
	AfterRegistered(FactoryRegistry)
}

// TODO
type FactoryFlags struct {
	Wrapping   bool
	WrapNative bool
	Rfq        bool
}

type Factory interface {
	Context() Context

	ChainId() chain.ChainId

	Id() string

	ProtocolName() string

	GetProtocols(from token.Token, to token.Token) []Protocol

	Flags() FactoryFlags
}

type WrappingFactory interface {
	Factory

	UnderlyingOf(wrapper string) token.Token
}

type FactoryWithBackends interface {
	Backends() []Factory
}

type BaseFactory struct {
	ctx  Context
	name pm.ProtocolName

	Address common.Address
	Flgs    FactoryFlags
}

func (f *BaseFactory) EnsureBaseFactory(ctx Context, address common.Address, name pm.ProtocolName) {
	f.ctx = ctx
	f.Address = address
	f.name = name
}

func (f *BaseFactory) Context() Context {
	return f.ctx
}

func (f *BaseFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *BaseFactory) Id() string {
	return f.Address.Hex()
}

func (f *BaseFactory) ProtocolName() string {
	return string(f.name)
}

func (f *BaseFactory) Flags() FactoryFlags {
	return f.Flgs
}

type BaseWrappingFactory struct {
	Flgs      FactoryFlags
	Wrappings map[string]token.Token
}

func (f *BaseWrappingFactory) Flags() FactoryFlags {
	return f.Flgs
}

func (f *BaseWrappingFactory) UnderlyingOf(wrapper string) token.Token {
	return f.Wrappings[wrapper]
}
