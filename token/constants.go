package token

import (
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

var nativeWrappers = map[chain.ChainId]Token{
	chain.EthChainId: NewCachedToken(chain.EthChainId, common.HexToAddress("0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"), 18, "WETH", "Wrapped Ether"),
	chain.BscChainId: NewCachedToken(chain.BscChainId, common.HexToAddress("0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c"), 18, "WBNB", "Wrapped BNB"),
}
