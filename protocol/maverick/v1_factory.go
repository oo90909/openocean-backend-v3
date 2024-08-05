package maverick

import (
	"context"
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/maverick"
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

type MaverickV1ProtocolFactory struct {
	protocol.BaseFactory

	information common.Address
	client      *graphql.Client
	poolIds     set.Set[string]
	protocols   *cache.LoadableSimpleCache[string, []protocol.Protocol]
	disabled    set.Set[string]
}

func NewMaverickV1ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, information common.Address, graphUrl string) *MaverickV1ProtocolFactory {
	f := &MaverickV1ProtocolFactory{
		information: information,
		client:      graphql.NewClient(graphUrl, nil),
		poolIds:     set.NewMapSet[string](),
		protocols:   cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
		disabled:    set.NewMapSet[string](),
	}
	f.EnsureBaseFactory(ctx, factory, name)
	return f
}

func (f *MaverickV1ProtocolFactory) Disable(pools ...common.Address) *MaverickV1ProtocolFactory {
	for _, pool := range pools {
		f.disabled.Add(pool.Hex())
	}
	return f
}

func (f *MaverickV1ProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	go f.registerProtocols()
}

type query struct {
	Pools []struct {
		Id     graphql.String
		TokenA struct {
			Id       graphql.String
			Decimals graphql.Int
			Symbol   graphql.String
			Name     graphql.String
		}
		TokenB struct {
			Id       graphql.String
			Decimals graphql.Int
			Symbol   graphql.String
			Name     graphql.String
		}
	} `graphql:"pools(first: 1000, skip: $skip, orderBy: balanceUSD, orderDirection: desc)"`
}

func (f *MaverickV1ProtocolFactory) query(skip int) (*query, error) {
	var q query
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := f.client.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip)})
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (f *MaverickV1ProtocolFactory) registerProtocols() (err error) {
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
				time.Sleep(protocol.AdaptiveInterval(time.Hour))
				f.registerProtocols()
			}()
		}
	}()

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

func (f *MaverickV1ProtocolFactory) addProtocols(q *query, protocols map[string][]protocol.Protocol) {
	for _, pool := range q.Pools {
		address := common.HexToAddress(string(pool.Id))
		if poolId := address.Hex(); !f.poolIds.Has(poolId) && !f.disabled.Has(poolId) {
			token0 := token.NewCachedToken(
				f.ChainId(),
				common.HexToAddress(string(pool.TokenA.Id)),
				uint8(pool.TokenA.Decimals),
				string(pool.TokenA.Symbol),
				string(pool.TokenA.Name),
			)
			token1 := token.NewCachedToken(
				f.ChainId(),
				common.HexToAddress(string(pool.TokenB.Id)),
				uint8(pool.TokenB.Decimals),
				string(pool.TokenB.Symbol),
				string(pool.TokenB.Name),
			)

			p := &maverickV1Protocol{tokenA: token0, tokenB: token1}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
			p.EnsureBaseProtocol(f, address)
			p.Abi = abis.Get(maverick.MaverickPoolABI)
			p.Flgs.Sendable = true
			p.Flgs.SupportExactOutput = true

			pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
			ps, ok := protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0, 1)
			}
			protocols[pair] = append(ps, p)

			f.poolIds.Add(poolId)
		}
	}
}

func (f *MaverickV1ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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
