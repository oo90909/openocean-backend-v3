package fluid

import (
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/fluid"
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

type FluidDexProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	ctx       protocol.Context
	name      name.ProtocolName
	resolver  common.Address
	poolIds   set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewFluidDexProtocolFactory(ctx protocol.Context, name name.ProtocolName, resolver common.Address) protocol.Factory {
	f := &FluidDexProtocolFactory{
		ctx:       ctx,
		name:      name,
		resolver:  resolver,
		poolIds:   set.NewMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.Abi = abis.Get(fluid.FluidResolverABI)
	f.EnsureBaseFactory(ctx, resolver, name)
	return f
}

func (f *FluidDexProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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

func (f *FluidDexProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.registerPools()
}

func (f *FluidDexProtocolFactory) registerPools() (err error) {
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
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerPools()
			}()
		}
	}()

	f.Logger.Info().Msg("register all fluiddex pools")
	c, err := fluid.NewFluidResolverCaller(f.resolver, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	allPools, err := c.GetAllPools(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	protocols := make(map[string][]protocol.Protocol)
	if len(allPools) > 0 {
		tl := token.TokenLocatorOfChain(f.ChainId())
		for _, pool := range allPools {

			token0, _ := tl.MustLocate(pool.Token0)
			token1, _ := tl.MustLocate(pool.Token1)
			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			poolId := pool.Pool.Hex()
			if !f.poolIds.Has(poolId) {
				p := f.create(pool.Pool, token0, token1)
				ps, ok := protocols[pair]
				if !ok {
					ps = make([]protocol.Protocol, 0, 1)
				}
				protocols[pair] = append(ps, p)
				f.poolIds.Add(poolId)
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

func (f *FluidDexProtocolFactory) create(pool common.Address, token0, token1 token.Token) protocol.Protocol {
	w := &fluidDexProtocol{token0: token0, token1: token1}
	w.EnsureStatefulLogSubscriber(f.ctx, []common.Address{pool}, nil)
	w.EnsureBaseProtocol(f, pool)
	w.Flgs.Sendable = true
	w.Abi = abis.Get(fluid.FluidPoolABI)
	w.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
	return w
}
