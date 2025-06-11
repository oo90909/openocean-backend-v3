package fluid

import (
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/fluid"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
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
	protocols *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewFluidDexProtocolFactory(ctx protocol.Context, name name.ProtocolName, resolver common.Address) protocol.Factory {
	f := &FluidDexProtocolFactory{
		ctx:       ctx,
		name:      name,
		resolver:  resolver,
		protocols: cache.NewLoadableSimpleCache[string, protocol.Protocol](nil),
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
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if !f.protocols.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0.Address()).
				Stringer("token1", token1.Address()).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	return []protocol.Protocol{p}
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
	if len(allPools) > 0 {
		tl := token.TokenLocatorOfChain(f.ChainId())
		for _, pool := range allPools {

			token0, _ := tl.MustLocate(pool.Token0)
			token1, _ := tl.MustLocate(pool.Token1)
			pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
			if !f.protocols.Has(pair) {
				f.protocols.Set(pair, f.create(pool.Pool, token0, token1))
			}
		}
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
