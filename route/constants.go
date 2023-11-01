package route

import (
	"backend.v3/constants/chain"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var defaultConnectors = map[chain.ChainId]Connectors{
	chain.Eth: {
		token.EtherOnChain(chain.Eth),           // ETH
		token.EtherOnChain(chain.Eth).Wrapped(), // WETH
	},
	chain.Bsc: {
		token.EtherOnChain(chain.Bsc),           // BNB
		token.EtherOnChain(chain.Bsc).Wrapped(), // WBNB
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d"), 18, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0x55d398326f99059fF775485246999027B3197955"), 18, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0x7130d2A12B9BCbFAe4f2634d864A1Ee1Ce3Ead9c"), 18, "BTCB", "BTCB Token"),
	},
}
