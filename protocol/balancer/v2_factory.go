package balancer

import (
	"context"
	"net/http"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

func NewHttpClientWithHeaders(headers map[string]string) *http.Client {
	return &http.Client{
		Transport: &headerRoundTripper{
			RoundTripper: http.DefaultTransport,
			headers:      headers,
		},
	}
}

type headerRoundTripper struct {
	http.RoundTripper
	headers map[string]string
}

func (h *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	for key, value := range h.headers {
		req.Header.Set(key, value)
	}
	return h.RoundTripper.RoundTrip(req)
}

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

	GnosisPoolQuery PoolQuery = func(c *graphql.Client, skip int) ([]V2GraphPool, error) {
		var q struct {
			Pools []V2GraphPool `graphql:"pools(first: 1000, skip: $skip, orderBy: totalLiquidity, orderDirection: desc, where: {swapEnabled: true, totalLiquidity_gt: 1000, poolType: $poolType})"`
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip), "poolType": graphql.String("Weighted")})
		if err != nil {
			return nil, err
		}
		return q.Pools, nil
	}

	BeraSwapPoolQuery PoolQuery = func(c *graphql.Client, skip int) ([]V2GraphPool, error) {
		var q struct {
			PoolGetPools []V2BeraGraphPool `graphql:"poolGetPools(first: 1000, skip: $skip, where: {chainIn: BERACHAIN})"`
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip)})
		if err != nil {
			return nil, err
		}

		toCamelCase := func(s string) graphql.String {
			words := strings.Split(s, "_")
			for i, word := range words {
				if len(words[i]) > 0 {
					words[i] = strings.Join([]string{word[:1], strings.ToLower(word[1:])}, "")
				}
			}
			return graphql.String(strings.Join(words, ""))
		}

		pools := make([]V2GraphPool, len(q.PoolGetPools))
		for i, v := range q.PoolGetPools {
			pools[i].Id = v.Id
			pools[i].Address = v.Address
			pools[i].PoolType = toCamelCase(string(v.Type))
			pools[i].Tokens = v.AllTokens
		}
		return pools, nil
	}
)

type BalancerV2ProtocolFactory struct {
	protocol.BaseFactory

	client    *graphql.Client
	query     PoolQuery
	poolIds   set.Set[string]
	pools     map[string]*V2Pool
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewBalancerV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, vault common.Address, graphUrl string, query PoolQuery) protocol.Factory {
	return NewBalancerV2ProtocolFactoryWithHttpClient(ctx, name, vault, graphUrl, query, nil)
}

func NewBalancerV2ProtocolFactoryWithHttpClient(ctx protocol.Context, name name.ProtocolName, vault common.Address, graphUrl string, query PoolQuery, client *http.Client) protocol.Factory {
	if query == nil {
		query = defaultPoolQuery
	}
	f := &BalancerV2ProtocolFactory{
		client:    graphql.NewClient(graphUrl, client),
		query:     query,
		poolIds:   set.NewMapSet[string](),
		pools:     make(map[string]*V2Pool),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureBaseFactory(ctx, vault, name)
	return f
}

func (f *BalancerV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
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
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	f.Logger.Info().Msg("register all protocols")
	pools := make([]*V2Pool, 0, 16)
	for skip := 0; ; skip += 1000 {
		var ps []V2GraphPool
		ps, err = f.query(f.client, skip)
		if err != nil {
			return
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
		time.Sleep(500 * time.Millisecond) // reduce rate limit errors
	}

	if pools, err = f.ensureTokensList(pools); err != nil {
		return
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

func (f *BalancerV2ProtocolFactory) ensureTokensList(pools []*V2Pool) ([]*V2Pool, error) {
	if f.ProtocolName() != string(name.BeraSwap) || len(pools) == 0 { // TODO remove protocol name check
		return pools, nil
	}

	calls := make([]*multicall.ContractCall, len(pools))
	mc := multicall.NewContract(f.Address, v2VaultAbi)
	for i, pool := range pools {
		calls[i] = mc.Call("getPoolTokens", common.HexToHash(string(pool.Id)))
	}
	m := multicall.MulticallOfChain(f.ChainId())
	raws := multicall.Aggregate(m, calls...)

	for i, raw := range raws {
		pool := pools[i]
		tokens := raw.([]any)[0].([]common.Address)
		pool.TokensList = make([]graphql.String, len(tokens))
		for j, t := range tokens {
			pool.TokensList[j] = graphql.String(strings.ToLower(t.Hex()))
		}
	}
	return pools, nil
}

func (f *BalancerV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if !f.protocols.Has(pair) {
		return nil
	}
	ps, _ := f.protocols.Get(pair)
	return ps
}
