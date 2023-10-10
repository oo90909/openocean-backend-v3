package chain

import (
	"fmt"

	"backend.v3/config"
	"github.com/ethereum/go-ethereum/common"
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

func (c ChainId) configPrefix() string {
	switch c {
	case EthChainId:
		return "eth"
	case BscChainId:
		return "bsc"
	case PolygonChainId:
		return "polygon"
	default:
		panic(unsupportedChainError(c))
	}
}

func (c ChainId) NativeAddress() common.Address {
	switch c {
	case EthChainId | BscChainId:
		return EthAddress
	case PolygonChainId:
		return MaticAddress
	default:
		return ZeroAddress
	}
}

func (c ChainId) RpcUrl() string {
	if chain, ok := config.GetGlobalConfig().Chains[c.configPrefix()]; ok {
		return chain.RpcUrl
	}
	panic(unsupportedChainError(c))
}
