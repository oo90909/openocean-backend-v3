package route

import (
	"backend.v3/constants/chain"
	"backend.v3/token"
)

var defaultConnectors = map[chain.ChainId]Connectors{
	chain.EthChainId: {
		token.EtherOnChain(chain.EthChainId),           // ETH
		token.EtherOnChain(chain.EthChainId).Wrapped(), // WETH
	},
	chain.BscChainId: {
		token.EtherOnChain(chain.BscChainId),           // BNB
		token.EtherOnChain(chain.BscChainId).Wrapped(), // WBNB
	},
}
