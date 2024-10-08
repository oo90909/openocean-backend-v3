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

func (o *emptyOracle) PricesToUsd(tokens ...Token) []float64 {
	return make([]float64, len(tokens))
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
					address = t.Wrapped().Address()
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
				if price == nil || price.Uint64() == 0 || t.Decimals() > 18+o.usd.Decimals() {
					results[i] = 0
				} else {
					results[i], _ = new(big.Float).Quo(
						new(big.Float).SetInt(price),
						new(big.Float).SetInt(constants.BigPows[18+o.usd.Decimals()-t.Decimals()]),
					).Float64()
				}
				idx++
			}
		}
		return results
	}
	return make([]float64, len(tokens))
}

var usdTokens = map[chain.ChainId]Token{
	chain.Eth:  NewPartialToken(chain.Eth, common.HexToAddress("0xdac17f958d2ee523a2206206994597c13d831ec7"), 6),
	chain.Bsc:  NewPartialToken(chain.Bsc, common.HexToAddress("0x55d398326f99059fF775485246999027B3197955"), 18),
	chain.Base: NewPartialToken(chain.Base, common.HexToAddress("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"), 6),
	// chain.Arbitrum:  NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9"), 6),
	// chain.Polygon:   NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6),
	// chain.Avalanche: NewPartialToken(chain.Avalanche, common.HexToAddress("0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7"), 6),
	// chain.Optimism:  NewPartialToken(chain.Optimism, common.HexToAddress("0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85"), 6),
	// chain.Zksync:    NewPartialToken(chain.Zksync, common.HexToAddress("0x3355df6D4c9C3035724Fd0e3914dE96A5a83aaf4"), 6),
	// chain.Fantom:    NewPartialToken(chain.Fantom, common.HexToAddress("0x28a92dde19D9989F39A49905d7C9C2FAc7799bDf"), 6),
}

var oracleInstances = chain.NewChainInstances(func(chainId chain.ChainId) (Oracle, error) {
	conf, _ := config.Chain(chainId.Name())
	if conf.UseOffchainOracle {
		m := multicall.MulticallOfChain(chainId)
		return &offchainOracle{
			chainId: chainId,
			m:       m,
			mc:      multicall.NewContract(common.HexToAddress(conf.OffchainOracleContract), abis.Get(oracle.OffchainOracleABI)),
			usd:     usdTokens[chainId],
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
