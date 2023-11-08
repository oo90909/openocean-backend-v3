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
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0xe9e7cea3dedca5984780bafc599bd69add087d56"), 18, "BUSD", "BUSD Token"),
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0x1af3f329e8be154074d8769d1ffa4ee058b1dbc3"), 18, "DAI", "Dai Token"),
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0x2170ed0880ac9a755fd29b2688956bd959f933f8"), 18, "ETH", "Ethereum Token"),
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0x0e09fabb73bd3ade0a17ecc321fd13a19e81ce82"), 18, "CAKE", "PancakeSwap Token"),
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0xCC42724C6683B7E57334c4E856f4c9965ED682bD"), 18, "MATIC", "Matic Token"),
	},
}
