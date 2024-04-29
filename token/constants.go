package token

import (
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
)

var nativeWrappers = map[chain.ChainId]Token{
	chain.Eth:      NewCachedToken(chain.Eth, common.HexToAddress("0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"), 18, "WETH", "Wrapped Ether"),
	chain.Bsc:      NewCachedToken(chain.Bsc, common.HexToAddress("0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c"), 18, "WBNB", "Wrapped BNB"),
	chain.Polygon:  NewCachedToken(chain.Polygon, common.HexToAddress("0x0d500b1d8e8ef31e21c99d1db9a6444d3adf1270"), 18, "WMATIC", "Wrapped MATIC"),
	chain.Arbitrum: NewCachedToken(chain.Arbitrum, common.HexToAddress("0x82aF49447D8a07e3bd95BD0d56f35241523fBab1"), 18, "WETH", "Wrapped Ether"),
	chain.Base:     NewCachedToken(chain.Base, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
	chain.Telos:    NewCachedToken(chain.Telos, common.HexToAddress("0xD102cE6A4dB07D247fcc28F366A623Df0938CA9E"), 18, "WTLOS", "Wrapped TLOS"),
	chain.Linea:    NewCachedToken(chain.Linea, common.HexToAddress("0xe5D7C2a44FfDDf6b295A15c148167daaAf5Cf34f"), 18, "WETH", "Wrapped Ether"),
	chain.Optimism: NewCachedToken(chain.Linea, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
}

var stableTokens = set.NewMapSet([]string{
	"USDT",
	"USDC",
	"DAI",
	"BUSD",
	"UST",
	"PAX",
	"USDT.e",
	"USDC.e",
	"DAI.e",
	"FUSD",
	"fUSDT",
	"MIM",
	"USDP",
	"XDAI",
	"WXDAI",
	"FRAX",
	"sUSD",
	"USDt",
	"crvUSD",
	"FDUSD",
	"TUSD",
	"USD+",
	"DAI+",
}...)

var nativeSymbolAndNames = map[chain.ChainId][2]string{
	chain.Bsc:     {"BNB", "Binance Coin"},
	chain.Polygon: {"MATIC", "Matic Token"},
	chain.Telos:   {"TLOS", "Telos"},
}

var _ = NewCachedToken(chain.Eth, common.HexToAddress("0x9f8F72aA9304c8B593d555F12eF6589cC3A579A2"), 18, "MKR", "Maker")
