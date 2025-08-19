package protocol

import (
	"fmt"
	"sync"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rs/zerolog"
)

type FactoryRegistry interface {
	RegisterFactory(Factory) error

	MustRegisterFactory(Factory)

	GetFactory(id string) (Factory, bool)

	UnderlyingOf(wrapper token.Token) token.Token
}

type FactoryRegistryCallback interface {
	AfterRegistered(FactoryRegistry)
}

type FactoryFlags struct {
	Wrapping bool
	Rfq      bool
	// Multiple bool // if this protocol can participate in the same route multiple times even involved tokens overlap
}

type Factory interface {
	Context() Context

	ChainId() chain.ChainId

	Id() string

	ProtocolName() string

	GetProtocols(from token.Token, to token.Token) []Protocol

	Flags() *FactoryFlags
}

type WrappingFactory interface {
	Factory

	UnderlyingOf(wrapper token.Token) token.Token
}

type BaseFactory struct {
	ctx  Context
	name name.ProtocolName
	id   string

	Address common.Address
	Flgs    FactoryFlags
	Logger  zerolog.Logger
}

func (f *BaseFactory) EnsureBaseFactory(ctx Context, address common.Address, name name.ProtocolName) {
	f.EnsureBaseFactoryWithId(ctx, address, name, address.Hex())
}

func (f *BaseFactory) EnsureBaseFactoryWithId(ctx Context, address common.Address, name name.ProtocolName, id string) {
	f.ctx = ctx
	f.name = name
	f.id = id
	f.Address = address
	f.Logger = ctx.ChainId().Logger().With().Str("factory", f.ProtocolName()).Str("id", f.Id()).Logger()
}

func (f *BaseFactory) Context() Context {
	return f.ctx
}

func (f *BaseFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *BaseFactory) Id() string {
	return f.id
}

func (f *BaseFactory) ProtocolName() string {
	return string(f.name)
}

func (f *BaseFactory) Flags() *FactoryFlags {
	return &f.Flgs
}

func (f *BaseFactory) String() string {
	return fmt.Sprintf("%s factory %s on chain %d", f.ProtocolName(), f.Id(), f.ChainId())
}

func (f *BaseFactory) Scale() *scale {
	return scaleOfChain(f.ChainId())
}

type BaseWrappingFactory struct {
	Flgs      FactoryFlags
	Wrappings sync.Map
	Logger    zerolog.Logger
}

func (f *BaseWrappingFactory) Flags() *FactoryFlags {
	return &f.Flgs
}

func (f *BaseWrappingFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if v, ok := f.Wrappings.Load(wrapper.Address()); ok {
		return v.(token.Token)
	}
	return nil
}

type FactoryWithBackends interface {
	Backends() []Factory
}

type CallableFactory interface {
	Factory

	GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall

	AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []Protocol
}

type Reducer interface {
	Reduce([]Protocol) []Protocol
}
