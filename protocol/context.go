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

	ChainId() chain.ChainId

	BlockManger() state.BlockManager

	RpcClient() *ethclient.Client

	Oracle() token.Oracle

	UpdateStates(protocols ...Protocol)
}

var contextInstances = chain.NewChainInstances[*protocolContext](func(chainId chain.ChainId) (*protocolContext, error) {
	ws := chainId.WsClient()
	c := chainId.RpcClient()
	m := multicall.MulticallOfChain(chainId)
	oracle := token.NewCachedOracle(token.NewOffchainOracle(chainId, m)) // TODO do not hold oracle?
	ctx := &protocolContext{
		bm:                state.NewShardingBlockManager(ws, c),
		c:                 c,
		m:                 m,
		oracle:            oracle,
		chainId:           chainId,
		factories:         make(map[string]Factory),
		wrappingFactories: make([]WrappingFactory, 0),
	}
	// return ctx, ctx.bm.Subscribe()
	return ctx, nil
})

func ContextOfChain(chainId chain.ChainId) Context {
	return contextInstances.InstanceOf(chainId)
}

type protocolContext struct {
	bm                state.BlockManager
	c                 *ethclient.Client
	m                 *multicall.Multicall
	oracle            token.Oracle
	chainId           chain.ChainId
	factories         map[string]Factory
	wrappingFactories []WrappingFactory

	protocols sync.Map
	mutex     multicall.MulticallMutex
}

func (ctx *protocolContext) LatestBlockNumber() uint64 {
	return ctx.bm.LatestBlockNumber()
}

func (ctx *protocolContext) ActiveBlockHeader() *types.Header {
	return ctx.bm.ActiveBlockHeader()
}

func (ctx *protocolContext) SubscribeToLogs(subscriber state.LogSubscriber, addresses []common.Address, blockNumber uint64) error {
	return ctx.bm.SubscribeToLogs(subscriber, addresses, blockNumber)
}

func (ctx *protocolContext) GetSubscriber(address common.Address) state.LogSubscriber {
	return ctx.bm.GetSubscriber(address)
}

func (ctx *protocolContext) GetSubscriberFunc(address common.Address, shardingFunc state.ShardingFunc) state.LogSubscriber {
	return ctx.bm.GetSubscriberFunc(address, shardingFunc)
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

func (ctx *protocolContext) MustRegisterFactory(f Factory) {
	if err := ctx.RegisterFactory(f); err != nil {
		panic(err)
	}
}

func (ctx *protocolContext) GetFactory(id string) (f Factory, ok bool) {
	f, ok = ctx.factories[id]
	return
}

func (ctx *protocolContext) UnderlyingOf(wrapper token.Token) token.Token {
	for _, wf := range ctx.wrappingFactories {
		if underlying := wf.UnderlyingOf(wrapper); underlying != nil {
			return underlying
		}
	}
	return nil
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
	if exist, loaded := ctx.protocols.LoadOrStore(id, p); loaded {
		if exist != p {
			// TODO remove from subscription
			return ctx.protocols.CompareAndSwap(id, exist, p)
		}
		return false
	} else {
		if aware, ok := p.(state.StateAware); ok {
			aware.InitializeState(nil, ctx.LatestBlockNumber())
		}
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
	defer func() {
		for _, cf := range callables {
			ctx.mutex.Unlock(fmt.Sprint(cf.Id(), from.Address(), to.Address()))
		}
	}()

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

			if cf, ok := f.(CallableFactory); ok && ctx.mutex.TryLock(fmt.Sprint(cf.Id(), from.Address(), to.Address())) {
				callables = append(callables, cf)
			}
		}
	}

	if len(callables) > 0 {
		fetcher := &MulticallProtocolFetcher{m: ctx.m, from: from, to: to, callables: callables}
		protocols := fetcher.Fetch()
		if len(protocols) > 0 {
			found = append(found, protocols...)
		}
	}

	return found
}

func (ctx *protocolContext) ChainId() chain.ChainId {
	return ctx.chainId
}

func (ctx *protocolContext) BlockManger() state.BlockManager {
	return ctx.bm
}

func (ctx *protocolContext) RpcClient() *ethclient.Client {
	return ctx.c
}

func (ctx *protocolContext) Oracle() token.Oracle {
	return ctx.oracle
}

func (ctx *protocolContext) UpdateStates(protocols ...Protocol) {
	ctx.preflight(protocols)

	awares := make([]state.MulticallStateAware, 0, len(protocols))
	defer func() {
		for _, aware := range awares {
			ctx.mutex.Unlock(aware.(Protocol).Id())
		}
	}()

	for _, p := range protocols {
		if aware, ok := p.(state.MulticallStateAware); ok && ctx.mutex.TryLock(p.Id()) {
			awares = append(awares, aware)
		}
	}

	if len(awares) > 0 {
		fetcher := state.NewMulticallStateFetcher(ctx.m, awares...)
		fetcher.Fetch() // TODO fetch slice?
	}
}

func (ctx *protocolContext) preflight(protocols []Protocol) {
	preflights := make([]state.MulticallStatePreflight, 0)
	defer func() {
		for _, preflight := range preflights {
			ctx.mutex.Unlock(fmt.Sprint("preflight", preflight.(Protocol).Id()))
		}
	}()

	for _, p := range protocols {
		if preflight, ok := p.(state.MulticallStatePreflight); ok && preflight.Preflight() && ctx.mutex.TryLock(fmt.Sprint("preflight", p.Id())) {
			preflights = append(preflights, preflight)
		}
	}

	if len(preflights) > 0 {
		fetcher := state.NewMulticallPreflightFetcher(ctx.m, preflights...)
		fetcher.Fetch()
	}
}
