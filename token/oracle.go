package token

import (
	"fmt"
	"math/big"
	"strconv"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/oracle"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
)

type Oracle interface {
	ChainId() chain.ChainId

	PricesToNative(...Token) []*big.Int

	PricesToUsd(...Token) []float64
}

type offchainOracle struct {
	chainId chain.ChainId
	m       *multicall.Multicall
	mc      *multicall.Contract
	usd     Token
}

func (o *offchainOracle) ChainId() chain.ChainId {
	return o.chainId
}

func (o *offchainOracle) PricesToNative(tokens ...Token) []*big.Int {
	if len(tokens) > 0 {
		native := EtherOnChain(o.chainId)
		wrapper := native.Wrapped()
		calls := make([]*multicall.ContractCall, 0, len(tokens))
		for _, t := range tokens {
			if !t.Equals(native) && !t.Equals(wrapper) {
				calls = append(calls, o.mc.Call("getRateToEth", t.Address(), false))
			}
		}
		prices := multicall.Aggregate(o.m, calls...)

		idx := 0
		results := make([]*big.Int, len(tokens))
		for i, t := range tokens {
			if t.Equals(native) || t.Equals(wrapper) {
				results[i] = new(big.Int).Set(constants.BigPows[18])
			} else {
				price, _ := prices[idx].(*big.Int) // should be safe
				if price == nil || price.Cmp(constants.BigZero) == 0 {
					results[i] = constants.BigZero
				} else {
					results[i] = price.Div(constants.BigPows[36], price)
				}
				idx++
			}
		}

		return results
	}
	return make([]*big.Int, 0)
}

func (o *offchainOracle) PricesToUsd(tokens ...Token) []float64 {
	if o.usd != nil && len(tokens) > 0 {
		calls := make([]*multicall.ContractCall, 0, len(tokens))
		for _, t := range tokens {
			if !t.Equals(o.usd) {
				var address common.Address
				if t.Native() {
					address = constants.ZeroAddress
				} else {
					address = t.Address()
				}
				calls = append(calls, o.mc.Call("getRate", address, o.usd.Address(), false))
			}
		}
		prices := multicall.Aggregate(o.m, calls...)

		idx := 0
		results := make([]float64, len(tokens))
		for i, t := range tokens {
			if t.Equals(o.usd) {
				results[i] = 1
			} else {
				price, _ := prices[idx].(*big.Int)
				if price == nil || price.Uint64() == 0 {
					results[i] = 0
				} else {
					results[i], _ = new(big.Float).Quo(
						new(big.Float).SetInt(price),
						new(big.Float).SetInt(constants.BigPows[o.usd.Decimals()]),
					).Float64()
				}
				idx++
			}
		}
		return results
	}
	return make([]float64, len(tokens))
}

func NewOffchainOracle(chainId chain.ChainId, m *multicall.Multicall) Oracle {
	conf, _ := config.Chain(chainId.ConfigPrefix())
	return &offchainOracle{
		chainId: chainId,
		m:       m,
		mc:      multicall.NewContract(common.HexToAddress(conf.OffchainOracleContract), abis.Get(oracle.OffchainOracleABI)),
	}
}

type cachedOracle struct {
	pricesToNative sync.Map
	pricesToUsd    sync.Map
	oracle         Oracle
}

func (o *cachedOracle) ChainId() chain.ChainId {
	return o.oracle.ChainId()
}

func (o *cachedOracle) PricesToNative(tokens ...Token) []*big.Int {
	uncached := make([]Token, 0)
	for _, t := range tokens {
		if _, loaded := o.pricesToNative.LoadOrStore(t.Address(), constants.BigNegOne); !loaded {
			uncached = append(uncached, t)
		}
	}

	key := fmt.Sprintf("oracle:%d:native", o.ChainId())
	uncached = o.pricesToNativeUncachedInRedis(key, uncached...)
	uncachedSet := set.NewMapSet[common.Address]()
	for _, t := range uncached {
		uncachedSet.Add(t.Address())
	}

	prices := o.oracle.PricesToNative(uncached...)
	idx := 0
	results := make([]*big.Int, len(tokens))
	for i, t := range tokens {
		if uncachedSet.Has(t.Address()) {
			price := prices[idx]
			if ok := o.pricesToNative.CompareAndSwap(t.Address(), constants.BigNegOne, price); ok {
				rdb.AddToHash(key, t.Address().Hex(), price.String())
			}
			results[i] = price
			idx++
		} else {
			cached, _ := o.pricesToNative.Load(t.Address())
			price := cached.(*big.Int)
			if constants.BigNegOne.Cmp(price) == 0 {
				price = constants.BigZero
			}
			results[i] = price
		}
	}
	return results
}

func (o *cachedOracle) pricesToNativeUncachedInRedis(key string, tokens ...Token) []Token {
	fields := make([]string, len(tokens))
	for i, t := range tokens {
		fields[i] = t.Address().Hex()
	}
	results, _ := rdb.GetMultiFromHash(key, fields...)
	uncached := make([]Token, 0)
	for i, result := range results {
		if s, ok := result.(string); ok && s != "" && s != "0" {
			price, _ := new(big.Int).SetString(s, 10)
			o.pricesToNative.Store(tokens[i].Address(), price)
		} else {
			uncached = append(uncached, tokens[i])
		}
	}
	return uncached
}

func (o *cachedOracle) PricesToUsd(tokens ...Token) []float64 {
	uncached := make([]Token, 0)
	for _, t := range tokens {
		if _, loaded := o.pricesToUsd.LoadOrStore(t.Address(), -1); !loaded {
			uncached = append(uncached, t)
		}
	}

	key := fmt.Sprintf("oracle:%d:usd", o.ChainId())
	uncached = o.pricesToUsdUncachedInRedis(key, uncached...)
	uncachedSet := set.NewMapSet[common.Address]()
	for _, t := range uncached {
		uncachedSet.Add(t.Address())
	}

	prices := o.oracle.PricesToUsd(uncached...)
	idx := 0
	results := make([]float64, len(tokens))
	for i, t := range tokens {
		if uncachedSet.Has(t.Address()) {
			price := prices[idx]
			if ok := o.pricesToUsd.CompareAndSwap(t.Address(), -1, price); ok {
				rdb.AddToHash(key, t.Address().Hex(), price)
			}
			results[i] = price
			idx++
		} else {
			cached, _ := o.pricesToUsd.Load(t.Address())
			price := cached.(float64)
			if price == -1 {
				price = 0
			}
			results[i] = price
		}
	}
	return results
}

func (o *cachedOracle) pricesToUsdUncachedInRedis(key string, tokens ...Token) []Token {
	fields := make([]string, len(tokens))
	for i, t := range tokens {
		fields[i] = t.Address().Hex()
	}
	results, _ := rdb.GetMultiFromHash(key, fields...)
	uncached := make([]Token, 0)
	for i, result := range results {
		if s, ok := result.(string); ok && s != "" {
			price, _ := strconv.ParseFloat(s, 64)
			o.pricesToUsd.Store(tokens[i].Address(), price)
		} else {
			uncached = append(uncached, tokens[i])
		}
	}
	return uncached
}

func (o *cachedOracle) syncPrices() *cachedOracle {
	go o.syncPricesToNative()
	go o.syncPricesToUsd()
	return o
}

func (o *cachedOracle) syncPricesToNative() {
	ticker := time.NewTicker(10 * time.Minute)
	tl := TokenLocatorOfChain(o.ChainId())
	limit := 50 // TODO configurable?

	var syncer = func(tokens []Token) {
		prices := o.oracle.PricesToNative(tokens...)
		values := make(map[string]any)
		for i, t := range tokens {
			price := prices[i]
			if price != nil {
				o.pricesToNative.Store(t.Address(), price)
				values[t.Address().Hex()] = price.String()
			}
		}
		rdb.AddMultiToHash(fmt.Sprintf("oracle:%d:native", o.ChainId()), values)
	}

	for {
		<-ticker.C

		tokens := make([]Token, 0, limit)
		o.pricesToNative.Range(func(key, _ any) bool {
			if token, err := tl.Locate(key.(common.Address)); err == nil {
				tokens = append(tokens, token)
			}
			if len(tokens) == limit {
				syncer(tokens)
				tokens = make([]Token, 0, limit)
			}
			return true
		})
		syncer(tokens)
	}
}

func (o *cachedOracle) syncPricesToUsd() {
	ticker := time.NewTicker(10 * time.Minute)
	tl := TokenLocatorOfChain(o.ChainId())
	limit := 50 // TODO configurable?

	var syncer = func(tokens []Token) {
		prices := o.oracle.PricesToUsd(tokens...)
		values := make(map[string]any)
		for i, t := range tokens {
			price := prices[i]
			o.pricesToUsd.Store(t.Address(), price)
			values[t.Address().Hex()] = price
		}
		rdb.AddMultiToHash(fmt.Sprintf("oracle:%d:usd", o.ChainId()), values)
	}

	for {
		<-ticker.C

		tokens := make([]Token, 0, limit)
		o.pricesToUsd.Range(func(key, _ any) bool {
			if token, err := tl.Locate(key.(common.Address)); err == nil {
				tokens = append(tokens, token)
			}
			if len(tokens) == limit {
				syncer(tokens)
				tokens = make([]Token, 0, limit)
			}
			return true
		})
		syncer(tokens)
	}
}

func NewCachedOracle(oracle Oracle) Oracle {
	o := &cachedOracle{oracle: oracle}
	return o.syncPrices()
}
