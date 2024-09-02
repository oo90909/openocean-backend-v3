package mento

import (
	"fmt"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/mento"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type MentoProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	broker                common.Address
	oracles               common.Address
	protocols             *cache.LoadableSimpleCache[string, []protocol.Protocol]
	protocolsByExchangeId sync.Map
}

func NewMentoProtocolFactory(ctx protocol.Context, name name.ProtocolName, manager, broker common.Address) protocol.Factory {
	f := &MentoProtocolFactory{
		broker:    broker,
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{manager}, nil) // TODO handle events
	f.EnsureBaseFactory(ctx, manager, name)
	f.Abi = abis.Get(mento.BiPoolManagerABI)
	f.BeforeInvalidate = func() bool {
		f.protocolsByExchangeId.Range(func(_, value any) bool {
			p := value.(*mentoProtocol)
			p.Invalidate()
			return true
		})
		return false
	}
	f.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(10 * time.Second)
	return f
}

func (f *MentoProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.registerPools()
}

func (f *MentoProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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
	ps, err := f.protocols.Get(pair)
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
	return ps
}

func (f *MentoProtocolFactory) registerPools() (err error) {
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

	f.Logger.Info().Msg("register all pools")
	c, err := mento.NewBiPoolManagerCaller(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	exchanges, err := c.GetExchanges(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	if f.oracles == constants.ZeroAddress {
		ctx, cancel = config.RpcContext()
		defer cancel()
		f.oracles, err = c.SortedOracles(&bind.CallOpts{Context: ctx})
	}

	mc := multicall.NewContract(f.Address, f.Abi)
	calls := make([]*multicall.ContractCall, len(exchanges))
	for i, e := range exchanges {
		calls[i] = mc.Call("getPoolExchange", e.ExchangeId)
	}
	pools := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)

	tl := token.TokenLocatorOfChain(f.ChainId())
	var token0, token1 token.Token
	for i, v := range pools {
		var pool mento.IBiPoolManagerPoolExchange
		abi.ConvertType(v, &pool)
		exchangeId := common.Hash(exchanges[i].ExchangeId)

		if _, ok := f.protocolsByExchangeId.Load(exchangeId); !ok {
			if token0, err = tl.Locate(pool.Asset0); err != nil {
				return
			}
			if token1, err = tl.Locate(pool.Asset1); err != nil {
				return
			}
			p := &mentoProtocol{
				exchangeId: exchangeId,
				token0:     token0,
				token1:     token1,
				config:     pool.Config,
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, nil)
			p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s", f.Address, exchangeId))
			p.SkipSubscribe()
			p.Abi = f.Abi
			p.LogSubscriberConfig.Serialized = true // hack do not remove

			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
			f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				return append(current, p), nil
			})
			f.protocolsByExchangeId.Store(exchangeId, p)
		}
	}
	return
}
