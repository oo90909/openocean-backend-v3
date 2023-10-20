package protocol

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	pm "backend.v3/protocol/name"
	"backend.v3/route"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type ProtocolRegistry interface {
	RegisterProtocol(Protocol[any]) error

	GetProtocol(id string) Protocol[any]

	DeleteProtocol(id string) bool

	FindProtocols(from token.Token, to token.Token, disabled set.Set[pm.ProtocolName]) []Protocol[any]
}

type ProtocolFlags struct {
	WrapNative         bool
	Rfq                bool
	Recievable         bool
	Sendable           bool
	Multiple           bool
	SupportExactOutput bool
	RequireExactInput  bool
}

type Protocol[S any] interface {
	ChainId() chain.ChainId

	Id() string

	Name() string

	Factory() ProtocolFactory[any, S]

	Supports(token.Token) bool

	Flags() ProtocolFlags

	Stale() bool

	ComputeOutputs(from token.Token, to token.Token, input *big.Int) route.ComputationOutputs[Protocol[S]]
}

type WrappingProtocol[S any] interface {
	Protocol[S]

	Underlying() token.Token

	Wrapper() token.Token

	Rate() *big.Int
}

type ProtocolWithBackends[B any] interface {
	Backends() []Protocol[B]
}

type ProtocolWithDelegates[D any] interface {
	Delegates() []Protocol[D]
}

type BaseProtocol[S any, F ProtocolFactory[any, S]] struct {
	Flgs ProtocolFlags

	factory F
	address common.Address
}

func (p *BaseProtocol[S, F]) SetFields(factory F, address common.Address) {
	p.factory = factory
	p.address = address
}

func (p *BaseProtocol[S, F]) ChainId() chain.ChainId {
	return p.factory.ChainId()
}

func (p *BaseProtocol[S, F]) Id() string {
	return p.address.String()
}

func (p *BaseProtocol[S, F]) Name() string {
	return p.factory.Name()
}

func (p *BaseProtocol[S, F]) Factory() F {
	return p.factory
}

func (p *BaseProtocol[S, F]) Flags() ProtocolFlags {
	return p.Flgs
}
