package protocol

import (
	"backend.v3/constants/chain"
	pm "backend.v3/protocol/name"
	"backend.v3/token"
)

type ProtocolFactoryRegistry interface {
	RegisterFactory(ProtocolFactory[any, any]) error

	GetFactory(id string) ProtocolFactory[any, any]
}

type ProtocolFactoryRegistryCallback interface {
	AfterRegistered(ProtocolFactoryRegistry)
}

type ProtocolFactory[P any, S any] interface {
	ChainId() chain.ChainId

	Id() string

	Name() string

	GetProtocols(from token.Token, to token.Token) []Protocol[S]

	Wrapping() bool
}

type WrappingProtocolFactory[P any] interface {
	ProtocolFactory[P, any]

	UnderlyingOf(wrapper string) token.Token
}

type ProtocolFactoryWithBackends[B any] interface {
	Backends() []ProtocolFactory[B, any]
}

type BaseProtocolFactory struct {
	chainId chain.ChainId
	name    pm.ProtocolName
}

func (f *BaseProtocolFactory) SetFields(chainId chain.ChainId, name pm.ProtocolName) {
	f.chainId = chainId
	f.name = name
}

func (f *BaseProtocolFactory) ChainId() chain.ChainId {
	return f.chainId
}

func (f *BaseProtocolFactory) Name() string {
	return string(f.name)
}

func (f *BaseProtocolFactory) Wrapping() bool {
	return false
}

type BaseWrappingProtocolFactory struct {
	wrapping map[string]token.Token
}

func (f *BaseWrappingProtocolFactory) Wrapping() bool {
	return true
}

func (f *BaseWrappingProtocolFactory) UnderlyingOf(wrapper string) token.Token {
	return f.wrapping[wrapper]
}
