package balancer

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

var v2VaultAbi = abis.Get(balancer.BalancerV2VaultABI)

type PoolQuery func(c *graphql.Client, skip int) ([]V2GraphPool, error)

var (
	defaultPoolQuery PoolQuery = func(c *graphql.Client, skip int) ([]V2GraphPool, error) {
		var q struct {
			Pools []V2GraphPool `graphql:"pools(first: 1000, skip: $skip, orderBy: totalLiquidity, orderDirection: desc, where: {swapEnabled: true, totalLiquidity_gt: 1000})"`
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip)})
		if err != nil {
			return nil, err
		}
		return q.Pools, nil
	}
)

type BalancerV2ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	client        *graphql.Client
	query         PoolQuery
	poolIds       set.Set[string]
	pools         map[string]*V2Pool
	protocols     *cache.LoadableSimpleCache[string, []protocol.Protocol]
	protocolsById sync.Map
}

func NewBalancerV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, vault common.Address, graphUrl string, query PoolQuery) protocol.Factory {
	if query == nil {
		query = defaultPoolQuery
	}
	f := &BalancerV2ProtocolFactory{
		client:    graphql.NewClient(graphUrl, nil),
		query:     query,
		poolIds:   set.NewMapSet[string](),
		pools:     make(map[string]*V2Pool),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{vault}, f.processLog)
	f.EnsureBaseFactory(ctx, vault, name)
	f.Abi = v2VaultAbi
	f.AfterInvalidate = func(valid *atomic.Bool) {
		f.protocolsById.Range(func(_, value any) bool {
			p := value.(state.LogSubscriber)
			p.Invalidate()
			return true
		})
		valid.Store(true)
	}
	return f
}

func (f *BalancerV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.registerProtocols()
}

func (f *BalancerV2ProtocolFactory) registerProtocols() (err error) {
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
				time.Sleep(time.Hour) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	f.Logger.Info().Msg("register all protocols")
	pools := make([]*V2Pool, 0, 16)
	for skip := 0; ; skip += 1000 {
		ps, err := f.query(f.client, skip)
		if err != nil {
			return err
		}
		for i := range ps {
			id := string(ps[i].Id)
			if !f.poolIds.Has(id) {
				pool := &V2Pool{V2GraphPool: &ps[i]}
				f.pools[string(ps[i].Address)] = pool
				f.poolIds.Add(id)
				pools = append(pools, pool)
			}
		}
		if len(ps) < 1000 {
			break
		}
	}

	protocols := make(map[string][]protocol.Protocol)
	for _, p := range pools {
		p.ensure(f.ChainId(), f.pools).addProtocolTo(f, protocols)
	}
	for pair, ps := range protocols {
		f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
			if len(current) == 0 {
				current = make([]protocol.Protocol, 0, len(ps))
			}
			return append(current, ps...), nil
		})
	}
	return
}

func (f *BalancerV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if !f.protocols.Has(pair) {
		return nil
	}
	ps, _ := f.protocols.Get(pair)
	return ps
}

func (f *BalancerV2ProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == v2VaultAbi.Events["Swap"].ID || log.Topics[0] == v2VaultAbi.Events["PoolBalanceChanged"].ID {
		poolId := log.Topics[1]
		if p, ok := f.protocolsById.Load(poolId); ok {
			dispatchLog(p.(state.LogSubscriber), log, header)
		}
	}

	return s, nil
}

func dispatchLog(p state.LogSubscriber, log *types.Log, header *types.Header) {
	if err := p.Update([]*types.Log{log}, map[uint64]*types.Header{log.BlockNumber: header}); err != nil {
		p.Invalidate()
	}
}
