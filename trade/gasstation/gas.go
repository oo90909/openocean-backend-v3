package gasstation

import (
	_ "embed"
	"encoding/json"
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/protocol"
)

//go:embed gas.json
var data []byte

var (
	chainGases map[string]map[string]any

	baseGases = map[chain.ChainId]int{
		chain.Polygon: 62749,
	}
)

func Base(chainId chain.ChainId) (*big.Int, bool) {
	gas, ok := baseGases[chainId]
	if !ok {
		return nil, false
	}
	return big.NewInt(int64(gas)), true
}

func Get(p protocol.Protocol) (*big.Int, bool) {
	chainId := p.ChainId()
	base, ok := baseGases[chainId]
	if !ok {
		return nil, false
	}
	gases, ok := chainGases[chainId.Name()]
	if !ok {
		return nil, false
	}
	gas, ok := gases[p.Name()]
	if !ok {
		return nil, false
	}
	return big.NewInt(int64(cast(gas) - base)), true
}

func GetOrDefault(p protocol.Protocol, gas uint64) *big.Int {
	if gas, ok := Get(p); ok {
		return gas
	}
	return new(big.Int).SetUint64(gas)
}

func GetInSlice(p protocol.Protocol, i int) (*big.Int, bool) {
	chainId := p.ChainId()
	base, ok := baseGases[chainId]
	if !ok {
		return nil, false
	}
	gases, ok := chainGases[chainId.Name()]
	if !ok {
		return nil, false
	}
	gas := gases[p.Name()].([]any)
	return big.NewInt(int64(cast(gas[i]) - base)), true
}

func GetInSliceOrDefault(p protocol.Protocol, i int, gas uint64) *big.Int {
	if gas, ok := GetInSlice(p, i); ok {
		return gas
	}
	return new(big.Int).SetUint64(gas)
}

func cast(gas any) int {
	return int(gas.(float64))
}

func init() {
	if err := json.Unmarshal(data, &chainGases); err != nil {
		panic(err)
	}
}
