package token

import (
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	"github.com/ethereum/go-ethereum/ethclient"
)

type TokenLocator struct {
	ChainId chain.ChainId

	cache *cache.LoadableSimpleCache[string, Token]
	c     *ethclient.Client
}

var tokenLocatorInstances = chain.NewChainSingletons[*TokenLocator](func(chainId chain.ChainId) (*TokenLocator, error) {
	return nil, nil
})

func TokenLocatorOf(chainId chain.ChainId) *TokenLocator {
	return tokenLocatorInstances.InstanceOf(chainId)
}
