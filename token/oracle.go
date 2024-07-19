package token

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/oracle"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/multicall"
	"github.com/ethereum/go-ethereum/common"
)

type Oracle interface {
	ChainId() chain.ChainId

	PricesToNative(...Token) []*big.Int

	PricesToUsd(...Token) []float64
}

type emptyOracle struct {
	chainId chain.ChainId
}

func (o *emptyOracle) ChainId() chain.ChainId {
	return o.chainId
}

func (o *emptyOracle) PricesToNative(...Token) []*big.Int {
	return nil
}

func (o *emptyOracle) PricesToUsd(...Token) []float64 {
	return nil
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

var oracleInstances = chain.NewChainInstances(func(chainId chain.ChainId) (Oracle, error) {
	conf, _ := config.Chain(chainId.Name())
	if conf.UseOffchainOracle {
		m := multicall.MulticallOfChain(chainId)
		return &offchainOracle{
			chainId: chainId,
			m:       m,
			mc:      multicall.NewContract(common.HexToAddress(conf.OffchainOracleContract), abis.Get(oracle.OffchainOracleABI)),
		}, nil
	}
	if _, ok := coinGeckoConfigs[chainId]; ok {
		return newCoinGeckoOracle(chainId), nil
	}
	return &emptyOracle{chainId: chainId}, nil
})

func OracleOfChain(chainId chain.ChainId) Oracle {
	return oracleInstances.InstanceOf(chainId)
}
