package elfomo

import (
	"fmt"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/elfomofi"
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

type ElfomoProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	ctx       protocol.Context
	name      name.ProtocolName
	poolIds   set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewElfomoProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address) protocol.Factory {
	f := &ElfomoProtocolFactory{
		ctx:       ctx,
		name:      name,
		poolIds:   set.NewMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil),
	}
	f.Abi = abis.Get(elfomofi.ElfomoFiABI)
	f.EnsureBaseFactory(ctx, pool, name)
	return f
}

func (f *ElfomoProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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

func (f *ElfomoProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.registerPools()
}

func (f *ElfomoProtocolFactory) registerPools() (err error) {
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

	f.Logger.Info().Msg("register elfomo pools")
	c, err := elfomofi.NewElfomoFiCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	allPools, err := c.GetSupportedPairs(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	protocols := make(map[string][]protocol.Protocol)
	if len(allPools) > 0 {
		tl := token.TokenLocatorOfChain(f.ChainId())
		for _, pool := range allPools {

			token0, _ := tl.MustLocate(pool.TokenA)
			token1, _ := tl.MustLocate(pool.TokenB)
			if token0 == nil || token1 == nil {
				continue
			}
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			
			if !f.poolIds.Has(pair) {
				p := f.create(token0, token1)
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

func (f *ElfomoProtocolFactory) create(token0, token1 token.Token) protocol.Protocol {
	w := &elfomoProtocol{tokens: []token.Token{token0, token1}}
	w.EnsureStatefulLogSubscriber(f.ctx, []common.Address{token1.Address()}, nil)
	w.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s-%s", f.ProtocolName(), token0.Address(), token1.Address()))
	w.Flgs.Sendable = true
	w.Flgs.Recievable = true
	w.Abi = abis.Get(elfomofi.ElfomoFiABI)
	w.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
	return w
}
