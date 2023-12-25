package protocol

import (
	"fmt"
	"sync"

	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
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
		callablesChan:     make(chan callablesTask, 4),
		awaresChan:        make(chan []state.MulticallStateAware, 4),
	}
	go ctx.handleCallables()
	go ctx.handleAwares()
	go ctx.bm.Subscribe()
	return ctx, nil
})

func ContextOfChain(chainId chain.ChainId) Context {
	return contextInstances.InstanceOf(chainId)
}

type protocolContext struct {
	bm                *state.ShardingBlockManager
	c                 *ethclient.Client
	m                 *multicall.Multicall
	oracle            token.Oracle
	chainId           chain.ChainId
	factories         map[string]Factory
	wrappingFactories []WrappingFactory
	callablesChan     chan callablesTask
	awaresChan        chan []state.MulticallStateAware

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
	if _, ok := ctx.factories[id]; ok {
		return fmt.Errorf("factory %s on chain %d already registered", id, ctx.chainId)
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
	if _, loaded := ctx.protocols.LoadOrStore(id, p); loaded {
		// TODO replace exist protocol?
		// if exist != p {
		// 	return ctx.protocols.CompareAndSwap(id, exist, p)
		// }
		return false
	} else {
		if _, ok := p.(state.RedisStateAware); !ok {
			if aware, ok := p.(state.StateAware); ok {
				aware.InitializeState(nil, ctx.LatestBlockNumber())
			}
		}
		return true
	}
}

func (ctx *protocolContext) GetProtocol(id string) (Protocol, bool) {
	if value, ok := ctx.protocols.Load(id); ok {
		return value.(Protocol), true
	}
	return nil, false
}

func (ctx *protocolContext) DeleteProtocol(id string) bool {
	// TODO remove from subscription?
	_, ok := ctx.protocols.LoadAndDelete(id)
	return ok
}

func (ctx *protocolContext) FindProtocols(from token.Token, to token.Token, disabled set.Set[pm.ProtocolName], predicate Predicate) []Protocol {
	found := make([]Protocol, 0, 16)
	callables := make([]CallableFactory, 0, 16)

	for _, f := range ctx.factories {
		if disabled == nil || !disabled.Has(pm.ProtocolName(f.ProtocolName())) {
			protocols := f.GetProtocols(from, to)
			for _, p := range protocols {
				if predicate == nil || predicate(p) {
					found = append(found, p)
					ctx.RegisterProtocol(p)
				}
			}

			if cf, ok := f.(CallableFactory); ok && ctx.mutex.TryLock(fmt.Sprint(from.Address(), to.Address(), cf.Id())) {
				callables = append(callables, cf)
			}
		}
	}

	if len(callables) > 0 {
		go func() {
			ctx.callablesChan <- callablesTask{from, to, callables, predicate}
		}()
	}

	return found
}

type callablesTask struct {
	from      token.Token
	to        token.Token
	callables []CallableFactory
	predicate Predicate
}

func (ctx *protocolContext) handleCallables() {
	for task := range ctx.callablesChan {
		func() {
			from, to, callables, predicate := task.from, task.to, task.callables, task.predicate
			// wrap in a anonymous function so the defer logic will always be called
			defer func() {
				recover() // TODO logging the panic reason?
				for _, cf := range callables {
					ctx.mutex.Unlock(fmt.Sprint(from.Address(), to.Address(), cf.Id()))
				}
			}()

			fetcher := &MulticallProtocolFetcher{m: ctx.m, from: from, to: to, callables: callables}
			protocols := fetcher.Fetch()
			for _, p := range protocols {
				if predicate == nil || predicate(p) {
					ctx.RegisterProtocol(p)
				}
			}
		}()
	}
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
	awares := make([]state.MulticallStateAware, 0, len(protocols))
	redisAwares := make([]state.RedisStateAware, 0, len(protocols))
	cached := set.NewMapSet[string]()
	for _, p := range protocols {
		if aware, ok := p.(state.MulticallStateAware); ok && ctx.mutex.TryLock(p.Id()) {
			awares = append(awares, aware)
			if aware, ok := p.(state.RedisStateAware); ok {
				if aware.Uninitialized() {
					redisAwares = append(redisAwares, aware)
				} else {
					cached.Add(p.Id())
				}
			}
		}
	}
	cached = ctx.fetchStateInRedis(redisAwares, cached)

	if len(awares) > 0 {
		eagerAwares := make([]state.MulticallStateAware, 0, len(awares)-cached.Size())
		lazyAwares := make([]state.MulticallStateAware, 0, cached.Size())
		for _, aware := range awares {
			if cached.Has(aware.(Protocol).Id()) {
				lazyAwares = append(lazyAwares, aware)
			} else {
				eagerAwares = append(eagerAwares, aware)
			}
		}

		defer func() {
			for _, aware := range eagerAwares {
				ctx.mutex.Unlock(aware.(Protocol).Id())
			}
		}()
		ctx.preflight(eagerAwares)
		fetcher := state.NewMulticallStateFetcher(ctx.m, eagerAwares...)
		fetcher.FetchSlice(50) // TODO fetch slice?

		go func() {
			ctx.awaresChan <- lazyAwares
		}()
	}
}

func (ctx *protocolContext) handleAwares() {
	for awares := range ctx.awaresChan {
		func() {
			defer func() {
				recover()
				for _, aware := range awares {
					ctx.mutex.Unlock(aware.(Protocol).Id())
				}
			}()
			ctx.preflight(awares)
			fetcher := state.NewMulticallStateFetcher(ctx.m, awares...)
			fetcher.FetchSlice(50) // TODO fetch slice?
		}()
	}
}

func (ctx *protocolContext) fetchStateInRedis(awares []state.RedisStateAware, cached set.Set[string]) set.Set[string] {
	if len(awares) > 0 {
		fields := make([]string, len(awares))
		for i, aware := range awares {
			fields[i] = aware.(Protocol).Id()
		}
		values, _ := rdb.GetMultiFromHash(fmt.Sprintf("protocol:%d:states", ctx.chainId), fields...)
		for i, value := range values {
			s, ok := value.(string)
			if !ok || s == "" {
				awares[i].InitializeState(nil, 0) // fallback logic in the ctx.registerProtocol()
			} else {
				state, blockNumber, err := awares[i].UnmarshalStateInRedis(s) // TODO logging error
				awares[i].InitializeState(state, blockNumber)
				if err == nil {
					cached.Add(fields[i])
				}
			}
		}
	}
	return cached
}

func (ctx *protocolContext) preflight(awares []state.MulticallStateAware) {
	preflights := make([]state.MulticallStatePreflight, 0)
	defer func() {
		for _, preflight := range preflights {
			ctx.mutex.Unlock(fmt.Sprint("preflight", preflight.(Protocol).Id()))
		}
	}()

	for _, aware := range awares {
		if preflight, ok := aware.(state.MulticallStatePreflight); ok && preflight.Preflight() && ctx.mutex.TryLock(fmt.Sprint("preflight", aware.(Protocol).Id())) {
			preflights = append(preflights, preflight)
		}
	}

	if len(preflights) > 0 {
		fetcher := state.NewMulticallPreflightFetcher(ctx.m, preflights...)
		fetcher.Fetch()
	}
}
