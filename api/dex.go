package api

import (
	"math/big"
	"slices"

	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol/name"
	"backend.v3/trade"
)

type Dex struct {
	code     name.ProtocolName
	showable bool
	fixed    bool
}

type IndexedDex struct {
	Index int               `json:"index"`
	Code  name.ProtocolName `json:"code"`
	Name  string            `json:"name"`
}

var dexesOfChain map[chain.ChainId][]Dex = map[chain.ChainId][]Dex{
	chain.Eth: {
		{code: name.UniswapV2, showable: true},
		{code: name.SushiSwap, showable: true},
		{code: name.Weth, showable: false, fixed: true},
		{},                                  // Aave
		{code: name.AaveV2, showable: true}, // AaveV2
		{code: name.UniswapV3, showable: true},
		{code: name.Curve, showable: true},
		{},                                     // BalancerV2
		{code: name.KyberSwap, showable: true}, // KyberSwap
		{code: name.ShibaSwap, showable: true},
		{code: name.DodoV2, showable: true},
		{},
		{code: name.DeFiSwap, showable: true},
		{},
		{},
		{code: name.Swapr, showable: true},
		{code: name.InnoswapEth, showable: false},
		{},
		{code: name.ClipperRfq, showable: true},
		{},
		{},
		{},
		{},
		{},
		{},
		{},
		{},
		{code: name.Frax, showable: true},
		{code: name.Verse, showable: true},
		{code: name.PancakeV2Eth, showable: true},
		{},
		{code: name.KyberElastic, showable: true},
		{},
		{},
		{},
		{},
		{code: name.DodoV1, showable: true},
		{},
		{code: name.AaveV3, showable: true},
		{code: name.Solidly, showable: true},
		{code: name.PancakeV3Eth, showable: true},
		{code: name.BalancerV1, showable: true},
		{code: name.ApeswapEth, showable: true},
		{code: name.MaverickV2, showable: true},
		{code: name.BancorCarbon, showable: true},
		{code: name.Wombat, showable: true},
	},
}

var disabledOfChain map[chain.ChainId][]name.ProtocolName = map[chain.ChainId][]name.ProtocolName{
	chain.Eth: {},
}

func ShowableDexes(chainId chain.ChainId) []IndexedDex {
	dexes, ok := dexesOfChain[chainId]
	if !ok {
		panic(chain.UnsupportedChainError(chainId))
	}
	disabled := disabledOfChain[chainId]
	result := make([]IndexedDex, 0, len(dexes)-len(disabled))
	for i, dex := range dexes {
		if dex.showable && !slices.Contains(disabled, dex.code) {
			result = append(result, IndexedDex{
				Index: i,
				Code:  dex.code,
				Name:  string(dex.code),
			})
		}
	}
	return result
}

func DisabledDexes(chainId chain.ChainId, indices []int) set.Set[name.ProtocolName] {
	return findDexes(chainId, func(i int, dex Dex) bool {
		return !dex.fixed && slices.Contains(indices, i)
	})
}

func DisabledDexesWithEnabled(chainId chain.ChainId, indices []int) set.Set[name.ProtocolName] {
	return findDexes(chainId, func(i int, dex Dex) bool {
		return !dex.fixed && !slices.Contains(indices, i)
	})
}

func findDexes(chainId chain.ChainId, predicate func(i int, dex Dex) bool) set.Set[name.ProtocolName] {
	dexes, ok := dexesOfChain[chainId]
	if !ok {
		panic(chain.UnsupportedChainError(chainId))
	}
	names := set.NewMapSet[name.ProtocolName]()
	for i, dex := range dexes {
		if predicate(i, dex) {
			names.Add(dex.code)
		}
	}
	return names
}

func DexOutputs(chainId chain.ChainId, outputs map[string]*big.Int) []trade.DexOutput {
	dexes := ShowableDexes(chainId)
	result := make([]trade.DexOutput, len(dexes))
	for i, dex := range dexes {
		if output, ok := outputs[dex.Name]; ok {
			result[i] = trade.DexOutput{
				Index:  dex.Index,
				Code:   dex.Name,
				Amount: output.String(),
			}
		} else {
			result[i] = trade.DexOutput{
				Index:  dex.Index,
				Code:   dex.Name,
				Amount: "0",
			}
		}
	}
	return result
}
