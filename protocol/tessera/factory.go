package tessera

import (
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/tessera"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type TesseraProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	ctx       protocol.Context
	name      name.ProtocolName
	treasury  common.Address
	indexer   common.Address
	engine    common.Address
	swap      common.Address
	poolIds   set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewTesseraProtocolFactory(ctx protocol.Context, name name.ProtocolName, treasury, indexer, engine, swap common.Address) protocol.Factory {
	f := &TesseraProtocolFactory{
		ctx:       ctx,
		name:      name,
		treasury:  treasury,
		indexer:   indexer,
		engine:    engine,
		swap:      swap,
		poolIds:   set.NewMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil),
	}
	f.Abi = abis.Get(tessera.TesseraABI)
	f.EnsureBaseFactory(ctx, treasury, name)
	return f
}

func (f *TesseraProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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

func (f *TesseraProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.registerPools()
}

func (f *TesseraProtocolFactory) registerPools() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerPools()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(5 * time.Hour)) // auto refresh after five hour
				f.registerPools()
			}()
		}
	}()

	f.Logger.Info().Msg("register tessera pools")
	indexer, err := tessera.NewTesseraCaller(f.indexer, f.Context().RpcClient())
	if err != nil {
		return
	}
	engine, err := tessera.NewTesseraCaller(f.engine, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	allPools, err := indexer.GetTesseraPairs(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	protocols := make(map[string][]protocol.Protocol)
	if len(allPools) > 0 {
		tl := token.TokenLocatorOfChain(f.ChainId())
		for _, pool := range allPools {
			if len(pool) < 2 {
				continue
			}
			token0, _ := tl.MustLocate(pool[0])
			token1, _ := tl.MustLocate(pool[1])
			if token0 == nil || token1 == nil {
				continue
			}
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}

			poolResp, poolErr := engine.GetTesseraPool(&bind.CallOpts{Context: ctx}, token0.Address(), token1.Address())
			if poolErr != nil || !poolResp.Exists || poolResp.Pool == (common.Address{}) {
				continue
			}

			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			if !f.poolIds.Has(pair) {
				p := f.create(token0, token1, poolResp.Pool)
				ps, ok := protocols[pair]
				if !ok {
					ps = make([]protocol.Protocol, 0, 1)
				}
				protocols[pair] = append(ps, p)
				f.poolIds.Add(pair)
			}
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

func (f *TesseraProtocolFactory) create(token0, token1 token.Token, pool common.Address) protocol.Protocol {
	w := &tesseraProtocol{tokens: []token.Token{token0, token1}}
	w.EnsureStatefulLogSubscriber(f.ctx, []common.Address{pool}, nil)
	w.EnsureBaseProtocol(f, pool)
	w.Flgs.Sendable = true
	w.Abi = abis.Get(tessera.TesseraABI)
	w.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
	return w
}
