package route

import (
	"backend.v3/constants/chain"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

const (
	DefaultRoutePartition    = 10
	DefaultSubRoutePartition = 25
)

var defaultConnectors = map[chain.ChainId]Connectors{
	chain.Eth: {
		token.EtherOnChain(chain.Eth),           // ETH
		token.EtherOnChain(chain.Eth).Wrapped(), // WETH
		token.NewCachedToken(chain.Eth, common.HexToAddress("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0xdac17f958d2ee523a2206206994597c13d831ec7"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x6b175474e89094c44da98b954eedeac495271d0f"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x7d1afa7b718fb893db30a3abc0cfc608aacfebb0"), 18, "MATIC", "Matic Token"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x2260fac5e5542a773aa44fbcfedf7c193bc2c599"), 8, "WBTC", "Wrapped BTC"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x5e74c9036fb86bd7ecdcb084a0673efc32ea31cb"), 18, "sETH", "Synth sETH"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x57ab1ec28d129707052df4df418d58a2d46d5f51"), 18, "sUSD", "Synth sUSD"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0xD01ef7C0A5d8c432fc2d1a85c66cF2327362E5C6"), 18, "aETHb", "Ankr Reward Earning ETH"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"), 18, "stETH", "Liquid staked Ether 2.0"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0xf939E0A03FB07F59A73314E73794Be0E57ac1b4E"), 18, "crvUSD", "Curve.Fi USD Stablecoin"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0"), 18, "wstETH", "Wrapped liquid staked Ether 2.0"),
		token.NewCachedToken(chain.Eth, common.HexToAddress("0x5de8ab7e27f6e7a1fff3e5b337584aa43961beef"), 18, "SDEX", "SmarDex Token"),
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
		token.NewCachedToken(chain.Bsc, common.HexToAddress("0xfdc66a08b0d0dc44c17bbd471b88f49f50cdd20f"), 18, "SDEX", "SmarDex Token"),
	},
	chain.Polygon: {
		token.EtherOnChain(chain.Polygon),
		token.EtherOnChain(chain.Polygon).Wrapped(),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6, "USDT", "(PoS) Tether USD"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6, "USDC.e", "USD Coin (PoS)"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18, "DAI", "(PoS) Dai Stablecoin"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x831753DD7087CaC61aB5644b308642cc1c33Dc13"), 18, "QUICK", "Quickswap"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619"), 18, "WETH", "Wrapped Ether"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x40379a439D4F6795B6fc9aa5687dB461677A2dBa"), 9, "USDR", "Real USD"),
		token.NewCachedToken(chain.Polygon, common.HexToAddress("0x6899face15c14348e1759371049ab64a3a06bfa6"), 18, "SDEX", "SmarDex Token"),
	},
	chain.Arbitrum: {
		token.EtherOnChain(chain.Arbitrum),
		token.EtherOnChain(chain.Arbitrum).Wrapped(),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8"), 6, "USDC", "USD Coin (Arb1)"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0x2f2a2543B76A4166549F7aaB2e75Bef0aefC5B0f"), 8, "WBTC", "Wrapped BTC"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0x912CE59144191C1204E64559FE8253a0e49E6548"), 18, "ARB", "Arbitrum"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0x17FC002b466eEc40DaE837Fc4bE5c67993ddBd6F"), 18, "FRAX", "Frax"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0xaf88d065e77c8cC2239327C5EDb3A432268e5831"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0x539bdE0d7Dbd336b79148AA742883198BBF60342"), 18, "MAGIC", "MAGIC"),
		token.NewCachedToken(chain.Arbitrum, common.HexToAddress("0xabD587f2607542723b17f14d00d99b987C29b074"), 18, "SDEX", "SmarDex Token"),
	},
	chain.Base: {
		token.EtherOnChain(chain.Base),
		token.EtherOnChain(chain.Base).Wrapped(),
		token.NewCachedToken(chain.Base, common.HexToAddress("0xd9aAEc86B65D86f6A7B5B1b0c42FFA531710b6CA"), 6, "USDbC", "USD Base Coin"),
		token.NewCachedToken(chain.Base, common.HexToAddress("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Base, common.HexToAddress("0xEB466342C4d449BC9f53A865D5Cb90586f405215"), 6, "axlUSDC", "Axelar Wrapped USDC"),
		token.NewCachedToken(chain.Base, common.HexToAddress("0x50c5725949A6F0c72E6C4a641F24049A917DB0Cb"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Base, common.HexToAddress("0xB79DD08EA68A908A97220C76d19A6aA9cBDE4376"), 6, "USD+", "USD+"),
	},
	chain.Linea: {
		token.EtherOnChain(chain.Linea),
		token.EtherOnChain(chain.Linea).Wrapped(),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0xA219439258ca9da29E9Cc4cE5596924745e12B93"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0x176211869cA2b568f2A7D4EE941E073a821EE1ff"), 6, "USDC", "USDC"),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0xEB466342C4d449BC9f53A865D5Cb90586f405215"), 6, "axlUSDC", "Axelar Wrapped USDC"),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0x4AF15ec2A0BD43Db75dd04E62FAA3B8EF36b00d5"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0x3aAB2285ddcDdaD8edf438C1bAB47e1a9D05a9b4"), 8, "WBTC", "Wrapped BTC"),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0x7d43AABC515C356145049227CeE54B608342c0ad"), 18, "BUSD", "Binance USD"),
		token.NewCachedToken(chain.Linea, common.HexToAddress("0xB79DD08EA68A908A97220C76d19A6aA9cBDE4376"), 6, "USD+", "USD+"),
	},
	chain.Optimism: {
		token.EtherOnChain(chain.Optimism),
		token.EtherOnChain(chain.Optimism).Wrapped(),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x7F5c764cBc14f9669B88837ca1490cCa17c31607"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x94b008aA00579c1307B0EF2c499aD98a8ce58e58"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x68f180fcCe6836688e9084f035309E29Bf0A2095"), 8, "WBTC", "Wrapped BTC"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x350a791Bfc2C21F9Ed5d10980Dad2e2638ffa7f6"), 18, "LINK", "ChainLink Token"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x8c6f28f2F1A3C87F0f938b96d27520d9751ec8d9"), 18, "sUSD", "Synth sUSD"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0xE405de8F52ba7559f9df3C368500B6E6ae6Cee49"), 18, "sETH", "Synth sETH"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x73cb180bf0521828d8849bc8CF2B920918e23032"), 6, "USD+", "USD+"),
		token.NewCachedToken(chain.Optimism, common.HexToAddress("0x970D50d09F3a656b43E11B0D45241a84e3a6e011"), 6, "DAI+", "DAI+"),
	},
	chain.Avalanche: {
		token.EtherOnChain(chain.Avalanche),
		token.EtherOnChain(chain.Avalanche).Wrapped(),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0xc7198437980c041c805A1EDcbA50c1Ce5db95118"), 6, "USDT.e", "Tether USD"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0xA7D7079b0FEaD91F3e65f86E8915Cb59c1a4C664"), 6, "USDC.e", "USD Coin"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0xd586e7f844cea2f87f50152665bcbc2c279d8d70"), 18, "DAI.e", "Dai Stablecoin"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0xb97ef9ef8734c71904d8002f8b6bc66dd9c48a6e"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7"), 6, "USDt", "TetherToken"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0x49D5c2BdFfac6CE2BFdB6640F4F80f226bc10bAB"), 18, "WETH.e", "Wrapped Ether"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0x50b7545627a5162f82a992c33b87adc75187b218"), 8, "WBTC.e", "Wrapped BTC"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0x130966628846BFd36ff31a822705796e8cb8C18D"), 18, "MIM", "Magic Internet Money"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0x60781C2586D68229fde47564546784ab3fACA982"), 18, "PNG", "Pangolin"),
		token.NewCachedToken(chain.Avalanche, common.HexToAddress("0x6e84a6216eA6dACC71eE8E6b0a5B7322EEbC0fDd"), 18, "JOE", "JoeToken"),
	},
	chain.Fantom: {
		token.EtherOnChain(chain.Fantom),
		token.EtherOnChain(chain.Fantom).Wrapped(),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0x04068da6c83afcfa0e13ba15a6696662335d5b75"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0x8d11ec38a3eb5e956b052f67da8bdc9bef8abf3e"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0x049d68029688eabf473097a2fc38ef61633a3c7a"), 6, "fUSDT", "Frapped USDT"),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0xad84341756bf337f5a0164515b1f6f993d194e1f"), 18, "FUSD", "Fantom USD"),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0x82f0B8B456c1A451378467398982d4834b6829c1"), 18, "MIM", "Magic Internet Money"),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0xdc301622e621166BD8E82f2cA0A26c13Ad0BE355"), 18, "FRAX", "Frax"),
		token.NewCachedToken(chain.Fantom, common.HexToAddress("0x888EF71766ca594DED1F0FA3AE64eD2941740A20"), 18, "SOLID", "Solidly"),
	},
	chain.Kava: {
		token.EtherOnChain(chain.Kava),
		token.EtherOnChain(chain.Kava).Wrapped(),
		token.NewCachedToken(chain.Kava, common.HexToAddress("0x919c1c267bc06a7039e03fcc2ef738525769109c"), 6, "USDt", "Tether USDt"),
		token.NewCachedToken(chain.Kava, common.HexToAddress("0xDb0E1e86B01c4ad25241b1843E407Efc4D615248"), 18, "USX", "dForce USD"),
	},
	chain.Zksync: {
		token.EtherOnChain(chain.Zksync),
		token.EtherOnChain(chain.Zksync).Wrapped(),
		token.NewCachedToken(chain.Zksync, common.HexToAddress("0x3355df6D4c9C3035724Fd0e3914dE96A5a83aaf4"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Zksync, common.HexToAddress("0x493257fD37EDB34451f62EDf8D2a0C418852bA4C"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Zksync, common.HexToAddress("0x8E86e46278518EFc1C5CEd245cBA2C7e3ef11557"), 6, "USD+", "USD+"),
	},
	chain.Sei: {
		token.EtherOnChain(chain.Sei),
		token.EtherOnChain(chain.Sei).Wrapped(),
	},
	chain.Telos: {
		token.EtherOnChain(chain.Telos),
		token.EtherOnChain(chain.Telos).Wrapped(),
		token.NewCachedToken(chain.Telos, common.HexToAddress("0x818ec0A7Fe18Ff94269904fCED6AE3DaE6d6dC0b"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Telos, common.HexToAddress("0xA0fB8cd450c8Fd3a11901876cD5f17eB47C6bc50"), 18, "ETH", "Ether"),
	},
	chain.Scroll: {
		token.EtherOnChain(chain.Scroll),
		token.EtherOnChain(chain.Scroll).Wrapped(),
		token.NewCachedToken(chain.Scroll, common.HexToAddress("0x06eFdBFf2a14a7c8E15944D1F4A48F9F95F663A4"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Scroll, common.HexToAddress("0xf55BEC9cafDbE8730f096Aa55dad6D22d44099Df"), 6, "USDT", "Tether USD"),
	},
	chain.Celo: {
		token.NewCachedToken(chain.Celo, common.HexToAddress("0x471EcE3750Da237f93B8E339c536989b8978a438"), 18, "CELO", "Celo native asset"),
		token.NewCachedToken(chain.Celo, common.HexToAddress("0x765DE816845861e75A25fCA122bb6898B8B1282a"), 18, "cUSD", "Celo Dollar"),
		token.NewCachedToken(chain.Celo, common.HexToAddress("0x37f750B7cC259A2f741AF45294f6a16572CF5cAd"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Celo, common.HexToAddress("0x617f3112bf5397D0467D315cC709EF968D9ba546"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Celo, common.HexToAddress("0x66803FB87aBd4aaC3cbB3fAd7C3aa01f6F3FB207"), 18, "WETH", "Wrapped Ether"),
	},
	chain.Aurora: {
		token.EtherOnChain(chain.Aurora),
		token.EtherOnChain(chain.Aurora).Wrapped(),
		token.NewCachedToken(chain.Aurora, common.HexToAddress("0xB12BFcA5A55806AaF64E99521918A4bf0fC40802"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Aurora, common.HexToAddress("0x4988a896b1227218e4A686fdE5EabdcAbd91571f"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Aurora, common.HexToAddress("0xe3520349F477A5F6EB06107066048508498A291b"), 18, "DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Aurora, common.HexToAddress("0xC42C30aC6Cc15faC9bD938618BcaA1a1FaE8501d"), 24, "NEAR", "NEAR"),
		token.NewCachedToken(chain.Aurora, common.HexToAddress("0x0017Be3E7e36ABF49FE67a78D08bf465bB755120"), 18, "IZA", "Izanagi Token"),
		token.NewCachedToken(chain.Aurora, common.HexToAddress("0x885f8CF6E45bdd3fdcDc644efdcd0AC93880c781"), 18, "PAD", "NearPad Token"),
	},
	chain.Cronos: {
		token.EtherOnChain(chain.Cronos),
		token.EtherOnChain(chain.Cronos).Wrapped(),
		token.NewCachedToken(chain.Cronos, common.HexToAddress("0xc21223249CA28397B4B6541dfFaEcC539BfF0c59"), 6, "USDC", "USD Coin"),
		token.NewCachedToken(chain.Cronos, common.HexToAddress("0x66e428c3f67a68878562e79A0234c1F83c208770"), 6, "USDT", "Tether USD"),
		token.NewCachedToken(chain.Cronos, common.HexToAddress("0xF2001B145b43032AAF5Ee2884e456CCd805F677D"), 6, "DAI", "Dai Stablecoin"),
	},
	chain.Harmony: {
		token.EtherOnChain(chain.Harmony),
		token.EtherOnChain(chain.Harmony).Wrapped(),
		token.NewCachedToken(chain.Harmony, common.HexToAddress("0x985458E523dB3d53125813eD68c274899e9DfAb4"), 6, "1USDC", "USD Coin"),
		token.NewCachedToken(chain.Harmony, common.HexToAddress("0x3C2B8Be99c50593081EAA2A724F0B8285F5aba8f"), 6, "1USDT", "Tether USD"),
		token.NewCachedToken(chain.Harmony, common.HexToAddress("0xEf977d2f931C1978Db5F6747666fa1eACB0d0339"), 18, "1DAI", "Dai Stablecoin"),
		token.NewCachedToken(chain.Harmony, common.HexToAddress("0x6983D1E6DEf3690C4d616b13597A09e6193EA013"), 18, "1ETH", "ETH"),
	},
}
