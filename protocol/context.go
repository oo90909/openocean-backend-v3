package protocol

import (
	"fmt"
	"math"
	"sync"
	"time"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/token/graph"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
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

var contextInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*protocolContext, error) {
	ws := chainId.WsClient()
	c := chainId.RpcClient()
	m := multicall.MulticallOfChain(chainId)
	oracle := token.CachedOracle(token.OracleOfChain(chainId))
	bm := state.NewShardingBlockManager(state.ShardingBlockManangerConfig{
		ChainId:         chainId,
		Ws:              ws,
		C:               c,
		PollingInterval: chainId.PollingInterval(),
		PollingHeaders:  chainId.PollingHeaders(),
	})
	ctx := &protocolContext{
		bm:                bm,
		c:                 c,
		m:                 m,
		oracle:            oracle,
		chainId:           chainId,
		factories:         make(map[string]Factory),
		wrappingFactories: make([]WrappingFactory, 0),
		callablesChan:     make(chan *callablesTask, 64),
		awaresChan:        make(chan []state.MulticallStateAware, 1024),
		logger:            chainId.Logger().With().Str("scope", "context").Logger(),
	}
	go ctx.handleCallables()
	if config.Master() {
		go ctx.handleAwares()
		go ctx.bm.Subscribe()
	} else {
		state.RedisCacheOfChain(ctx.chainId).SubscribeProtocolStates(func(id, value string) {
			ctx.logger.Trace().Str("id", id).Str("value", value).Msg("received protocol state message")
			if p, ok := ctx.GetProtocol(id); ok {
				if aware, ok := p.(state.ListenableRedisStateAware); ok {
					// TODO check race condition
					aware.OnChannelPayload("", value, redisStateUnmarshaler(aware.UnmarshalStateInRedis))
				}
			}
		})
	}
	token.RegisterHook(chainId, graph.GraphIdHook)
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
	callablesChan     chan *callablesTask
	awaresChan        chan []state.MulticallStateAware
	logger            zerolog.Logger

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
						ctx.RegisterProtocol(b)
					}
				}
			}
		}
	} else if ctx.registerProtocol(p) {
		if bp, ok := p.(ProtocolWithBackends); ok {
			for _, b := range bp.Backends() {
				ctx.RegisterProtocol(b)
			}
		}
	}
	return nil
}

func (ctx *protocolContext) registerProtocol(p Protocol) bool {
	id := p.Id()
	if _, loaded := ctx.protocols.LoadOrStore(id, p); loaded {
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

func (ctx *protocolContext) FindProtocols(from token.Token, to token.Token, disabled set.Set[name.ProtocolName], predicate Predicate) []Protocol {
	found := make([]Protocol, 0, 16)
	callables := make([]CallableFactory, 0, 16)

	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	// for _, f := range ctx.factories {
	// 	if disabled == nil || !disabled.Has(name.ProtocolName(f.ProtocolName())) {
	// 		protocols := f.GetProtocols(from, to)
	// 		for _, p := range protocols {
	// 			ctx.RegisterProtocol(p)
	// 			if predicate == nil || predicate(p) {
	// 				found = append(found, p)
	// 			}
	// 		}
	// 		if cf, ok := f.(CallableFactory); ok && ctx.mutex.TryLock(fmt.Sprint(token0.Address().Hex(), token1.Address().Hex(), cf.Id())) {
	// 			callables = append(callables, cf)
	// 		}
	// 	}
	// }

	ch := make(chan chan Protocol, len(ctx.factories))
	go func() {
		defer close(ch)

		for _, f := range ctx.factories {
			if disabled == nil || !disabled.Has(name.ProtocolName(f.ProtocolName())) {
				pc := make(chan Protocol, 8)
				go func() {
					defer close(pc)

					protocols := f.GetProtocols(from, to)
					// if r, ok := f.(Reducer); ok {
					// 	protocols = r.Reduce(protocols)
					// }
					for _, p := range protocols {
						ctx.RegisterProtocol(p)
						if predicate == nil || predicate(p) {
							pc <- p
						}
					}
				}()
				if cf, ok := f.(CallableFactory); ok && ctx.mutex.TryLock(fmt.Sprint(token0.Hex(), token1.Hex(), cf.Id())) {
					callables = append(callables, cf)
				}
				ch <- pc
			}
		}
	}()
	for pc := range ch {
		for p := range pc {
			found = append(found, p)
		}
	}

	if len(callables) > 0 {
		go func() {
			ctx.callablesChan <- &callablesTask{from, to, callables}
		}()
	} else {
		for _, cf := range callables {
			ctx.mutex.Unlock(fmt.Sprint(token0.Hex(), token1.Hex(), cf.Id()))
		}
	}

	return found
}

type callablesTask struct {
	from      token.Token
	to        token.Token
	callables []CallableFactory
}

const (
	callableTasksThreshold = 20
	callableTasksDuration  = 5 * time.Second
)

func (ctx *protocolContext) handleCallables() {
	tasks := make([]*callablesTask, 0, callableTasksThreshold*6/5)
	t := time.NewTimer(callableTasksDuration)
	h := func(stop bool) {
		ids := make([]string, 0)
		defer func() {
			if r := recover(); r != nil {
				ctx.logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			}
			for _, id := range ids {
				ctx.mutex.Unlock(id)
			}
			tasks = make([]*callablesTask, 0, callableTasksThreshold*6/5)
			if stop && !t.Stop() {
				<-t.C
			}
			t.Reset(callableTasksDuration)
		}()

		fetches := make([]*protocolFetch, 0)
		for _, task := range tasks {
			token0, token1 := task.from, task.to
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			for _, callable := range task.callables {
				ids = append(ids, fmt.Sprint(token0.Hex(), token1.Hex(), callable.Id()))
				fetches = append(fetches, &protocolFetch{from: task.from, to: task.to, callable: callable})
			}
		}
		fetcher := &MulticallProtocolFetcher{m: ctx.m, fetches: fetches}
		protocols := fetcher.Fetch()
		for _, p := range protocols {
			ctx.RegisterProtocol(p)
		}
	}

	for {
		select {
		case task := <-ctx.callablesChan:
			tasks = append(tasks, task)
			if len(tasks) >= callableTasksThreshold {
				h(true)
			}
		case <-t.C:
			if len(tasks) > 0 {
				h(false)
			} else {
				t.Reset(callableTasksDuration)
			}
		}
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

	if config.Master() && len(awares) > 0 {
		eagerAwares := make([]state.MulticallStateAware, 0, len(awares)-cached.Size())
		lazyAwares := make([]state.MulticallStateAware, 0, cached.Size())
		for _, aware := range awares {
			if cached.Has(aware.(Protocol).Id()) || config.Syncer() {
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
		if ctx.chainId.LayerOneBlockNumber() {
			fetcher := state.NewMulticallStateFetcherWithBlock(ctx.m, math.MaxUint64, eagerAwares...)
			fetcher.FetchSlice(50)
		} else {
			fetcher := state.NewMulticallStateFetcher(ctx.m, eagerAwares...)
			fetcher.FetchSlice(50)
		}

		go func() {
			ctx.awaresChan <- lazyAwares
		}()
	} else {
		for _, aware := range awares {
			ctx.mutex.Unlock(aware.(Protocol).Id())
		}
	}
}

const (
	awaresThreshold = 200
	awaresDuration  = 500 * time.Millisecond
)

func (ctx *protocolContext) handleAwares() {
	awares := make([]state.MulticallStateAware, 0, awaresThreshold*6/5) // expand 20%
	t := time.NewTimer(awaresDuration)
	h := func(awares []state.MulticallStateAware) {
		defer func() {
			if r := recover(); r != nil {
				ctx.logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			}
			for _, aware := range awares {
				ctx.mutex.Unlock(aware.(Protocol).Id())
			}
			awares = make([]state.MulticallStateAware, 0, awaresThreshold*6/5)
		}()

		if conf, _ := config.Chain(ctx.chainId.Name()); conf.Debug {
			counter := make(map[string]int)
			var name string
			var most int
			for _, a := range awares {
				if p, ok := a.(Protocol); ok {
					counter[p.Name()] = counter[p.Name()] + 1
					count := counter[p.Name()]
					if count > most {
						most = count
						name = p.Name()
					}
				}
			}
			ctx.logger.Debug().Int("awares", len(awares)).Int("most", most).Str("factory", name).Msg("lazily update states")
		} else {
			ctx.logger.Debug().Int("awares", len(awares)).Msg("lazily update states")
		}

		ctx.preflight(awares)
		if ctx.chainId.LayerOneBlockNumber() {
			fetcher := state.NewMulticallStateFetcherWithBlock(ctx.m, math.MaxUint64, awares...)
			fetcher.FetchSlice(50)
		} else {
			fetcher := state.NewMulticallStateFetcher(ctx.m, awares...)
			fetcher.FetchSlice(50)
		}
	}

	for {
		select {
		case value := <-ctx.awaresChan:
			awares = append(awares, value...)
		case <-t.C:
			if len(awares) > 0 {
				go h(awares)
				awares = make([]state.MulticallStateAware, 0, awaresThreshold*6/5)
			}
			t.Reset(awaresDuration)
		}
	}
}

func (ctx *protocolContext) fetchStateInRedis(awares []state.RedisStateAware, cached set.Set[string]) set.Set[string] {
	if len(awares) > 0 {
		ids := make([]string, len(awares))
		for i, aware := range awares {
			ids[i] = aware.(Protocol).Id()
		}
		values, _ := state.RedisCacheOfChain(ctx.chainId).GetProtocolStates(ids...)
		for i, value := range values {
			s, ok := value.(string)
			if !ok || s == "" {
				awares[i].InitializeState(nil, ctx.LatestBlockNumber()) // fallback logic in the ctx.registerProtocol()
			} else {
				if state, blockNumber, err := awares[i].UnmarshalStateInRedis(s); err == nil {
					awares[i].InitializeState(state, blockNumber)
					cached.Add(ids[i])
				} else {
					ctx.logger.Error().Str("field", ids[i]).Str("value", s).Err(err).Msg("failed to unmarshall state in redis")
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
