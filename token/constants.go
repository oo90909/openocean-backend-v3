package token

import (
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
)

var nativeWrappers = map[chain.ChainId]Token{
	chain.Eth:       NewCachedToken(chain.Eth, common.HexToAddress("0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"), 18, "WETH", "Wrapped Ether"),
	chain.Bsc:       NewCachedToken(chain.Bsc, common.HexToAddress("0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c"), 18, "WBNB", "Wrapped BNB"),
	chain.Polygon:   NewCachedToken(chain.Polygon, common.HexToAddress("0x0d500b1d8e8ef31e21c99d1db9a6444d3adf1270"), 18, "WMATIC", "Wrapped MATIC"),
	chain.Arbitrum:  NewCachedToken(chain.Arbitrum, common.HexToAddress("0x82aF49447D8a07e3bd95BD0d56f35241523fBab1"), 18, "WETH", "Wrapped Ether"),
	chain.Base:      NewCachedToken(chain.Base, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
	chain.Telos:     NewCachedToken(chain.Telos, common.HexToAddress("0xD102cE6A4dB07D247fcc28F366A623Df0938CA9E"), 18, "WTLOS", "Wrapped TLOS"),
	chain.Linea:     NewCachedToken(chain.Linea, common.HexToAddress("0xe5D7C2a44FfDDf6b295A15c148167daaAf5Cf34f"), 18, "WETH", "Wrapped Ether"),
	chain.Optimism:  NewCachedToken(chain.Optimism, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
	chain.Fantom:    NewCachedToken(chain.Fantom, common.HexToAddress("0x21be370D5312f44cB42ce377BC9b8a0cEF1A4C83"), 18, "WFTM", "Wrapped FTM"),
	chain.Avalanche: NewCachedToken(chain.Avalanche, common.HexToAddress("0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7"), 18, "WAVAX", "Wrapped AVAX"),
	chain.Kava:      NewCachedToken(chain.Kava, common.HexToAddress("0xc86c7C0eFbd6A49B35E8714C5f59D99De09A225b"), 18, "WKAVA", "Wrapped KAVA"),
	chain.Zksync:    NewCachedToken(chain.Zksync, common.HexToAddress("0x5AEa5775959fBC2557Cc8789bC1bf90A239D9a91"), 18, "WETH", "Wrapped Ether"),
	chain.Sei:       NewCachedToken(chain.Sei, common.HexToAddress("0xE30feDd158A2e3b13e9badaeABaFc5516e95e8C7"), 18, "WSEI", "Wrapped SEI"),
	chain.Scroll:    NewCachedToken(chain.Scroll, common.HexToAddress("0x5300000000000000000000000000000000000004"), 18, "WETH", "Wrapped Ether"),
	chain.Aurora:    NewCachedToken(chain.Aurora, common.HexToAddress("0xC9BdeEd33CD01541e1eeD10f90519d2C06Fe3feB"), 18, "WETH", "Wrapped Ether"),
	chain.Cronos:    NewCachedToken(chain.Cronos, common.HexToAddress("0x5C7F8A570d578ED84E63fdFA7b1eE72dEae1AE23"), 18, "WCRO", "Wrapped CRO"),
	chain.Harmony:   NewCachedToken(chain.Harmony, common.HexToAddress("0xcf664087a5bb0237a0bad6742852ec6c8d69a27a"), 18, "WONE", "Wrapped ONE"),
	chain.Metis:     NewCachedToken(chain.Metis, common.HexToAddress("0xDeadDeAddeAddEAddeadDEaDDEAdDeaDDeAD0000"), 18, "Metis", "Metis Token"),
	chain.PolygonZk: NewCachedToken(chain.PolygonZk, common.HexToAddress("0x4F9A0e7FD2Bf6067db6994CF12E4495Df938E6e9"), 18, "WETH", "Wrapped Ether"),
	chain.Gnosis:    NewCachedToken(chain.Gnosis, common.HexToAddress("0xe91D153E0b41518A2Ce8Dd3D7944Fa863463a97d"), 18, "WXDAI", "Wrapped XDAI"),
	chain.OpBnb:     NewCachedToken(chain.OpBnb, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WBNB", "Wrapped BNB"),
	chain.Mantle:    NewCachedToken(chain.Mantle, common.HexToAddress("0x78c1b0C915c4FAA5FffA6CAbf0219DA63d7f4cb8"), 18, "WMNT", "Wrapped Mantle"),
	chain.Manta:     NewCachedToken(chain.Manta, common.HexToAddress("0x0Dc808adcE2099A9F62AA87D9670745AbA741746"), 18, "WETH", "Wrapped Ether"),
	chain.Blast:     NewCachedToken(chain.Blast, common.HexToAddress("0x4300000000000000000000000000000000000004"), 18, "WETH", "Wrapped Ether"),
	chain.Mode:      NewCachedToken(chain.Mode, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
	chain.Rootstock: NewCachedToken(chain.Rootstock, common.HexToAddress("0x542fDA317318eBF1d3DEAf76E0b632741A7e677d"), 18, "WRBTC", "Wrapped RBTC"),
	chain.OntEvm:    NewCachedToken(chain.OntEvm, common.HexToAddress("0xd8bc24cfd45452ef2c8bc7618e32330b61f2691b"), 18, "WONG", "Wrapped ONG"),
	chain.Moonriver: NewCachedToken(chain.Moonriver, common.HexToAddress("0x98878B06940aE243284CA214f92Bb71a2b032B8A"), 18, "WMOVR", "Wrapped MOVR"),
	chain.Gravity:   NewCachedToken(chain.Gravity, common.HexToAddress("0xbb859e225ac8fb6be1c7e38d87b767e95fef0ebd"), 18, "WG", "Wrapped G"),
	chain.Ape:       NewCachedToken(chain.Ape, common.HexToAddress("0x48b62137EdfA95a428D35C09E44256a739F6B557"), 18, "WAPE", "Wrapped ApeCoin"),
	chain.Sonic:     NewCachedToken(chain.Sonic, common.HexToAddress("0x039e2fB66102314Ce7b64Ce5Ce3E5183bc94aD38"), 18, "WS", "Wrapped Sonic"),
	chain.Bera:      NewCachedToken(chain.Bera, common.HexToAddress("0x6969696969696969696969696969696969696969"), 18, "WBRRA", "Wrapped Bera"),
	chain.Uni:       NewCachedToken(chain.Uni, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
	chain.Flare:     NewCachedToken(chain.Flare, common.HexToAddress("0x1D80c49BbBCd1C0911346656B529DF9E5c2F783d"), 18, "WBRRA", "Wrapped Flare"),
	chain.MonadTest: NewCachedToken(chain.MonadTest, common.HexToAddress("0x760afe86e5de5fa0ee542fc7b7b713e1c5425701"), 18, "WMON", "Wrapped Monad"),
	chain.Swell:     NewCachedToken(chain.Swell, common.HexToAddress("0x4200000000000000000000000000000000000006"), 18, "WETH", "Wrapped Ether"),
	chain.Hyper:     NewCachedToken(chain.Hyper, common.HexToAddress("0x5555555555555555555555555555555555555555"), 18, "WHYPER", "Wrapped Hyper"),
	chain.Plume:     NewCachedToken(chain.Plume, common.HexToAddress("0xEa237441c92CAe6FC17Caaf9a7acB3f953be4bd1"), 18, "WPLUME", "Wrapped Plume"),
	chain.Tac:       NewCachedToken(chain.Tac, common.HexToAddress("0xB63B9f0eb4A6E6f191529D71d4D88cc8900Df2C9"), 18, "WTAC", "Wrapped Tac"),
	chain.Plasma:    NewCachedToken(chain.Plasma, common.HexToAddress("0x6100E367285b01F48D07953803A2d8dCA5D19873"), 18, "WXPL", "Wrapped XPL"),
	chain.Monad:     NewCachedToken(chain.Monad, common.HexToAddress("0x3bd359C1119dA7Da1D913D1C4D2B7c461115433A"), 18, "WMON", "Wrapped MON"),
	chain.Injective: NewCachedToken(chain.Injective, common.HexToAddress("0x0000000088827d2d103ee2d9A6b781773AE03FfB"), 18, "WINJ", "Wrapped INJ"),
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
	chain.Bsc:       {"BNB", "Binance Coin"},
	chain.Polygon:   {"POL", "Polygon Token"},
	chain.Telos:     {"TLOS", "Telos"},
	chain.Fantom:    {"FTM", "Fantom Token"},
	chain.Avalanche: {"AVAX", "Avalanche Token"},
	chain.Kava:      {"KAVA", "Kava"},
	chain.Sei:       {"SEI", "Sei Token"},
	chain.Cronos:    {"CRO", "Cronos"},
	chain.Harmony:   {"ONE", "Harmony Token"},
	chain.Metis:     {"Metis", "Metis Token"},
	chain.Gnosis:    {"xDAI", "Gnosis Token"},
	chain.OpBnb:     {"BNB", "Binance Coin"},
	chain.Mantle:    {"MNT", "Mantle"},
	chain.Rootstock: {"RBTC", "RBTC"},
	chain.OntEvm:    {"ONG", "ONG"},
	chain.Moonriver: {"MOVR", "Moonriver Token"},
	chain.Gravity:   {"G", "G Token"},
	chain.Ape:       {"APE", "APE Token"},
	chain.Sonic:     {"S", "Sonic Token"},
	chain.Bera:      {"BERA", "BERA Token"},
	chain.Flare:     {"FLR", "Flare Token"},
	chain.MonadTest: {"MON", "Monad Token"},
	chain.Hyper:     {"HYPER", "Hyper Token"},
	chain.Plume:     {"PLUME", "PLUME Token"},
	chain.Tac:       {"TAC", "TAC Token"},
	chain.Plasma:    {"XPL", "XPL Token"},
	chain.Monad:     {"MON", "MON Token"},
	chain.Injective: {"INJ", "INJ Token"},
}

// tokens with incompatible interface
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0x9f8F72aA9304c8B593d555F12eF6589cC3A579A2"), 18, "MKR", "Maker")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0x1b22C32cD936cB97C28C5690a0695a82Abf688e6"), 18, "WISH", "MyWish Token")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0x89d24A6b4CcB1B6fAA2625fE562bDD9a23260359"), 18, "SAI", "Dai Stablecoin v1.0")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0xbdEB4b83251Fb146687fa19D1C660F99411eefe3"), 18, "SVD", "savedroid")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0xF1290473E210b2108A85237fbCd7b6eb42Cc654F"), 18, "HEDG", "HedgeTrade")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0xE0B7927c4aF23765Cb51314A0E0521A9645F0E2A"), 9, "DGO", "DGO")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0x0Ba45A8b5d5575935B8158a88C631E9F9C95a2e5"), 18, "TT", "Tellor Tributes")
var _ = NewCachedToken(chain.Eth, common.HexToAddress("0x431ad2ff6a9C365805eBaD47Ee021148d6f7DBe0"), 18, "DF", "dForce")

var _ = NewCachedToken(chain.OntEvm, common.HexToAddress("0x72b0f5612802d473a13716db71a0348bcf631d98"), 6, "USDT", "Ontology USDT Token")

var UsdPlusZkSync = NewPartialToken(chain.Zksync, common.HexToAddress("0x8E86e46278518EFc1C5CEd245cBA2C7e3ef11557"), 6)
