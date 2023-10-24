package route

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"backend.v3/token"
)

type Oracle interface {
	PricesToNative(...token.Token) []*big.Int

	PricesToUsd(...token.Token) []float64
}

type offchainOracle struct {
	chainId chain.ChainId
	m       *multicall.Multicall
	mc      *multicall.Contract
}

func (o *offchainOracle) PricesToNative(tokens ...token.Token) []*big.Int {
	native := token.EtherOnChain(o.chainId)
	wrapped := native.Wrapped()
	calls := make([]*multicall.ContractCall, 0, len(tokens))
	for _, t := range tokens {
		if !t.Equals(native) && !t.Equals(wrapped) {
			calls = append(calls, o.mc.Call("getRateToEth", t.Address(), false))
		}
	}
	prices := multicall.Aggregate(o.m, calls...)

	idx := 0
	results := make([]*big.Int, len(tokens))
	for i, t := range tokens {
		if t.Equals(native) || t.Equals(wrapped) {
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

func (o *offchainOracle) PricesToUsd(tokens ...token.Token) []float64 {
	return make([]float64, len(tokens)) // TOOD
}
