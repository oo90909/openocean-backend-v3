package protocol

import (
	"fmt"
	"sync"

	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	pm "backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Context interface {
	state.BlockManager
	FactoryRegistry
	Registry

	RpcClient() *ethclient.Client

	ChainId() chain.ChainId

	Oracle() token.Oracle
}

var contextInstances = chain.NewChainInstances[*protocolContext](func(chainId chain.ChainId) (*protocolContext, error) {
	client := chainId.RpcClient()
	return &protocolContext{
		m:         state.NewDispatchBlockManager(client),
		c:         client,
		chainId:   chainId,
		factories: make(map[string]Factory),
	}, nil
})

func ContextOfChain(chainId chain.ChainId) Context {
	return contextInstances.InstanceOf(chainId)
}

type protocolContext struct {
	m         *state.DispatchBlockManager
	c         *ethclient.Client
	chainId   chain.ChainId
	oracle    token.Oracle
	factories map[string]Factory
	protocols sync.Map
}

func (ctx *protocolContext) LatestBlockNumber() uint64 {
	return ctx.m.LatestBlockNumber()
}

func (ctx *protocolContext) ActiveBlockHeader() *types.Header {
	return ctx.m.ActiveBlockHeader()
}

func (ctx *protocolContext) SubscribeToLogs(subscriber state.LogSubscriber, addresses []common.Address, blockNumber uint64) error {
	return ctx.m.SubscribeToLogs(subscriber, addresses, blockNumber)
}

func (ctx *protocolContext) GetSubscriber(address common.Address) state.LogSubscriber {
	return ctx.m.GetSubscriber(address)
}

func (ctx *protocolContext) RegisterFactory(f Factory) error {
	id := f.Id()
	if ctx.chainId != f.ChainId() {
		return fmt.Errorf("factory %s has different chainId", id)
	}
	if _, ok := ctx.factories[id]; ok {
		return fmt.Errorf("factory %s already registered", id)
	}
	ctx.factories[id] = f
	if cb, ok := f.(FactoryRegistryCallback); ok {
		cb.AfterRegistered(ctx)
	}
	// TODO wrapping/rfq
	return nil
}

func (ctx *protocolContext) GetFactory(id string) (f Factory, ok bool) {
	f, ok = ctx.factories[id]
	return
}

func (ctx *protocolContext) RegisterProtocol(p Protocol) error {
	if dp, ok := p.(DelegateProtocol); ok {
		for _, d := range dp.Delegates() {
			if ctx.registerProtocol(d) {
				if bp, ok := d.(ProtocolWithBackends); ok {
					for _, b := range bp.Backends() {
						ctx.registerProtocol(b)
					}
				}
			}
		}
	} else if ctx.registerProtocol(p) {
		if bp, ok := p.(ProtocolWithBackends); ok {
			for _, b := range bp.Backends() {
				ctx.registerProtocol(b)
			}
		}
	}

	return nil
}

func (ctx *protocolContext) registerProtocol(p Protocol) bool {
	id := p.Id()
	if exist, ok := ctx.protocols.Load(id); ok {
		if exist != p {
			ctx.DeleteProtocol(id)
			ctx.protocols.Store(id, p)
			return true
		}
		return false
	} else {
		ctx.protocols.Store(id, p)
		return true
	}
}

func (ctx *protocolContext) GetProtocol(id string) (Protocol, bool) {
	value, ok := ctx.protocols.Load(id)
	return value.(Protocol), ok
}

func (ctx *protocolContext) DeleteProtocol(id string) bool {
	// TODO remove from subscription?
	_, ok := ctx.protocols.LoadAndDelete(id)
	return ok
}

func (ctx *protocolContext) FindProtocols(from token.Token, to token.Token, disabled set.Set[pm.ProtocolName], predicate Predicate) []Protocol {
	factories := make([]Factory, 0)
	for _, f := range ctx.factories {
		if !disabled.Has(pm.ProtocolName(f.ProtocolName())) {
			factories = append(factories, f)
		}
	}
	// TODO wrapNative?

	found := make([]Protocol, 0)
	for _, f := range factories {
		protocols := f.GetProtocols(from, to)
		if len(protocols) > 0 {
			for _, p := range protocols {
				if predicate == nil || predicate(p) {
					ctx.RegisterProtocol(p)
					found = append(found, p)
				}
			}
		}
	}
	return found
}

func (ctx *protocolContext) RpcClient() *ethclient.Client {
	return ctx.c
}

func (ctx *protocolContext) ChainId() chain.ChainId {
	return ctx.chainId
}

func (ctx *protocolContext) Oracle() token.Oracle {
	return ctx.oracle
}
