package chain

import (
	"fmt"

	"backend.v3/config"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ChainId uint

const (
	EthChainId     ChainId = 1
	BscChainId     ChainId = 56
	PolygonChainId ChainId = 137
)

var (
	EthAddress   = common.HexToAddress("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	ZeroAddress  = common.HexToAddress("0x0000000000000000000000000000000000000000")
	MaticAddress = common.HexToAddress("0x0000000000000000000000000000000000001010")
)

func unsupportedChainError(chainId ChainId) error {
	return fmt.Errorf("unsupported chain %d", chainId)
}

var (
	configPrefixes = map[ChainId]string{
		EthChainId:     "eth",
		BscChainId:     "bsc",
		PolygonChainId: "polygon",
	}
	multicallContracts = map[ChainId]string{
		EthChainId:     "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696",
		BscChainId:     "0xed386Fe855C1EFf2f843B910923Dd8846E45C5A4",
		PolygonChainId: "0x275617327c958bD06b5D6b871E7f491D76113dd8",
	}
)

func (c ChainId) ConfigPrefix() string {
	if prefix, ok := configPrefixes[c]; ok {
		return prefix
	}
	panic(unsupportedChainError(c))
}

func (c ChainId) NativeAddress() common.Address {
	switch c {
	case EthChainId, BscChainId:
		return EthAddress
	case PolygonChainId:
		return MaticAddress
	default:
		return ZeroAddress
	}
}

func (c ChainId) RpcUrl() string {
	if chain, ok := config.GetGlobalConfig().Chains[c.ConfigPrefix()]; ok {
		return chain.RpcUrl
	}
	panic(unsupportedChainError(c))
}

var rpcClientInstances = NewChainInstances[*ethclient.Client](func(chainId ChainId) (*ethclient.Client, error) {
	return ethclient.Dial(chainId.RpcUrl())
})

func (c ChainId) RpcClient() *ethclient.Client {
	return rpcClientInstances.InstanceOf(c)
}

func (c ChainId) MulticallContract() common.Address {
	if contract, ok := multicallContracts[c]; ok {
		return common.HexToAddress(contract)
	}
	panic(unsupportedChainError(c))
}
