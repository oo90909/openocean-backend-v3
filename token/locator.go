package token

import (
	"errors"
	"fmt"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rs/zerolog"
)

var ErrTokenNotFound = errors.New("token not found")

type TokenLocator interface {
	Locate(address common.Address) (Token, error)

	MustLocate(address common.Address) (Token, error)
}

type onchainTokenLocator struct {
	chainId chain.ChainId
	s       storage.Storage
	m       *multicall.Multicall
	logger  zerolog.Logger
	hooks   []func(Token) Token
}

func (tl *onchainTokenLocator) Locate(address common.Address) (t Token, err error) {
	defer func() {
		if err == nil {
			for _, hook := range tl.hooks {
				t = hook(t)
			}
		}
		return
	}()

	if tl.chainId != chain.Celo && address == constants.EthAddress || address == constants.ZeroAddress || address == constants.MaticAddress {
		// Celo chain has no native token
		t = EtherOnChain(tl.chainId)
		return
	}

	key := fmt.Sprintf("%d-%s", tl.chainId, address)
	if cached, ok := tokenCache.Load(key); ok {
		t = cached.(Token)
		return
	}

	if st, se := tl.s.FetchToken(address); se == nil && !st.Blank() {
		t = NewToken(tl.chainId, common.HexToAddress(st.Address), st.Decimals, st.Symbol, st.Name)
		return
	}

	c := multicall.NewContract(address, abis.Get(erc20.ERC20ABI))
	calls := []*multicall.ContractCall{
		c.Call("decimals"),
		c.Call("symbol"),
		c.Call("name"),
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, results, err := tl.m.Aggregate(ctx, calls...)
	if err != nil {
		tl.logger.Error().Stringer("addr", address).Err(err).Msg("failed to locate token")
		return
	}
	decimals := results[0].(uint8)
	symbol := results[1].(string)
	name := results[2].(string)

	go func() {
		if err := tl.s.PersistToken(&storage.Token{Address: address.Hex(), Decimals: decimals, Symbol: symbol, Name: name}); err != nil {
			tl.logger.Error().Stringer("addr", address).Err(err).Msg("failed to persist token")
		}
	}()

	t = NewToken(tl.chainId, address, decimals, symbol, name)
	return
}

func (tl *onchainTokenLocator) MustLocate(address common.Address) (Token, error) {
	return tl.Locate(address)
}

type cachedTokenLocator struct {
	tl    TokenLocator
	nils  set.Set[common.Address]
	must  set.Set[common.Address]
	cache *cache.LoadableSimpleCache[common.Address, Token]
}

func (tl *cachedTokenLocator) Locate(address common.Address) (token Token, err error) {
	defer func() {
		if token == nil {
			if !tl.must.Has(address) {
				tl.nils.Add(address)
			}
		} else {
			tl.must.Remove(address)
		}
	}()

	if tl.nils.Has(address) {
		return nil, ErrTokenNotFound
	}
	token, err = tl.cache.Get(address)
	if err != nil {
		err = ErrTokenNotFound
	}
	return
}

func (tl *cachedTokenLocator) MustLocate(address common.Address) (token Token, err error) {
	defer func() {
		if token == nil {
			tl.must.Add(address)
		}
		tl.nils.Remove(address)
	}()

	token, err = tl.cache.Get(address)
	if err != nil {
		err = ErrTokenNotFound
	}
	return
}

func (tl *cachedTokenLocator) locate(address common.Address) (Token, error) {
	return tl.tl.Locate(address)
}

var tokenLocatorInstances = chain.NewChainInstances(func(chainId chain.ChainId) (TokenLocator, error) {
	tl := &cachedTokenLocator{
		tl: &onchainTokenLocator{
			chainId: chainId,
			s:       storage.StorageOfChain(chainId),
			m:       multicall.MulticallOfChain(chainId),
			logger:  chainId.Logger().With().Str("scope", "locator").Logger(),
		},
		nils: set.NewSyncMapSet[common.Address](),
		must: set.NewSyncMapSet[common.Address](),
	}
	tl.cache = cache.NewLoadableSimpleCache(tl.locate)
	return tl, nil
})

func TokenLocatorOfChain(chainId chain.ChainId) TokenLocator {
	return tokenLocatorInstances.InstanceOf(chainId)
}

func RegisterHook(chainId chain.ChainId, hooks ...func(Token) Token) {
	tl := TokenLocatorOfChain(chainId).(*cachedTokenLocator).tl.(*onchainTokenLocator)
	tl.hooks = append(tl.hooks, hooks...)
}
