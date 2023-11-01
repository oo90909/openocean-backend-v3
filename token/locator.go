package token

import (
	"backend.v3/abi/generated/erc20"
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type TokenLocator interface {
	Locate(address common.Address) (Token, error)
}

type onchainTokenLocator struct {
	chainId chain.ChainId
	c       *ethclient.Client
}

func (tl *onchainTokenLocator) Locate(address common.Address) (Token, error) {
	if tl.chainId.NativeAddress().Cmp(address) == 0 {
		return EtherOnChain(tl.chainId), nil
	}
	caller, err := erc20.NewERC20Caller(address, tl.c)
	if err != nil {
		return nil, err
	}
	// TODO using multicall
	opts := &bind.CallOpts{}
	decimals, err := caller.Decimals(opts)
	if err != nil {
		return nil, err
	}
	symbol, err := caller.Symbol(opts)
	if err != nil {
		return nil, err
	}
	name, err := caller.Name(opts)
	if err != nil {
		return nil, err
	}
	return NewToken(tl.chainId, address, decimals, symbol, name), nil
}

type cachedTokenLocator struct {
	cache *cache.LoadableSimpleCache[string, Token]
	tl    TokenLocator
}

func (tl *cachedTokenLocator) Locate(address common.Address) (Token, error) {
	return tl.cache.Get(address.Hex())
}

func (tl *cachedTokenLocator) locate(address string) (Token, error) {
	return tl.tl.Locate(common.HexToAddress(address))
}

var tokenLocatorInstances = chain.NewChainInstances[TokenLocator](func(chainId chain.ChainId) (TokenLocator, error) {
	tl := &cachedTokenLocator{tl: &onchainTokenLocator{chainId: chainId, c: chainId.RpcClient()}}
	tl.cache = cache.NewLoadableSimpleCache[string, Token](tl.locate)
	return tl, nil
})

func TokenLocatorOfChain(chainId chain.ChainId) TokenLocator {
	return tokenLocatorInstances.InstanceOf(chainId)
}
