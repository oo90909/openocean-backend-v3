package protocol

import (
	"fmt"
	"sync"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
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

	UnderlyingOf(wrapper token.Token) token.Token
}

var contextInstances = chain.NewChainInstances[*protocolContext](func(chainId chain.ChainId) (*protocolContext, error) {
	client := chainId.RpcClient()
	return &protocolContext{
		m:                 state.NewDispatchBlockManager(client),
		c:                 client,
		mc:                multicall.MulticallOfChain(chainId),
		chainId:           chainId,
		factories:         make(map[string]Factory),
		wrappingFactories: make([]WrappingFactory, 0),
	}, nil
})

func ContextOfChain(chainId chain.ChainId) Context {
	return contextInstances.InstanceOf(chainId)
}

type protocolContext struct {
	m                 *state.DispatchBlockManager
	c                 *ethclient.Client
	mc                *multicall.Multicall
	chainId           chain.ChainId
	oracle            token.Oracle
	factories         map[string]Factory
	wrappingFactories []WrappingFactory

	protocols sync.Map
	// protocolMutex multicall.MulticallMutex
	callableMutex multicall.MulticallMutex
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
	// TODO rfq
	if wf, ok := f.(WrappingFactory); ok {
		ctx.wrappingFactories = append(ctx.wrappingFactories, wf)
	}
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
	found := make([]Protocol, 0)
	callables := make([]CallableFactory, 0)

	for _, f := range ctx.factories {
		if disabled == nil || !disabled.Has(pm.ProtocolName(f.ProtocolName())) {
			protocols := f.GetProtocols(from, to)
			if len(protocols) > 0 {
				for _, p := range protocols {
					if predicate == nil || predicate(p) {
						found = append(found, p)
						ctx.RegisterProtocol(p)
					}
				}
			}

			if cf, ok := f.(CallableFactory); ok && ctx.callableMutex.TryLock(cf.Id()) {
				callables = append(callables, cf)
			}
		}
	}

	if len(callables) > 0 {
		defer func() {
			for _, cf := range callables {
				ctx.callableMutex.Unlock(cf.Id())
			}
		}()

		fetcher := &MulticallProtocolFetcher{m: ctx.mc, from: from, to: to, callables: callables}
		protocols := fetcher.Fetch()
		if len(protocols) > 0 {
			found = append(found, protocols...)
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

func (ctx *protocolContext) UnderlyingOf(wrapper token.Token) token.Token {
	for _, wf := range ctx.wrappingFactories {
		if underlying := wf.UnderlyingOf(wrapper); underlying != nil {
			return underlying
		}
	}
	return nil
}
