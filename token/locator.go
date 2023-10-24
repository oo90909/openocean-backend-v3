package token

import (
	"bytes"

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

type tokenLocator struct {
	chainId chain.ChainId
	cache   *cache.LoadableSimpleCache[string, Token]
	c       *ethclient.Client
}

func (tl *tokenLocator) Locate(address common.Address) (Token, error) {
	if bytes.Equal(tl.chainId.NativeAddress().Bytes(), address[:]) {
		return EtherOnChain(tl.chainId), nil
	}
	return tl.cache.Get(address.Hex())
}

func (tl *tokenLocator) locate(address string) (Token, error) {
	token, err := tl.findInDatabase(address)
	if err != nil {
		// TODO log(err)
	}
	if token != nil {
		return token, nil
	}
	return tl.findOnChain(address)
}

func (tl *tokenLocator) findInDatabase(address string) (Token, error) {
	return nil, nil // TODO
}

func (tl *tokenLocator) findOnChain(addr string) (Token, error) {
	address := common.HexToAddress(addr)
	caller, err := erc20.NewERC20Caller(address, tl.c)
	if err != nil {
		return nil, err
	}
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

var tokenLocatorInstances = chain.NewChainInstances[TokenLocator](func(chainId chain.ChainId) (TokenLocator, error) {
	tl := &tokenLocator{chainId: chainId, c: chainId.RpcClient()}
	tl.cache = cache.NewLoadableSimpleCache[string, Token](tl.locate)
	return tl, nil
})

func TokenLocatorOfChain(chainId chain.ChainId) TokenLocator {
	return tokenLocatorInstances.InstanceOf(chainId)
}
