package protocol

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	pm "backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type Predicate func(Protocol) bool

func (p Predicate) And(other Predicate) Predicate {
	if other == nil {
		return p
	}
	return func(protocol Protocol) bool {
		return p(protocol) && other(protocol)
	}
}

func (p Predicate) Or(other Predicate) Predicate {
	if other == nil {
		return p
	}
	return func(protocol Protocol) bool {
		return p(protocol) || other(protocol)
	}
}

type Registry interface {
	RegisterProtocol(Protocol) error

	GetProtocol(id string) (Protocol, bool)

	DeleteProtocol(id string) bool

	FindProtocols(from token.Token, to token.Token, disabled set.Set[pm.ProtocolName], predicate Predicate) []Protocol
}

type Flags struct {
	Recievable         bool
	Sendable           bool
	Multiple           bool
	SupportExactOutput bool
	RequireExactInput  bool
}

type Protocol interface {
	ChainId() chain.ChainId

	Id() string

	Name() string

	Factory() Factory

	Flags() Flags

	Supports(token.Token) bool

	ComputeOutputs(from token.Token, to token.Token, inputs []*big.Int, blockNumber uint64) distribution.ComputationOutputs[Protocol]
}

type WrappingProtocol interface {
	Protocol

	Underlying() token.Token

	Wrapper() token.Token

	Rate() *big.Int
}

type ProtocolWithBackends interface {
	Backends() []Protocol
}

type ProtocolWithDelegates interface {
	Delegates() []Protocol
}

type BaseProtocol struct {
	factory Factory
	Address common.Address
	F       Flags
}

func (p *BaseProtocol) EnsureBaseProtocol(factory Factory, address common.Address) {
	p.factory = factory
	p.Address = address
}

func (p *BaseProtocol) ChainId() chain.ChainId {
	return p.factory.ChainId()
}

func (p *BaseProtocol) Id() string {
	return p.Address.Hex()
}

func (p *BaseProtocol) Name() string {
	return p.factory.ProtocolName()
}

func (p *BaseProtocol) Factory() Factory {
	return p.factory
}

func (p *BaseProtocol) Flags() Flags {
	return p.F
}
