package uniswap

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type SomeProtocolFactory struct {
	UniswapV2LikeProtocolFactory // Implementation goes here

	router common.Address
}

func NewSomeProtoclFactory(ctx protocol.Context, name name.ProtocolName, factory, router common.Address) protocol.Factory {
	f := &SomeProtocolFactory{
		UniswapV2LikeProtocolFactory: UniswapV2LikeProtocolFactory{
			nils:          set.NewSyncMapSet[string](),
			nilsInStorage: set.NewSyncMapSet[string](),
			disabled:      set.NewMapSet[string](),
		},
		router: router,
	}
	f.builder = func(_ *UniswapV2LikeProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
		p := &someProtocol{
			token0: token0,
			token1: token1,
			router: router,
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
		p.EnsureBaseProtocol(f, address)
		p.Flgs.Sendable = true
		p.Abi = UniswapV2PoolAbi
		return p
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, nil) // TODO
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(uniswap.UniswapV2FactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	f.Scale().OnNotification(f, func(value string) {
		parts := strings.Split(value, constants.PairSep)
		if len(parts) == 3 {
			go func() {
				tl := token.TokenLocatorOfChain(f.ChainId())
				token0, _ := tl.MustLocate(common.HexToAddress(parts[0]))
				token1, _ := tl.MustLocate(common.HexToAddress(parts[1]))
				if token0 != nil && token1 != nil {
					pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
					p := f.createProtocol(common.HexToAddress(parts[2]), token0, token1, false)
					f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
						if len(current) == 0 {
							return nil, cache.ErrCanNotLoadValue // do not cache pair hasn't be accessed
						}
						return append(current, p), nil
					})
				}
			}()
		}
	})
	return f
}

func (f *SomeProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.refreshProtocols()
}

func (f *SomeProtocolFactory) refreshProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(10 * time.Second)
				f.refreshProtocols()
			}()
		} else {
			go func() {
				time.Sleep(5 * time.Minute)
				f.refreshProtocols()
			}()
		}
	}()

	f.Logger.Info().Msg("refersh SomeSwapPairs")
	key := fmt.Sprintf("%s:%d:%s", f.ProtocolName(), f.ChainId(), f.Id())
	count, _ := rdb.GetSizeOfSet(key)

	factory, err := uniswap.NewUniswapV2FactoryCaller(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	v, err := factory.AllPairsLength(&bind.CallOpts{Context: ctx})
	if err != nil || count >= v.Int64() {
		return
	}

	s := storage.StorageOfChain(f.ChainId()).(storage.SyncStorage)
	var pool common.Address
	var calls []*multicall.ContractCall

	c := multicall.NewContract(f.Address, UniswapV2FactoryAbi)
	for i := count; i < v.Int64(); i++ {
		calls = append(calls, c.Call("allPairs", big.NewInt(i)))
	}

	raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
	for _, raw := range raws {
		pool = raw.(common.Address)
		if ok, _ := rdb.IsMemberOfSet(key, pool.Hex()); ok {
			continue
		}
		c := multicall.NewContract(pool, abis.Get(uniswap.UniswapV2PoolABI))
		raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), c.Call("token0"), c.Call("token1"))
		t0, t1 := raws[0].(common.Address), raws[1].(common.Address)
		pair := strings.Join([]string{t0.Hex(), t1.Hex()}, constants.PairSep)

		tl := token.TokenLocatorOfChain(f.ChainId())
		token0, _ := tl.MustLocate(t0)
		token1, _ := tl.MustLocate(t1)
		if token0 == nil || token1 == nil {
			err = token.ErrTokenNotFound
			return
		}

		p := f.createProtocol(pool, token0, token1, false) // will persist synchronously
		f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
			if len(current) == 0 {
				return nil, cache.ErrCanNotLoadValue // do not cache pair hasn't be accessed
			}
			return append(current, p), nil
		})
		if err = s.PersistProtocolsSync(f.ProtocolName(), f.identifier(token0, token1), &storage.LoadedProtocols{Ids: []string{pool.Hex()}}); err != nil {
			return
		}
		rdb.AddToSet(key, pool.Hex())
		f.nils.Remove(pair)
		f.Scale().Notify(f, fmt.Sprintf("%s%s%s", pair, constants.PairSep, pool))
	}

	return
}

func (f *SomeProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	return nil
}

func (f *SomeProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) {

}
