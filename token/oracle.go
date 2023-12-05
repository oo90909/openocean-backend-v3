package token

import (
	"math/big"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/oracle"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
)

type Oracle interface {
	PricesToNative(...Token) []*big.Int

	PricesToUsd(...Token) []float64
}

type offchainOracle struct {
	chainId chain.ChainId
	m       *multicall.Multicall
	mc      *multicall.Contract
	usd     Token
}

func (o *offchainOracle) PricesToNative(tokens ...Token) []*big.Int {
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
			price := prices[idx].(*big.Int) // should be safe
			if price == nil || price.Uint64() == 0 {
				results[i] = constants.BigZero
			} else {
				results[i] = price.Div(constants.BigPows[36], price)
			}
			idx++
		}
	}

	return results
}

func (o *offchainOracle) PricesToUsd(tokens ...Token) []float64 {
	if o.usd != nil {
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
				price := prices[idx].(*big.Int)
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
	return &offchainOracle{
		chainId: chainId,
		m:       m,
		mc:      multicall.NewContract(common.HexToAddress("0x0AdDd25a91563696D8567Df78D5A01C9a991F9B8"), abis.Get(oracle.OffchainOracleABI)),
	}
}

type cachedOracle struct {
	pricesToNative sync.Map
	pricesToUsd    sync.Map
	oracle         Oracle
}

func (o *cachedOracle) PricesToNative(tokens ...Token) []*big.Int {
	uncached := make([]Token, 0)
	uncachedSet := set.NewMapSet[common.Address]()
	for _, t := range tokens {
		if _, loaded := o.pricesToNative.LoadOrStore(t.Address(), constants.BigNegOne); !loaded {
			uncached = append(uncached, t)
			uncachedSet.Add(t.Address())
		}
	}
	prices := o.oracle.PricesToNative(uncached...)
	idx := 0
	results := make([]*big.Int, len(tokens))
	for i, t := range tokens {
		if uncachedSet.Has(t.Address()) {
			price := prices[idx]
			o.pricesToNative.CompareAndSwap(t.Address(), constants.BigNegOne, price)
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

func (o *cachedOracle) PricesToUsd(tokens ...Token) []float64 {
	uncached := make([]Token, 0)
	uncachedSet := set.NewMapSet[common.Address]()
	for _, t := range tokens {
		if _, loaded := o.pricesToUsd.LoadOrStore(t.Address(), -1); !loaded {
			uncached = append(uncached, t)
			uncachedSet.Add(t.Address())
		}
	}
	prices := o.oracle.PricesToUsd(uncached...)
	idx := 0
	results := make([]float64, len(tokens))
	for i, t := range tokens {
		if uncachedSet.Has(t.Address()) {
			price := prices[idx]
			o.pricesToUsd.CompareAndSwap(t.Address(), -1, price)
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

func NewCachedOracle(oracle Oracle) Oracle {
	return &cachedOracle{oracle: oracle}
}
