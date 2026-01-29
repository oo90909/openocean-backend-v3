package uniswap

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	ke "backend.v3/protocol/kyber/entities"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/hooks"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

var UniversalRouterAbi = abis.Get(uniswap.UniversalRouterABI)

type V4PoolQuery func(c *graphql.Client, bn uint64, skip int) ([]V4GraphPool, error)

var defaultV4PoolQuery V4PoolQuery = func(c *graphql.Client, bn uint64, skip int) ([]V4GraphPool, error) {
	var q struct {
		Pools []V4GraphPool `graphql:"pools(first: 1000, skip: $skip, orderBy: createdAtBlockNumber, orderDirection: asc, where: {createdAtBlockNumber_gt: $bn})"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip), "bn": strconv.Itoa(int(bn))})
	if err != nil {
		return nil, err
	}
	return q.Pools, nil
}

type V4TickQuery func(c *graphql.Client, skip int, poolIds ...string) ([]V4GraphTick, error)

var defaultV4TickQuery V4TickQuery = func(c *graphql.Client, skip int, poolIds ...string) ([]V4GraphTick, error) {
	var q struct {
		Ticks []V4GraphTick `graphql:"ticks(first: 1000, skip: $skip, orderBy: poolAddress, orderDirection: asc, where: {poolAddress_in: $poolIds})"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip), "poolIds": poolIds})
	if err != nil {
		return nil, err
	}
	return q.Ticks, nil
}

func DefaultV4PoolQueryWithHooks(hooks common.Address) V4PoolQuery {
	return func(c *graphql.Client, bn uint64, skip int) ([]V4GraphPool, error) {
		var q struct {
			Pools []V4GraphPool `graphql:"pools(first: 1000, skip: $skip, orderBy: createdAtBlockNumber, orderDirection: asc, where: {createdAtBlockNumber_gt: $bn, hooks: $hooks})"`
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip), "bn": strconv.Itoa(int(bn)), "hooks": strings.ToLower(hooks.Hex())})
		if err != nil {
			return nil, err
		}
		return q.Pools, nil
	}
}

type UniswapV4ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.BlockState]

	state        common.Address
	router       common.Address
	client       *graphql.Client
	query        V4PoolQuery
	lens         common.Address
	hooksBuilder hooks.UniswapV4HookBuilder

	nils          set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, []protocol.Protocol]
	protocolsById sync.Map
	protocolsChan chan *uniswapV4Protocol
}

func NewUniswapV4ProtocolFactory(
	ctx protocol.Context,
	name name.ProtocolName,
	manager, state, router common.Address,
	graphUrl string,
	query V4PoolQuery,
) protocol.Factory {
	return NewUniswapV4ProtocolFactoryWithHooksBuilder(ctx, name, manager, state, router, graphUrl, query, constants.ZeroAddress, nil)
}

func NewUniswapV4ProtocolFactoryWithLens(
	ctx protocol.Context,
	name name.ProtocolName,
	manager, state, router common.Address,
	graphUrl string,
	query V4PoolQuery,
	lens common.Address,
) protocol.Factory {
	return NewUniswapV4ProtocolFactoryWithHooksBuilder(ctx, name, manager, state, router, graphUrl, query, lens, nil)
}

func NewUniswapV4ProtocolFactoryWithHooksBuilder(
	ctx protocol.Context,
	name name.ProtocolName,
	manager, state, router common.Address,
	graphUrl string,
	query V4PoolQuery,
	lens common.Address,
	hooksBuilder hooks.UniswapV4HookBuilder,
) protocol.Factory {
	if query == nil {
		query = defaultV4PoolQuery
	}
	f := &UniswapV4ProtocolFactory{
		state:         state,
		router:        router,
		client:        graphql.NewClient(graphUrl, nil),
		query:         query,
		lens:          lens,
		hooksBuilder:  hooksBuilder,
		nils:          set.NewSyncMapSet[string](),
		protocolsChan: make(chan *uniswapV4Protocol),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{manager}, f.processLog)
	if hooksBuilder != nil {
		f.EnsureBaseFactoryWithId(ctx, manager, name, fmt.Sprintf("%s-%s", manager, hooksBuilder.Hooks()))
	} else {
		f.EnsureBaseFactory(ctx, manager, name)
	}
	f.Abi = abis.Get(uniswap.UniswapV4PoolManagerABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocols)
	f.nils = f.Scale().NilSet(f, f.nils)
	f.BeforeInvalidate = func() bool {
		f.protocolsById.Range(func(_, value any) bool {
			value.(*uniswapV4Protocol).Invalidate()
			return true
		})
		return false
	}
	f.Scale().OnNotification(f, func(value string) {
		if v, loaded := f.createOrLoadProtocol(value); v != nil && !loaded {
			p := v.(*uniswapV4Protocol)
			pair := fmt.Sprintf("%s%s%s", uniswapV4Token(p.token0), constants.PairSep, uniswapV4Token(p.token1))
			f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					return nil, cache.ErrCanNotLoadValue // do not cache pair hasn't be accessed
				}
				return append(current, p), nil
			})
		}
	})
	return f
}

func (f *UniswapV4ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	if pf, ok := f.hooksBuilder.(protocol.Factory); ok {
		reg.RegisterFactory(pf)
	}
	if config.Master() {
		if f.lens == constants.ZeroAddress {
			go f.loadTicks()
		}
		if f.hooksBuilder == nil {
			go f.registerProtocols()
		}
	}
}

func (f *UniswapV4ProtocolFactory) loadTicks() {
	var pools sync.Map
	poolIds := make([]string, 0)
	d := 100 * time.Millisecond
	t := time.NewTimer(d)

	for {
		select {
		case p := <-f.protocolsChan:
			poolId := p.poolId.Hex()
			if _, loaded := pools.LoadOrStore(poolId, p); !loaded {
				poolIds = append(poolIds, poolId)
			}
		case <-t.C:
			if len(poolIds) > 0 {
				size := 15

				for i := 0; i < len(poolIds); i += size {
					go func(poolIds []string) (err error) {
						defer func() {
							if err != nil {
								f.Logger.Error().Int("pools", len(poolIds)).Err(err).Msg("failed to load ticks")
							}
							for _, poolId := range poolIds {
								if p, loaded := pools.LoadAndDelete(poolId); loaded && err != nil {
									p.(*uniswapV4Protocol).Invalidate() // TODO retry
								}
							}
						}()

						f.Logger.Debug().Int("pools", len(poolIds)).Msg("loading ticks")
						ticks := make(map[string]ke.Ticks)
						query := defaultV4TickQuery
						for skip := 0; ; skip += 1000 {
							var ts []V4GraphTick
							ts, err = query(f.client, skip, poolIds...)
							if err != nil {
								return
							}
							for i := range ts {
								poolId := string(ts[i].PoolAddress)
								ticks[poolId] = append(ticks[poolId], ts[i].Tick())
							}
							if len(ts) < 1000 {
								break
							}
						}
						for k, v := range ticks {
							slices.SortStableFunc(v, func(a, b ke.Tick) int { return a.Index.Cmp(b.Index) })
							if p, loaded := pools.Load(k); loaded {
								p.(*uniswapV4Protocol).setTicks(v)
							}
						}
						return
					}(poolIds[i:min(i+size, len(poolIds))])
				}

				poolIds = make([]string, 0)
			}
			t.Reset(d)
		}
	}
}

func (f *UniswapV4ProtocolFactory) registerProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerProtocols()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(10 * time.Minute)) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	key := fmt.Sprintf("uniswapV4:%d:graph", f.ChainId())
	state := f.StaleState()
	if state.BlockNumber == 0 {
		state = new(protocol.BlockState)
		if value, _ := rdb.GetFromHash(key, f.Address.Hex()); value != "" {
			if err = json.Unmarshal([]byte(value), state); err == nil {
				f.SetState(state, f.StateBlockNumber()) // set the cached indices
			}
		}
	}

	bn := state.BlockNumber
	for skip := 0; ; skip += 1000 {
		var ps []V4GraphPool
		ps, err = f.query(f.client, state.BlockNumber, skip)
		if err != nil {
			return
		}
		for i := range ps {
			if err = f.storeProtocol(common.HexToHash(string(ps[i].Id)), ps[i].PoolKey()); err != nil {
				return
			}
		}

		if len(ps) > 0 {
			last, _ := strconv.Atoi(string(ps[len(ps)-1].CreatedAtBlockNumber))
			bn = max(bn, uint64(last-1)) // -1 to avoid missing pools created in the same block
		}
		// save current block number eagerly
		s := &protocol.BlockState{BlockNumber: bn}
		if value, err := json.Marshal(s); err == nil {
			rdb.AddToHash(key, f.Address.Hex(), value)
		}

		if len(ps) < 1000 {
			break
		}
		time.Sleep(100 * time.Millisecond) // reduce rate limit errors
	}

	state = &protocol.BlockState{BlockNumber: bn}
	f.SetState(state, f.StateBlockNumber())
	if value, err := json.Marshal(state); err == nil {
		rdb.AddToHash(key, f.Address.Hex(), value)
	}
	return
}

func (f *UniswapV4ProtocolFactory) identifier(token0 common.Address, token1 common.Address) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Bytes(), token1.Bytes()).Hex()
}

func (f *UniswapV4ProtocolFactory) storeProtocol(poolId common.Hash, key uniswap.PoolKey) (err error) {
	s := storage.StorageOfChain(f.ChainId()).(storage.SyncStorage)
	identifier := f.identifier(key.Currency0, key.Currency1)
	id := strings.Join([]string{
		poolId.Hex(),
		key.Currency0.Hex(),
		key.Currency1.Hex(),
		key.Fee.String(),
		key.TickSpacing.String(),
		key.Hooks.Hex(),
	}, constants.PairSep)

	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Stringer("id", poolId).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		} else if pair := fmt.Sprintf("%s%s%s", key.Currency0, constants.PairSep, key.Currency1); f.protocols.Has(pair) {
			if p, loaded := f.createOrLoadProtocol(id); p != nil && !loaded {
				f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
					if len(current) == 0 {
						return nil, cache.ErrCanNotLoadValue // do not cache pair hasn't be accessed
					}
					return append(current, p), nil
				})
			}
			f.nils.Remove(pair)
			f.Scale().Notify(f, id)
		}
	}()

	err = s.PersistProtocolsSync(
		f.ProtocolName(),
		f.identifier(key.Currency0, key.Currency1),
		&storage.LoadedProtocols{Ids: []string{id}},
	)
	return
}

func (f *UniswapV4ProtocolFactory) createProtocol(poolId common.Hash, key uniswap.PoolKey, hook hooks.UniswapV4Hook) protocol.Protocol {
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.MustLocate(key.Currency0)
	token1, _ := tl.MustLocate(key.Currency1)

	p := &uniswapV4Protocol{
		poolId:      poolId,
		token0:      token0,
		token1:      token1,
		fee:         key.Fee,
		tickSpacing: key.TickSpacing,
		hooks:       key.Hooks,
		hook:        hook,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, p.processLog)
	p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s", f.ProtocolName(), poolId))
	p.SkipSubscribe() // logs will be handled in factory
	p.Flgs.Sendable = true
	p.Abi = abis.Get(uniswap.UniswapV4StateViewABI)
	p.LogSubscriberConfig.Serialized = true // hack do not remove
	p.EnsureBaseStatefulProtocol()
	after := p.AfterStateSet
	p.AfterStateSet = func(s *uniswapV4State, blockNumber uint64) {
		if s != nil && s.ticks != nil {
			p.ticks.Set(s.ticks)
		}
		after(s, blockNumber)
	}

	return p
}

func (f *UniswapV4ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) || token.NativeAndWrapper(from, to) {
		return nil
	}
	token0, token1 := uniswapV4Token(from), uniswapV4Token(to)
	if token1.Cmp(token0) < 0 {
		token0, token1 = token1, token0
	}

	pair := fmt.Sprintf("%s%s%s", token0, constants.PairSep, token1)
	if f.nils.Has(pair) {
		return nil
	}
	if ps, err := f.protocols.Get(pair); err == nil {
		return ps
	} else if err != cache.ErrCanNotLoadValue {
		f.Logger.Error().
			Stringer("token0", token0).
			Stringer("token1", token1).
			Err(err).
			Msg("failed to get protocol")
	}

	return nil
}

func (f *UniswapV4ProtocolFactory) Reduce(ps []protocol.Protocol) []protocol.Protocol {
	size := 4 // TODO fixed for now
	if len(ps) <= size {
		return ps
	}
	var results, extras []protocol.Protocol
	for _, v := range ps {
		p := v.(*uniswapV4Protocol)
		s := p.StaleState()
		if s == nil {
			extras = append(extras, v)
		} else {
			results = append(results, v)
		}
	}
	slices.SortStableFunc(results, func(a, b protocol.Protocol) int {
		return b.(*uniswapV4Protocol).StaleState().Liquidity.Cmp(a.(*uniswapV4Protocol).StaleState().Liquidity)
	})
	if len(results) > size {
		results = results[:size]
	}
	return append(results, extras...)
}

func (f *UniswapV4ProtocolFactory) getProtocols(pair string) ([]protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	token0 := common.HexToAddress(parts[0])
	token1 := common.HexToAddress(parts[1])

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 {
		f.nils.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	ps := make([]protocol.Protocol, 0, len(stored))
	for _, v := range stored {
		if p, loaded := f.createOrLoadProtocol(v.Id); p != nil && !loaded {
			ps = append(ps, p)
		}
	}
	return ps, nil
}

func (f *UniswapV4ProtocolFactory) createOrLoadProtocol(id string) (protocol.Protocol, bool) {
	parts := strings.Split(id, constants.PairSep)
	poolId := common.HexToHash(parts[0])
	var key uniswap.PoolKey
	key.Currency0 = common.HexToAddress(parts[1])
	key.Currency1 = common.HexToAddress(parts[2])
	key.Fee, _ = new(big.Int).SetString(parts[3], 0)
	key.TickSpacing, _ = new(big.Int).SetString(parts[4], 0)
	key.Hooks = common.HexToAddress(parts[5])

	if f.hooksBuilder != nil {
		if f.hooksBuilder.Hooks() == key.Hooks {
			hook := f.hooksBuilder.Build(f, poolId, key)
			if hook != nil {
				p, loaded := f.protocolsById.LoadOrStore(poolId, f.createProtocol(poolId, key, hook))
				return p.(protocol.Protocol), loaded
			}
		}
	} else if !HasSwapPermission(key.Hooks[:]) {
		p, loaded := f.protocolsById.LoadOrStore(poolId, f.createProtocol(poolId, key, nil))
		return p.(protocol.Protocol), loaded
	}
	f.Logger.Debug().Stringer("poolId", poolId).Stringer("hook", key.Hooks).Msg("unsupported hook")
	return nil, false
}

func (f *UniswapV4ProtocolFactory) processLog(s *protocol.BlockState, log *types.Log, header *types.Header) (*protocol.BlockState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["Initialize"].ID:
		event := new(uniswap.UniswapV4PoolManagerInitialize)
		if err := state.Unpack(event, "Initialize", f.Abi, log); err != nil {
			return nil, err
		}
		go f.storeProtocol(event.Id, uniswap.PoolKey{
			Currency0:   event.Currency0,
			Currency1:   event.Currency1,
			Fee:         event.Fee,
			TickSpacing: event.TickSpacing,
			Hooks:       event.Hooks,
		})

	case f.Abi.Events["ProtocolFeeUpdated"].ID, f.Abi.Events["ModifyLiquidity"].ID, f.Abi.Events["Swap"].ID:
		id := log.Topics[1]
		if v, ok := f.protocolsById.Load(id); ok {
			p := v.(*uniswapV4Protocol)
			f.dispatchLog(p, log, header)
		}
	}

	return nil, nil
}

func (f *UniswapV4ProtocolFactory) dispatchLog(p *uniswapV4Protocol, log *types.Log, header *types.Header) {
	if err := p.Update([]*types.Log{log}, map[uint64]*types.Header{log.BlockNumber: header}); err != nil {
		p.Invalidate()
	}
}

func uniswapV4Token(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
