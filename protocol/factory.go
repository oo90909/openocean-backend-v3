package protocol

import (
	"backend.v3/constants/chain"
	pm "backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type ProtocolFactoryRegistry interface {
	RegisterFactory(ProtocolFactory[any]) error

	GetFactory(id string) ProtocolFactory[any]
}

type ProtocolFactory[S any] interface {
	ChainId() chain.ChainId

	Id() string

	Name() string

	GetProtocols(from token.Token, to token.Token) []Protocol[S]

	Wrapping() bool

	AfterRegistered(ProtocolFactoryRegistry)
}

type WrappingProtocolFactory[S any] interface {
	ProtocolFactory[S]

	UnderlyingOf(wrapper string) token.Token
}

type ProtocolFactoryWithBackends[B any] interface {
	Backends() []ProtocolFactory[B]
}

type BaseProtocolFactory struct {
	chainId chain.ChainId
	name    pm.ProtocolName
	address common.Address
}

func (f *BaseProtocolFactory) SetFields(chainId chain.ChainId, name pm.ProtocolName, address common.Address) {
	f.chainId = chainId
	f.name = name
	f.address = address
}

func (f *BaseProtocolFactory) ChainId() chain.ChainId {
	return f.chainId
}

func (f *BaseProtocolFactory) Id() string {
	return f.address.String()
}

func (f *BaseProtocolFactory) Name() string {
	return string(f.name)
}

func (f *BaseProtocolFactory) Wrapping() bool {
	return false
}

func (f *BaseProtocolFactory) AfterRegistered(registry ProtocolFactoryRegistry) {}

type BaseWrappingProtocolFactory struct {
	wrapping map[string]token.Token
}

func (f *BaseWrappingProtocolFactory) Wrapping() bool {
	return true
}

func (f *BaseWrappingProtocolFactory) UnderlyingOf(wrapper string) token.Token {
	return f.wrapping[wrapper]
}
