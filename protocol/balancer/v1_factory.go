package balancer

import (
	"context"
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

type BalancerV1ProtocolFactory struct {
	protocol.BaseFactory

	client    *graphql.Client
	poolIds   set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewBalancerV1ProtocolFactory(ctx protocol.Context, name name.ProtocolName, vault common.Address, graphUrl string) protocol.Factory {
	f := &BalancerV1ProtocolFactory{
		client:    graphql.NewClient(graphUrl, nil),
		poolIds:   set.NewMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureBaseFactory(ctx, vault, name)
	return f
}

func (f *BalancerV1ProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	go f.registerProtocols()
}

type v1Query struct {
	Pools []struct {
		Id     graphql.String
		Tokens []struct {
			Address  graphql.String
			Decimals graphql.Int
			Symbol   graphql.String
			Name     graphql.String
		}
	} `graphql:"pools(first: 1000, skip: $skip, orderBy: liquidity, orderDirection: desc, where: {active: true, publicSwap: true, liquidity_gt: 100000})"`
}

func (f *BalancerV1ProtocolFactory) query(skip int) (*v1Query, error) {
	var q v1Query
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := f.client.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip)})
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (f *BalancerV1ProtocolFactory) registerProtocols() (err error) {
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
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	f.Logger.Info().Msg("register all protocols")
	protocols := make(map[string][]protocol.Protocol)
	for skip := 0; ; skip += 1000 {
		q, err := f.query(skip)
		if err != nil {
			return err
		}
		f.addProtocols(q, protocols)
		if len(q.Pools) < 1000 {
			break
		}
		time.Sleep(500 * time.Millisecond) // reduce rate limit errors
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

func (f *BalancerV1ProtocolFactory) addProtocols(q *v1Query, protocols map[string][]protocol.Protocol) {
	for _, pool := range q.Pools {
		if !f.poolIds.Has(string(pool.Id)) {
			tokens := make([]token.Token, len(pool.Tokens))
			for i := range pool.Tokens {
				tokens[i] = token.NewPartialToken(
					f.ChainId(),
					common.HexToAddress(string(pool.Tokens[i].Address)),
					uint8(pool.Tokens[i].Decimals),
				)
			}
			p := f.createProtocol(string(pool.Id), tokens)
			for i := 0; i < len(tokens); i++ {
				for j := i + 1; j < len(tokens); j++ {
					token0 := tokens[i]
					token1 := tokens[j]
					if token1.SortsBefore(token0) {
						token0, token1 = token1, token0
					}
					pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
					ps, ok := protocols[pair]
					if !ok {
						ps = make([]protocol.Protocol, 0, 1)
					}
					protocols[pair] = append(ps, p)
				}
			}
			f.poolIds.Add(string(pool.Id))
		}
	}
}

func (f *BalancerV1ProtocolFactory) createProtocol(id string, tokens []token.Token) protocol.Protocol {
	address := common.HexToAddress(id)
	p := &balancerV1Protocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(balancer.BalancerV1PoolABI)
	return p
}

func (f *BalancerV1ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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
