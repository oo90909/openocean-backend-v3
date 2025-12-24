package uniswap

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/ring"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type fewWrappedToken struct {
	token.Token

	wrapped token.Token
}

func (t *fewWrappedToken) Wrapped() token.Token {
	return t.wrapped
}

type fewWrappedTokens struct {
	Wrappers map[common.Address]common.Address `json:"w"`
	Count    int                               `json:"c"`
}

func (s *fewWrappedTokens) wrap(t token.Token, tl token.TokenLocator) token.Token {
	wrapper, ok := s.Wrappers[t.Address()]
	if !ok {
		return nil
	}
	fewWrapper, err := tl.MustLocate(wrapper)
	if err != nil {
		return nil
	}
	return &fewWrappedToken{Token: fewWrapper, wrapped: t}
}

var (
	fewFactoryAbi = abis.Get(ring.FewFactoryABI)
	fewWrappedAbi = abis.Get(ring.FewWrapperABI)
)

type RingV2ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[fewWrappedTokens]

	fee           *Fee
	router        common.Address
	fewFactory    common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	refreshCh     chan struct{}
}

func NewRingV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, router, fewFactory common.Address, fee *Fee) protocol.Factory {
	f := &RingV2ProtocolFactory{
		fee:           fee,
		router:        router,
		fewFactory:    fewFactory,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		refreshCh:     make(chan struct{}),
	}
	f.EnsureBaseFactory(ctx, factory, name)
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{f.Address}, f.processLog)
	f.Abi = abis.Get(uniswap.UniswapV2FactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	f.LogSubscriberConfig.Collaterals = []common.Address{fewFactory}
	return f
}

func (f *RingV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	f.AfterStateSet = func(state *fewWrappedTokens, blockNumber uint64) {
		if value, err := json.Marshal(state); err == nil {
			key := fmt.Sprintf("ring:%d:%s", f.ChainId(), f.ProtocolName())
			rdb.Set(key, value)
		}
	}
	go f.refreshFewWrappedTokens(f.refreshCh)
}

func (f *RingV2ProtocolFactory) refreshFewWrappedTokens(refreshCh <-chan struct{}) (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil || !config.Master() {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(10 * time.Second)
				f.refreshFewWrappedTokens(refreshCh)
			}()
		} else {
			go f.refreshFewWrappedTokens(refreshCh)
		}
	}()

	f.Logger.Info().Msg("refersh few wrapper tokens")
	key := fmt.Sprintf("ring:%d:%s", f.ChainId(), f.ProtocolName())
	state := f.StaleState()
	if len(state.Wrappers) == 0 || !config.Master() {
		state = new(fewWrappedTokens)
		if value, _ := rdb.Get(key); value != "" {
			if err = json.Unmarshal([]byte(value), state); err == nil && len(state.Wrappers) > 0 {
				f.SetState(state, f.StateBlockNumber()) // set the cached wrapped tokens
			}
		}
	}
	if !config.Master() {
		return
	}

	fewFactoryCaller, err := ring.NewFewFactoryCaller(f.fewFactory, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	v, err := fewFactoryCaller.AllWrappedTokensLength(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	count := int(v.Int64())

	if current := len(state.Wrappers); count > current {
		fewFactory := multicall.NewContract(f.fewFactory, fewFactoryAbi)
		calls := make([]*multicall.ContractCall, count-current)
		for i := current; i < count; i++ {
			calls[i-current] = fewFactory.Call("allWrappedTokens", big.NewInt(int64(i)))
		}
		raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
		tokens := make([]common.Address, count-current)
		for i, raw := range raws {
			tokens[i] = raw.(common.Address)
		}

		for i, token := range tokens {
			calls[i] = multicall.NewContract(token, fewWrappedAbi).Call("token")
		}
		raws = multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
		wrappers := maps.Clone(state.Wrappers)
		if wrappers == nil {
			wrappers = map[common.Address]common.Address{}
		}
		for i, raw := range raws {
			wrappers[raw.(common.Address)] = tokens[i]
		}

		state = &fewWrappedTokens{Wrappers: wrappers, Count: len(wrappers)}
		f.SetState(state, f.StateBlockNumber())
		if value, err := json.Marshal(state); err == nil {
			rdb.Set(key, value)
		}
	}

	<-refreshCh // waiting for signal to refresh manually, otherwise the state will be update by processLog()
	return
}

func (f *RingV2ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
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

func (f *RingV2ProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	tokens := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(tokens[0]))
	token1, _ := tl.Locate(common.HexToAddress(tokens[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddressHex
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	state := f.StaleState()
	token0, token1 = state.wrap(token0, tl), state.wrap(token1, tl)
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, false), nil
}

func (f *RingV2ProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	// resinsure the token order
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *RingV2ProtocolFactory) createProtocol(address common.Address, token0, token1 token.Token, persist bool) *ringV2Protocol {
	// resinsure the token order
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	p := &ringV2Protocol{
		uniswapV2LikeProtocol: uniswapV2LikeProtocol{
			token0: token0,
			token1: token1,
			fee:    f.fee,
		},
		router: f.router,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(uniswap.UniswapV2PoolABI)
	p.LogSubscriberConfig.Collaterals = []common.Address{token0.Address(), token1.Address()}

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0.Wrapped(), token1.Wrapped())
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *RingV2ProtocolFactory) GetProtocolCalls(from, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) || f.protocols.Has(pair) {
		return nil
	}

	state := f.StaleState()
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, token1 = state.wrap(token0, tl), state.wrap(token1, tl)
	if token0 == nil || token1 == nil {
		return nil
	}
	mc := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{mc.Call("getPair", token0.Address(), token1.Address())}
}

func (f *RingV2ProtocolFactory) AfterCalled(from, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
		address, ok := results[0].(common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.nilsInStorage.Remove(pair)
			if address == constants.ZeroAddress {
				f.nils.Add(pair)
				return nil
			}
			state := f.StaleState()
			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, token1 = state.wrap(token0, tl), state.wrap(token1, tl)
			if token0 == nil || token1 == nil {
				return nil
			}
			p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
				return f.createProtocol(address, token0, token1, true), nil
			})
			return []protocol.Protocol{p}
		}
	}
	return nil
}

func (f *RingV2ProtocolFactory) processLog(s *fewWrappedTokens, log *types.Log, header *types.Header) (*fewWrappedTokens, error) {
	if log.Address == f.fewFactory {
		if log.Topics[0] == fewFactoryAbi.Events["WrappedTokenCreated"].ID {
			event := new(ring.FewFactoryWrappedTokenCreated)
			if err := state.Unpack(event, "WrappedTokenCreated", fewFactoryAbi, log); err != nil {
				return nil, err
			}
			count := int(event.Arg2.Int64())
			if diff := count - len(s.Wrappers); diff == 1 {
				wrappers := maps.Clone(s.Wrappers)
				if wrappers == nil {
					wrappers = map[common.Address]common.Address{}
				}
				wrappers[event.OriginalToken] = event.WrappedToken
				return &fewWrappedTokens{Wrappers: wrappers, Count: len(wrappers)}, nil
			} else if diff > 1 {
				f.Logger.Debug().Int("current", len(s.Wrappers)).Int("count", count).Msg("missing wrappers")
				go func() {
					f.refreshCh <- struct{}{}
				}()
			}
		}
	} else if log.Topics[0] == f.Abi.Events["PairCreated"].ID {
		event := new(uniswap.UniswapV2FactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}

		go func() {
			raws := multicall.Aggregate(
				multicall.MulticallOfChain(f.ChainId()),
				multicall.NewContract(event.Token0, fewWrappedAbi).Call("token"),
				multicall.NewContract(event.Token1, fewWrappedAbi).Call("token"),
			)

			var err error
			defer func() {
				if err != nil {
					f.Logger.Error().Stringer("tx", log.TxHash).Stringer("pair", event.Pair).Err(err).Msg("failed to create pair")
				}
			}()

			tl := token.TokenLocatorOfChain(f.ChainId())
			var token0, token1 fewWrappedToken
			if token0.Token, err = tl.MustLocate(event.Token0); err != nil {
				return
			}
			if token0.wrapped, err = tl.MustLocate(raws[0].(common.Address)); err != nil {
				return
			}
			if token1.Token, err = tl.MustLocate(event.Token1); err != nil {
				return
			}
			if token1.wrapped, err = tl.MustLocate(raws[1].(common.Address)); err != nil {
				return
			}

			var pair string
			if token0.wrapped.SortsBefore(token1.wrapped) {
				pair = fmt.Sprintf("%s%s%s", token0.wrapped.Address(), constants.PairSep, token1.wrapped.Address())
			} else {
				pair = fmt.Sprintf("%s%s%s", token1.wrapped.Address(), constants.PairSep, token0.wrapped.Address())
			}
			defer f.nils.Remove(pair)

			f.protocols.Reload(pair, func(key string, current protocol.Protocol) (protocol.Protocol, error) {
				if current == nil {
					current = f.createProtocol(event.Pair, &token0, &token1, true)
					f.Logger.Debug().Stringer("tx", log.TxHash).Stringer("pair", event.Pair).Msg("pair created")
				}
				return current, nil
			})
		}()
	}

	return nil, nil
}
