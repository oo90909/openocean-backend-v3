package token

import (
	"fmt"
	"sync"

	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

type Token interface {
	Native() bool

	ChainId() chain.ChainId
	Decimals() uint8
	Symbol() string
	Name() string
	Address() common.Address
	Hex() string

	SortsBefore(Token) bool
	Equals(Token) bool
	Wrapped() Token

	Blank() bool
	Stable() bool
}

type token struct {
	chainId  chain.ChainId
	address  common.Address
	hex      string
	decimals uint8
	symbol   string
	name     string
	id       int64
}

var blankToken Token = &token{}

func (t *token) Native() bool {
	return false
}

func (t *token) ChainId() chain.ChainId {
	return t.chainId
}

func (t *token) Decimals() uint8 {
	return t.decimals
}

func (t *token) Symbol() string {
	return t.symbol
}

func (t *token) Name() string {
	return t.name
}

func (t *token) Address() common.Address {
	return t.address
}

func (t *token) Hex() string {
	return t.hex
}

func (t *token) SortsBefore(other Token) bool {
	return t.address.Cmp(other.Address()) < 0
}

func (t *token) Equals(other Token) bool {
	if other == nil {
		return false
	}
	if t == other {
		return true
	}
	return t.chainId == other.ChainId() && t.address == other.Address()
}

func (t *token) Wrapped() Token {
	return nil
}

func (t *token) Blank() bool {
	return t.Equals(blankToken)
}

func (t *token) Stable() bool {
	return stableTokens.Has(t.symbol)
}

func (t *token) GraphId() int64 {
	return t.id
}

func (t *token) SetGraphId(id int64) {
	t.id = id
}

func NewToken(chainId chain.ChainId, address common.Address, decimals uint8, symbol string, name string) Token {
	return &token{
		chainId:  chainId,
		address:  address,
		hex:      address.Hex(),
		decimals: decimals,
		symbol:   symbol,
		name:     name,
	}
}

func NewPartialToken(chainId chain.ChainId, address common.Address, decimals uint8) Token {
	return NewToken(chainId, address, decimals, "", "")
}

func BlankToken() Token {
	return blankToken
}

var tokenCache sync.Map

func NewCachedToken(chainId chain.ChainId, address common.Address, decimals uint8, symbol string, name string) Token {
	key := fmt.Sprintf("%d-%s", chainId, address)
	if cached, ok := tokenCache.Load(key); ok {
		return cached.(*token)
	}
	stored, _ := tokenCache.LoadOrStore(key, NewToken(chainId, address, decimals, symbol, name))
	return stored.(*token)
}

func NewCachedTokenFunc(chainId chain.ChainId, address common.Address, f func() Token) Token {
	key := fmt.Sprintf("%d-%s", chainId, address)
	if cached, ok := tokenCache.Load(key); ok {
		return cached.(*token)
	}
	stored, _ := tokenCache.LoadOrStore(key, f())
	return stored.(Token)
}
