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
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/hooks"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

type V4ClPoolQuery func(c *graphql.Client, bn uint64, skip int) ([]V4ClGraphPool, error)

var defaultV4ClPoolQuery V4ClPoolQuery = func(c *graphql.Client, bn uint64, skip int) ([]V4ClGraphPool, error) {
	var q struct {
		Pools []V4ClGraphPool `graphql:"pools(first: 1000, skip: $skip, orderBy: createdAtBlockNumber, orderDirection: asc, where: {createdAtBlockNumber_gt: $bn})"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip), "bn": strconv.Itoa(int(bn))})
	if err != nil {
		return nil, err
	}
	return q.Pools, nil
}

type PancakeV4CLProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.BlockState]

	router       common.Address
	lens         common.Address
	deployment   uint64
	client       *graphql.Client
	query        V4ClPoolQuery
	hooksBuilder hooks.UniswapV4HookBuilder

	nils          set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, []protocol.Protocol]
	protocolsById sync.Map
}

func NewPancakeV4CLProtocolFactoryWithHooksBuilder(ctx protocol.Context, name name.ProtocolName, manager, router, lens common.Address, hooksBuilder hooks.UniswapV4HookBuilder) *PancakeV4CLProtocolFactory {
	f := &PancakeV4CLProtocolFactory{
		router:       router,
		lens:         lens,
		hooksBuilder: hooksBuilder,
		nils:         set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{manager}, f.processLog)
	if hooksBuilder != nil {
		f.EnsureBaseFactoryWithId(ctx, manager, name, fmt.Sprintf("%s-%s", manager, hooksBuilder.Hooks()))
	} else {
		f.EnsureBaseFactory(ctx, manager, name)
	}
	f.Abi = abis.Get(uniswap.PancakeV4ClPoolManagerABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocols)
	f.nils = f.Scale().NilSet(f, f.nils)
	f.BeforeInvalidate = func() bool {
		f.protocolsById.Range(func(_, value any) bool {
			value.(*pancakeV4CLProtocol).Invalidate()
			return true
		})
		return false
	}
	f.Scale().OnNotification(f, func(value string) {
		if v, loaded := f.createOrLoadProtocol(value); v != nil && !loaded {
			p := v.(*pancakeV4CLProtocol)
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

func NewPancakeV4CLProtocolFactory(ctx protocol.Context, name name.ProtocolName, manager, router, lens common.Address, deployment uint64) protocol.Factory {
	f := NewPancakeV4CLProtocolFactoryWithHooksBuilder(ctx, name, manager, router, lens, nil)
	f.deployment = deployment
	return f
}

func NewPancakeV4CLProtocolFactoryWithQuery(ctx protocol.Context, name name.ProtocolName, manager, router, lens common.Address, graphUrl string, query V4ClPoolQuery) protocol.Factory {
	if query == nil {
		query = defaultV4ClPoolQuery
	}
	f := NewPancakeV4CLProtocolFactoryWithHooksBuilder(ctx, name, manager, router, lens, nil)
	f.client = graphql.NewClient(graphUrl, nil)
	f.query = query
	return f
}

func (f *PancakeV4CLProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	if pf, ok := f.hooksBuilder.(protocol.Factory); ok {
		reg.RegisterFactory(pf)
	}
	if config.Master() && f.hooksBuilder == nil {
		go f.registerProtocols()
	}
}

func (f *PancakeV4CLProtocolFactory) registerProtocols() (err error) {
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
				time.Sleep(protocol.AdaptiveInterval(5 * time.Minute)) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	key := fmt.Sprintf("pancakeV4:%d:graph", f.ChainId())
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

	if f.deployment == 0 {
		for skip := 0; ; skip += 1000 {
			var ps []V4ClGraphPool
			ps, err = f.query(f.client, bn, skip)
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
				bn = max(bn, uint64(last))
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

	filter, err := uniswap.NewPancakeV4ClPoolManagerFilterer(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	if bn == 0 {
		// // find the creation block number by filtering the first OwnershipTransferred event
		// ctx, cancel := config.RpcContext()
		// defer cancel()
		// var it *uniswap.PancakeV4ClPoolManagerOwnershipTransferredIterator
		// it, err = filter.FilterOwnershipTransferred(&bind.FilterOpts{Context: ctx}, []common.Address{constants.ZeroAddress}, nil)
		// if err != nil {
		// 	return
		// } else if it.Next() {
		// 	bn = it.Event.Raw.BlockNumber
		// }
		// it.Close()
		bn = f.deployment
	}

	var it *uniswap.PancakeV4ClPoolManagerInitializeIterator
	latest := f.Context().LatestBlockNumber()
	if latest == 0 {
		ctx, cancel := config.RpcContext()
		defer cancel()
		if latest, err = f.ChainId().RpcClient().BlockNumber(ctx); err != nil {
			return
		}
	}
	for bn < latest {
		end := bn + 500 - 1
		ctx, cancel := config.RpcContext()
		defer cancel()
		if it, err = filter.FilterInitialize(&bind.FilterOpts{Start: bn, End: &end, Context: ctx}, nil, nil, nil); err != nil {
			return
		}

		for it.Next() {
			event := it.Event
			if err = f.storeProtocol(event.Id, uniswap.ClPoolKey{
				Currency0:  event.Currency0,
				Currency1:  event.Currency1,
				Hooks:      event.Hooks,
				Fee:        event.Fee,
				Parameters: event.Parameters,
			}); err != nil {
				return
			}
		}
		bn = end + 1

		state = &protocol.BlockState{BlockNumber: min(end, latest) + 1}
		f.SetState(state, f.StateBlockNumber())
		if value, err := json.Marshal(state); err == nil {
			rdb.AddToHash(key, f.Address.Hex(), value)
		}
	}
	return
}

func (f *PancakeV4CLProtocolFactory) identifier(token0 common.Address, token1 common.Address) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Bytes(), token1.Bytes()).Hex()
}

func (f *PancakeV4CLProtocolFactory) storeProtocol(poolId common.Hash, key uniswap.ClPoolKey) (err error) {
	s := storage.StorageOfChain(f.ChainId()).(storage.SyncStorage)
	identifier := f.identifier(key.Currency0, key.Currency1)
	id := strings.Join([]string{
		poolId.Hex(),
		key.Currency0.Hex(),
		key.Currency1.Hex(),
		key.Hooks.Hex(),
		key.Fee.String(),
		common.Hash(key.Parameters).Hex(),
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

func (f *PancakeV4CLProtocolFactory) createProtocol(poolId common.Hash, key uniswap.ClPoolKey, hook hooks.UniswapV4Hook) protocol.Protocol {
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.MustLocate(key.Currency0)
	token1, _ := tl.MustLocate(key.Currency1)

	p := &pancakeV4CLProtocol{
		poolId:      poolId,
		token0:      token0,
		token1:      token1,
		hooks:       key.Hooks,
		fee:         key.Fee,
		tickSpacing: new(big.Int).SetBytes(key.Parameters[27:30]), // and(shr(16, params), 0xffffff)
		parameters:  key.Parameters,
		hook:        hook,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, p.processLog)
	p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s", f.ProtocolName(), poolId))
	p.SkipSubscribe() // logs will be handled in factory
	p.Flgs.Sendable = true
	p.Abi = f.Abi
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

func (f *PancakeV4CLProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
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

func (f *PancakeV4CLProtocolFactory) Reduce(ps []protocol.Protocol) []protocol.Protocol {
	size := 4 // TODO fixed for now
	if len(ps) <= size {
		return ps
	}
	var results, extras []protocol.Protocol
	for _, v := range ps {
		p := v.(*pancakeV4CLProtocol)
		s := p.StaleState()
		if s == nil {
			extras = append(extras, v)
		} else {
			results = append(results, v)
		}
	}
	slices.SortStableFunc(results, func(a, b protocol.Protocol) int {
		return b.(*pancakeV4CLProtocol).StaleState().Liquidity.Cmp(a.(*pancakeV4CLProtocol).StaleState().Liquidity)
	})
	if len(results) > size {
		results = results[:size]
	}
	return append(results, extras...)
}

func (f *PancakeV4CLProtocolFactory) getProtocols(pair string) ([]protocol.Protocol, error) {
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

func (f *PancakeV4CLProtocolFactory) createOrLoadProtocol(id string) (protocol.Protocol, bool) {
	parts := strings.Split(id, constants.PairSep)
	poolId := common.HexToHash(parts[0])
	var key uniswap.ClPoolKey
	key.Currency0 = common.HexToAddress(parts[1])
	key.Currency1 = common.HexToAddress(parts[2])
	key.Hooks = common.HexToAddress(parts[3])
	key.Fee, _ = new(big.Int).SetString(parts[4], 0)
	key.Parameters = common.HexToHash(parts[5])

	if f.hooksBuilder != nil {
		if f.hooksBuilder.Hooks() == key.Hooks {
			hook := f.hooksBuilder.Build(f, poolId, key)
			if hook != nil {
				p, loaded := f.protocolsById.LoadOrStore(poolId, f.createProtocol(poolId, key, hook))
				return p.(protocol.Protocol), loaded
			}
		}
	} else if !HasSwapPermission(key.Parameters[:]) {
		p, loaded := f.protocolsById.LoadOrStore(poolId, f.createProtocol(poolId, key, nil))
		return p.(protocol.Protocol), loaded
	}
	f.Logger.Debug().Stringer("poolId", poolId).Stringer("hook", key.Hooks).Msg("unsupported hook")
	return nil, false
}

func (f *PancakeV4CLProtocolFactory) processLog(s *protocol.BlockState, log *types.Log, header *types.Header) (*protocol.BlockState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["Initialize"].ID:
		event := new(uniswap.PancakeV4ClPoolManagerInitialize)
		if err := state.Unpack(event, "Initialize", f.Abi, log); err != nil {
			return nil, err
		}
		go f.storeProtocol(event.Id, uniswap.ClPoolKey{
			Currency0:  event.Currency0,
			Currency1:  event.Currency1,
			Hooks:      event.Hooks,
			Fee:        event.Fee,
			Parameters: event.Parameters,
		})

	case f.Abi.Events["ProtocolFeeUpdated"].ID, f.Abi.Events["ModifyLiquidity"].ID, f.Abi.Events["Swap"].ID:
		id := log.Topics[1]
		if v, ok := f.protocolsById.Load(id); ok {
			p := v.(*pancakeV4CLProtocol)
			f.dispatchLog(p, log, header)
		}
	}

	return nil, nil
}

func (f *PancakeV4CLProtocolFactory) dispatchLog(p *pancakeV4CLProtocol, log *types.Log, header *types.Header) {
	if err := p.Update([]*types.Log{log}, map[uint64]*types.Header{log.BlockNumber: header}); err != nil {
		p.Invalidate()
	}
}
