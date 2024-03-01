package chain

import (
	"fmt"
	"strconv"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ChainId uint

const (
	Eth      ChainId = 1
	Bsc      ChainId = 56
	Polygon  ChainId = 137
	Arbitrum ChainId = 42161
)

var all = []ChainId{
	Eth,
	Bsc,
	Polygon,
	Arbitrum,
}
var All set.Set[ChainId]

func UnsupportedChainError(chainId ChainId) error {
	return fmt.Errorf("unsupported chain %d", chainId)
}

func Assert(chainId, expect ChainId) {
	if chainId != expect {
		panic(UnsupportedChainError(chainId))
	}
}

var (
	configPrefixes = map[ChainId]string{
		Eth:      "eth",
		Bsc:      "bsc",
		Polygon:  "polygon",
		Arbitrum: "arbitrum",
	}
	multicallContracts = map[ChainId]string{
		Eth:      "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696",
		Bsc:      "0xed386Fe855C1EFf2f843B910923Dd8846E45C5A4",
		Polygon:  "0x275617327c958bD06b5D6b871E7f491D76113dd8",
		Arbitrum: "0x80C7DD17B01855a6D2347444a0FCC36136a314de",
	}
)

func ParseChainId(value string) (ChainId, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	chainId := ChainId(parsed)
	if !All.Has(chainId) {
		return 0, UnsupportedChainError(chainId)
	}
	return chainId, nil
}

func (c ChainId) String() string {
	return strconv.Itoa(int(c))
}

func (c ChainId) ConfigPrefix() string {
	if prefix, ok := configPrefixes[c]; ok {
		return prefix
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) MulticallContract() common.Address {
	if contract, ok := multicallContracts[c]; ok {
		return common.HexToAddress(contract)
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) NativeAddress() common.Address {
	switch c {
	case Eth, Bsc, Arbitrum:
		return constants.EthAddress
	case Polygon:
		return constants.MaticAddress
	default:
		return constants.ZeroAddress
	}
}

func (c ChainId) WsUrl() string {
	if chain, ok := config.Chain(c.ConfigPrefix()); ok {
		return chain.WsUrl
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) RpcUrl() string {
	if chain, ok := config.Chain(c.ConfigPrefix()); ok {
		return chain.RpcUrl
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) CollaborateRpcUrls() []string {
	if chain, ok := config.Chain(c.ConfigPrefix()); ok {
		return chain.CollaborateRpcUrls
	}
	panic(UnsupportedChainError(c))
}

var wsClientInstances = NewChainInstances[*ethclient.Client](func(chainId ChainId) (*ethclient.Client, error) {
	ctx, cancel := config.RpcContext()
	defer cancel()
	return ethclient.DialContext(ctx, chainId.WsUrl())
})

func (c ChainId) WsClient() *ethclient.Client {
	return wsClientInstances.InstanceOf(c)
}

var rpcClientInstances = NewChainInstances[*ethclient.Client](func(chainId ChainId) (*ethclient.Client, error) {
	return ethclient.Dial(chainId.RpcUrl())
})

func (c ChainId) RpcClient() *ethclient.Client {
	return rpcClientInstances.InstanceOf(c)
}

var collaborateRpcClientsInstances = NewChainInstances[[]*ethclient.Client](func(chainId ChainId) ([]*ethclient.Client, error) {
	urls := chainId.CollaborateRpcUrls()
	clients := make([]*ethclient.Client, len(urls))
	for i, url := range urls {
		clients[i], _ = ethclient.Dial(url)
	}
	return clients, nil
})

func (c ChainId) CollaborateRpcClients() []*ethclient.Client {
	return collaborateRpcClientsInstances.InstanceOf(c)
}

func init() {
	All = set.NewMapSet[ChainId]()
	for _, id := range all {
		All.Add(id)
	}
}
