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

type Predicate func(Protocol[any]) bool

func (p Predicate) And(other Predicate) Predicate {
	if other == nil {
		return p
	}
	return func(protocol Protocol[any]) bool {
		return p(protocol) && other(protocol)
	}
}

func (p Predicate) Or(other Predicate) Predicate {
	if other == nil {
		return p
	}
	return func(protocol Protocol[any]) bool {
		return p(protocol) || other(protocol)
	}
}

type Registry interface {
	RegisterProtocol(Protocol[any]) error

	GetProtocol(id string) (Protocol[any], bool)

	DeleteProtocol(id string) bool

	FindProtocols(from token.Token, to token.Token, disabled set.Set[pm.ProtocolName], predicate Predicate) []Protocol[any]
}

type Flags struct {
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

	Factory() Factory[S]

	Flags() Flags

	Supports(token.Token) bool

	ComputeOutputs(from token.Token, to token.Token, inputs []*big.Int, blockNumber uint64) distribution.ComputationOutputs[any]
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

type BaseProtocol[S any] struct {
	F       Factory[S]
	Address common.Address
	Flgs    Flags
}

func (p *BaseProtocol[S]) ChainId() chain.ChainId {
	return p.F.ChainId()
}

func (p *BaseProtocol[S]) Id() string {
	return p.Address.Hex()
}

func (p *BaseProtocol[S]) Name() string {
	return p.F.ProtocolName()
}

func (p *BaseProtocol[S]) Factory() Factory[S] {
	return p.F
}

func (p *BaseProtocol[S]) Flags() Flags {
	return p.Flgs
}
