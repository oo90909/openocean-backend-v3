package token

import (
	"fmt"
	"math/big"
	"strconv"
	"sync"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
)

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

	prices := make([]*big.Int, len(uncached))
	if config.Master() {
		prices = o.oracle.PricesToNative(uncached...)
	}
	idx := 0
	results := make([]*big.Int, len(tokens))
	for i, t := range tokens {
		if uncachedSet.Has(t.Address()) {
			price := prices[idx]
			if price == nil {
				price = constants.BigZero
			}
			if ok := o.pricesToNative.CompareAndSwap(t.Address(), constants.BigNegOne, price); ok && config.Master() {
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
	uncached := make([]Token, 0)
	if len(tokens) > 0 {
		fields := make([]string, len(tokens))
		for i, t := range tokens {
			fields[i] = t.Address().Hex()
		}
		results, _ := rdb.GetMultiFromHash(key, fields...)
		for i, result := range results {
			if s, ok := result.(string); ok && s != "" && s != "0" {
				price, _ := new(big.Int).SetString(s, 10)
				o.pricesToNative.Store(tokens[i].Address(), price)
			} else {
				uncached = append(uncached, tokens[i])
			}
		}
	}
	return uncached
}

func (o *cachedOracle) PricesToUsd(tokens ...Token) []float64 {
	uncached := make([]Token, 0)
	for _, t := range tokens {
		if _, loaded := o.pricesToUsd.LoadOrStore(t.Address(), float64(-1)); !loaded {
			uncached = append(uncached, t)
		}
	}

	key := fmt.Sprintf("oracle:%d:usd", o.ChainId())
	uncached = o.pricesToUsdUncachedInRedis(key, uncached...)
	uncachedSet := set.NewMapSet[common.Address]()
	for _, t := range uncached {
		uncachedSet.Add(t.Address())
	}

	prices := make([]float64, len(uncached))
	if config.Master() {
		prices = o.oracle.PricesToUsd(uncached...)
	}
	idx := 0
	results := make([]float64, len(tokens))
	for i, t := range tokens {
		if uncachedSet.Has(t.Address()) {
			price := prices[idx]
			if ok := o.pricesToUsd.CompareAndSwap(t.Address(), float64(-1), price); ok && config.Master() {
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
	uncached := make([]Token, 0)
	if len(tokens) > 0 {
		fields := make([]string, len(tokens))
		for i, t := range tokens {
			fields[i] = t.Address().Hex()
		}
		results, _ := rdb.GetMultiFromHash(key, fields...)
		for i, result := range results {
			if s, ok := result.(string); ok && s != "" {
				price, _ := strconv.ParseFloat(s, 64)
				o.pricesToUsd.Store(tokens[i].Address(), price)
			} else {
				uncached = append(uncached, tokens[i])
			}
		}
	}
	return uncached
}

func (o *cachedOracle) syncPrices() *cachedOracle {
	o.syncPricesToNative()
	o.syncPricesToUsd()
	return o
}

const syncLimit = 50

func (o *cachedOracle) syncPricesToNative() {
	key := fmt.Sprintf("oracle:%d:native", o.ChainId())
	if config.Master() {
		go o.syncPricesToNativeWith(5*time.Minute, func(tokens []Token) {
			prices := o.oracle.PricesToNative(tokens...)
			values := make(map[string]any)
			for i, t := range tokens {
				price := prices[i]
				if price != nil {
					o.pricesToNative.Store(t.Address(), price)
					values[t.Address().Hex()] = price.String()
				}
			}
			rdb.AddMultiToHash(key, values)
		})
	} else {
		go o.syncPricesToNativeWith(time.Minute, func(tokens []Token) {
			o.pricesToNativeUncachedInRedis(key, tokens...)
		})
	}
}

func (o *cachedOracle) syncPricesToNativeWith(tick time.Duration, syncer func([]Token)) {
	ticker := time.NewTicker(tick)
	tl := TokenLocatorOfChain(o.ChainId())
	limit := syncLimit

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
	key := fmt.Sprintf("oracle:%d:usd", o.ChainId())
	if config.Master() {
		go o.syncPricesToUsdWith(5*time.Minute, func(tokens []Token) {
			prices := o.oracle.PricesToUsd(tokens...)
			values := make(map[string]any)
			for i, t := range tokens {
				price := prices[i]
				if price == 0 {
					price = o.priceToUsd(t)
				}
				o.pricesToUsd.Store(t.Address(), price)
				values[t.Address().Hex()] = price
			}
			rdb.AddMultiToHash(key, values)
		})
	} else {
		go o.syncPricesToUsdWith(time.Minute, func(tokens []Token) {
			o.pricesToUsdUncachedInRedis(key, tokens...)
		})
	}
}

func (o *cachedOracle) syncPricesToUsdWith(tick time.Duration, syncer func([]Token)) {
	ticker := time.NewTicker(tick)
	tl := TokenLocatorOfChain(o.ChainId())
	limit := syncLimit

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

func (o *cachedOracle) priceToUsd(t Token) float64 {
	v, ok := o.pricesToUsd.Load(EtherOnChain(o.ChainId()).Address())
	if !ok || v.(float64) == 0 {
		return 0
	}
	price := v.(float64)
	v, ok = o.pricesToNative.Load(t.Address())
	if !ok || constants.BigZero.Cmp(v.(*big.Int)) == 0 {
		return 0
	}
	p, _ := new(big.Float).Quo(
		new(big.Float).SetInt(constants.BigPows[18]),
		new(big.Float).SetInt(v.(*big.Int)),
	).Float64()
	price *= p
	return price
}

func CachedOracle(oracle Oracle) Oracle {
	if _, ok := oracle.(*emptyOracle); ok {
		// no need to cache empty oracle
		return oracle
	}
	o := &cachedOracle{oracle: oracle}
	return o.syncPrices()
}
