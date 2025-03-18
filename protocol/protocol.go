package protocol

import (
	"fmt"

	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	pm "backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rs/zerolog"
)

type Predicate func(Protocol) bool

func (p Predicate) And(other Predicate) Predicate {
	if other == nil {
		return p
	}
	return func(protocol Protocol) bool {
		return other(protocol) && p(protocol)
	}
}

func (p Predicate) Or(other Predicate) Predicate {
	if other == nil {
		return p
	}
	return func(protocol Protocol) bool {
		return other(protocol) || p(protocol)
	}
}

type Registry interface {
	RegisterProtocol(Protocol) error

	GetProtocol(id string) (Protocol, bool)

	DeleteProtocol(id string) bool

	FindProtocols(from token.Token, to token.Token, disabled set.Set[pm.ProtocolName], predicate Predicate) []Protocol
}

type Flags struct {
	Recievable         bool // if this protocol can swap after direct transfer in instead of specify input amount
	Sendable           bool // if this protocol can specify token receiver when swapping
	SupportExactOutput bool
	RequireExactInput  bool
	Exclusive          bool
	Slipless           bool // if this protocol has no slippage
}

type Protocol interface {
	ChainId() chain.ChainId

	Address() common.Address

	Id() string

	Name() string

	Factory() Factory

	Flags() *Flags

	Exclusive() bool

	Supports(token.Token) bool

	Compute(from token.Token, to token.Token, blockNumber uint64, args ComputeArguments) distribution.Compute

	BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args SwapArguments)
}

type WrappingProtocol interface {
	Protocol

	Underlying() token.Token

	Wrapper() token.Token
}

type ProtocolWithBackends interface {
	Backends() []Protocol
}

type DelegateProtocol interface {
	Protocol

	Delegates() []Protocol
}

type Identifiable interface {
	Identifier() string
}

type FeeProtocol interface {
	Protocol

	ProtocolFee(from, to token.Token) float64
}

type BaseProtocol struct {
	factory Factory
	address common.Address
	id      string

	Flgs   Flags
	Logger zerolog.Logger
}

func (p *BaseProtocol) EnsureBaseProtocol(factory Factory, address common.Address) {
	p.EnsureBaseProtocolWithId(factory, address, address.Hex())
}

func (p *BaseProtocol) EnsureBaseProtocolWithId(factory Factory, address common.Address, id string) {
	p.factory = factory
	p.address = address
	p.id = id
	p.Logger = factory.ChainId().Logger().With().Str("protocol", p.Name()).Str("id", id).Logger()
}

func (p *BaseProtocol) ChainId() chain.ChainId {
	return p.factory.ChainId()
}

func (p *BaseProtocol) Address() common.Address {
	return p.address
}

func (p *BaseProtocol) Id() string {
	return p.id
}

func (p *BaseProtocol) Name() string {
	return p.factory.ProtocolName()
}

func (p *BaseProtocol) Factory() Factory {
	return p.factory
}

func (p *BaseProtocol) Flags() *Flags {
	return &p.Flgs
}

func (p *BaseProtocol) Exclusive() bool {
	return p.Flgs.Exclusive
}

func (p *BaseProtocol) String() string {
	return fmt.Sprintf("%s protocol %s on chain %d", p.Name(), p.Id(), p.ChainId())
}

func (p *BaseProtocol) Receiver(b *trade.CallsBuilder, args SwapArguments) (receiver common.Address) {
	if !p.Flgs.Sendable {
		panic("protocol must be sendable")
	}
	receiver = b.Request.Caller

	singleRoute, _ := b.SingleAndDirectRoute()
	sendable := args.EverySiblings(func(p Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}
	return
}

func RealProtocols(p Protocol) []Protocol {
	protocols := make([]Protocol, 0, 1)
	if dp, ok := p.(DelegateProtocol); ok {
		for _, d := range dp.Delegates() {
			protocols = append(protocols, d)
			if bp, ok := d.(ProtocolWithBackends); ok {
				protocols = append(protocols, bp.Backends()...)
			}
		}
	} else {
		protocols = append(protocols, p)
		if bp, ok := p.(ProtocolWithBackends); ok {
			protocols = append(protocols, bp.Backends()...)
		}
	}
	return protocols
}
