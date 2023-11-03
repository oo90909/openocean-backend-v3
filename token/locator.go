package token

import (
	"context"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
)

type TokenLocator interface {
	Locate(address common.Address) (Token, error)
}

type onchainTokenLocator struct {
	chainId chain.ChainId
	m       *multicall.Multicall
}

func (tl *onchainTokenLocator) Locate(address common.Address) (Token, error) {
	if tl.chainId.NativeAddress().Cmp(address) == 0 {
		return EtherOnChain(tl.chainId), nil
	}

	c := multicall.NewContract(address, abis.Get(erc20.ERC20ABI))
	calls := []*multicall.ContractCall{
		c.Call("decimals"),
		c.Call("symbol"),
		c.Call("name"),
	}
	_, results, err := tl.m.Aggregate(context.Background(), calls...)
	if err != nil {
		// TODO logging error
		return nil, err
	}
	decimals := results[0].(uint8)
	symbol := results[1].(string)
	name := results[2].(string)

	return NewToken(tl.chainId, address, decimals, symbol, name), nil
}

type cachedTokenLocator struct {
	tl    TokenLocator
	nils  set.Set[string]
	cache *cache.LoadableSimpleCache[string, Token]
}

func (tl *cachedTokenLocator) Locate(address common.Address) (Token, error) {
	addr := address.Hex()
	if tl.nils.Has(addr) {
		return nil, nil
	}
	token, _ := tl.cache.Get(addr)
	if token == nil {
		tl.nils.Add(addr)
		return nil, nil
	}
	return token, nil
}

func (tl *cachedTokenLocator) locate(address string) (Token, error) {
	return tl.tl.Locate(common.HexToAddress(address))
}

var tokenLocatorInstances = chain.NewChainInstances[TokenLocator](func(chainId chain.ChainId) (TokenLocator, error) {
	tl := &cachedTokenLocator{
		tl:   &onchainTokenLocator{chainId: chainId, m: multicall.MulticallOfChain(chainId)},
		nils: set.NewSyncMapSet[string](),
	}
	tl.cache = cache.NewLoadableSimpleCache[string, Token](tl.locate)
	return tl, nil
})

func TokenLocatorOfChain(chainId chain.ChainId) TokenLocator {
	return tokenLocatorInstances.InstanceOf(chainId)
}
