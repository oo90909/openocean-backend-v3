package chain

import (
	"fmt"
	"strconv"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/set"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog"
)

type ChainId uint

const (
	Eth       ChainId = 1
	Bsc       ChainId = 56
	Polygon   ChainId = 137
	Arbitrum  ChainId = 42161
	Base      ChainId = 8453
	Telos     ChainId = 40
	Linea     ChainId = 59144
	Optimism  ChainId = 10
	Fantom    ChainId = 250
	Avalanche ChainId = 43114
	Kava      ChainId = 2222
	Sei       ChainId = 1329
	Zksync    ChainId = 324
	Scroll    ChainId = 534352
	Celo      ChainId = 42220
	Aurora    ChainId = 1313161554
	Cronos    ChainId = 25
	Harmony   ChainId = 1666600000
	Metis     ChainId = 1088
	PolygonZk ChainId = 1101
	Gnosis    ChainId = 100
	OpBnb     ChainId = 204
	Mantle    ChainId = 5000
	Manta     ChainId = 169
	Blast     ChainId = 81457
	Mode      ChainId = 34443
	Rootstock ChainId = 30
	OntEvm    ChainId = 58
	Moonriver ChainId = 1285
	Gravity   ChainId = 1625
	Ape       ChainId = 33139
	Sonic     ChainId = 146
	Bera      ChainId = 80094
	Uni       ChainId = 130
	Flare     ChainId = 14
	MonadTest ChainId = 10143
	Swell     ChainId = 1923
	Hyper     ChainId = 999
	Plume     ChainId = 98866
	Tac       ChainId = 239
	Plasma    ChainId = 9745
	Monad     ChainId = 143
	Injective ChainId = 1776
)

var All set.Set[ChainId] = set.NewMapSet([]ChainId{
	Eth,
	Bsc,
	Polygon,
	Arbitrum,
	Base,
	Telos,
	Linea,
	Fantom,
	Avalanche,
	Kava,
	Sei,
	Optimism,
	Zksync,
	Scroll,
	Celo,
	Aurora,
	Cronos,
	Harmony,
	Metis,
	PolygonZk,
	Gnosis,
	OpBnb,
	Mantle,
	Manta,
	Blast,
	Mode,
	Rootstock,
	OntEvm,
	Moonriver,
	Gravity,
	Ape,
	Sonic,
	Bera,
	Uni,
	Flare,
	MonadTest,
	Swell,
	Hyper,
	Plume,
	Tac,
	Plasma,
	Monad,
	Injective,
}...)

func UnsupportedChainError(chainId ChainId) error {
	return fmt.Errorf("unsupported chain %d", chainId)
}

func Assert(chainId, expect ChainId) {
	if chainId != expect {
		panic(UnsupportedChainError(chainId))
	}
}

var (
	names = map[ChainId]string{
		Eth:       "eth",
		Bsc:       "bsc",
		Polygon:   "polygon",
		Arbitrum:  "arbitrum",
		Base:      "base",
		Telos:     "telos",
		Linea:     "linea",
		Optimism:  "optimism",
		Fantom:    "ftm",
		Avalanche: "avax",
		Kava:      "kava",
		Sei:       "sei",
		Zksync:    "zksync",
		Scroll:    "scroll",
		Celo:      "celo",
		Aurora:    "aurora",
		Cronos:    "cronos",
		Harmony:   "harmony",
		Metis:     "metis",
		PolygonZk: "polygon_zk",
		Gnosis:    "gnosis",
		OpBnb:     "opbnb",
		Mantle:    "mantle",
		Manta:     "manta",
		Blast:     "blast",
		Mode:      "mode",
		Rootstock: "rsk",
		OntEvm:    "ontevm",
		Moonriver: "moonriver",
		Gravity:   "gravity",
		Ape:       "ape",
		Sonic:     "sonic",
		Bera:      "bera",
		Uni:       "uni",
		Flare:     "flare",
		MonadTest: "monad_test",
		Swell:     "swell",
		Hyper:     "hyper",
		Plume:     "plume",
		Tac:       "tac",
		Plasma:    "plasma",
		Monad:     "monad",
		Injective: "injective",
	}
	multicallContracts = map[ChainId]string{
		Eth:       "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696",
		Bsc:       "0xed386Fe855C1EFf2f843B910923Dd8846E45C5A4",
		Polygon:   "0x275617327c958bD06b5D6b871E7f491D76113dd8",
		Arbitrum:  "0x80C7DD17B01855a6D2347444a0FCC36136a314de",
		Avalanche: "0x1d820E9EECE13DDAd03dfDED61eBda273b937a85",
		Kava:      "0x30A62aA52Fa099C4B227869EB6aeaDEda054d121",
		Zksync:    "0xF9cda624FBC7e059355ce98a31693d299FACd963",
		Rootstock: "0x996a9858cDfa45Ad68E47c9A30a7201E29c6a386", // deployed by oku
		OntEvm:    "0x9f92b2706c643ae6fdf2e9ca472f0e48497385f1",
	}
	blockSpeed = map[ChainId]time.Duration{
		Eth:       12 * time.Second,
		Bsc:       750 * time.Millisecond,
		Polygon:   2 * time.Second,
		Arbitrum:  250 * time.Millisecond,
		Base:      2 * time.Second,
		Telos:     500 * time.Millisecond,
		Linea:     3 * time.Second,
		Optimism:  2 * time.Second,
		Fantom:    3 * time.Second, // approximate
		Avalanche: 2 * time.Second,
		Kava:      6 * time.Second,
		Sei:       time.Second,
		Zksync:    time.Second,
		Scroll:    3 * time.Second,
		Celo:      5 * time.Second,
		Aurora:    time.Second,
		Cronos:    6 * time.Second,
		Harmony:   2 * time.Second,
		Metis:     4 * time.Second,
		PolygonZk: 3 * time.Second,
		Gnosis:    5 * time.Second,
		OpBnb:     time.Second,
		Mantle:    2 * time.Second,
		Manta:     10 * time.Second,
		Blast:     2 * time.Second,
		Mode:      2 * time.Second,
		Rootstock: 30 * time.Second, // approximate
		OntEvm:    30 * time.Second,
		Moonriver: 6 * time.Second,
		Gravity:   250 * time.Millisecond,
		Ape:       time.Second,            // approximate
		Sonic:     500 * time.Millisecond, // approximate
		Bera:      2 * time.Second,
		Uni:       time.Second,
		Flare:     2 * time.Second,
		MonadTest: 500 * time.Millisecond,
		Swell:     2 * time.Second,
		Hyper:     time.Second,
		Plume:     500 * time.Millisecond,
		Tac:       1500 * time.Millisecond, // approximate
		Plasma:    time.Second,
		Monad:     500 * time.Millisecond,
		Injective: 500 * time.Millisecond,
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

func (c ChainId) Name() string {
	if prefix, ok := names[c]; ok {
		return prefix
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) MulticallContract() common.Address {
	if contract, ok := multicallContracts[c]; ok {
		return common.HexToAddress(contract)
	}
	// https://www.multicall3.com/deployments
	return common.HexToAddress("0xcA11bde05977b3631167028862bE2a173976CA11")
}

func (c ChainId) NativeAddress() common.Address {
	switch c {
	case Eth, Bsc, Arbitrum, Base, Linea, Optimism, Zksync, Scroll, Aurora, PolygonZk, OpBnb, Manta, Blast, Mode, Rootstock, Uni, Swell:
		return constants.EthAddress
	case Polygon:
		return constants.MaticAddress
	default:
		return constants.ZeroAddress
	}
}

func (c ChainId) DisableUniswapV2Call() bool {
	return c != Eth && c != Arbitrum && c != Optimism // TODO other chains and config field
}

func (c ChainId) DisableUniswapV3Call() bool {
	return c != Eth && c != Arbitrum && c != Optimism // TODO other chains and config field
}

func (c ChainId) WsUrl() string {
	if chain, ok := config.Chain(c.Name()); ok {
		return chain.WsUrl
	}
	panic(UnsupportedChainError(c))
}

var wsClientInstances = NewChainInstances(func(chainId ChainId) (*ethclient.Client, error) {
	ctx, cancel := config.RpcContext()
	defer cancel()
	client, err := ethclient.DialContext(ctx, chainId.WsUrl())
	if err != nil {
		config.GlobalLogger().Error().Str("chain", chainId.Name()).Str("url", chainId.WsUrl()).Err(err).Msg("connection error")
	}
	return client, err
})

func (c ChainId) WsClient() *ethclient.Client {
	if config.Master() && !c.PollingHeaders() {
		return wsClientInstances.InstanceOf(c)
	}
	return rpcClientInstances.InstanceOf(c)
}

var rpcClientInstances = NewChainInstances(func(chainId ChainId) (*ethclient.Client, error) {
	return ethclient.Dial(chainId.RpcUrl())
})

func (c ChainId) RpcUrl() string {
	if chain, ok := config.Chain(c.Name()); ok {
		return chain.RpcUrl
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) RpcClient() *ethclient.Client {
	return rpcClientInstances.InstanceOf(c)
}

var collaborateRpcClientsInstances = NewChainInstances(func(chainId ChainId) ([]*ethclient.Client, error) {
	urls := chainId.CollaborateRpcUrls()
	clients := make([]*ethclient.Client, len(urls))
	for i, url := range urls {
		clients[i], _ = ethclient.Dial(url)
	}
	return clients, nil
})

func (c ChainId) CollaborateRpcUrls() []string {
	if chain, ok := config.Chain(c.Name()); ok {
		return chain.CollaborateRpcUrls
	}
	panic(UnsupportedChainError(c))
}

func (c ChainId) CollaborateRpcClients() []*ethclient.Client {
	return collaborateRpcClientsInstances.InstanceOf(c)
}

func (c ChainId) Logger() zerolog.Logger {
	logger := config.GlobalLogger().With().Str("chain", c.Name()).Logger()
	if chain, ok := config.Chain(c.Name()); ok && chain.Debug && logger.GetLevel() > zerolog.DebugLevel {
		// if the debug is configured, override the global log level
		logger = logger.Level(zerolog.DebugLevel)
	}
	return logger
}

func (c ChainId) BlockSpeed() time.Duration {
	if conf, ok := config.Chain(c.Name()); ok && conf.BlockSpeed > 0 {
		return time.Duration(conf.BlockSpeed) * time.Millisecond
	}
	return blockSpeed[c]
}

func (c ChainId) BlocksInDuration(d time.Duration) uint64 {
	if c == Base {
		d = 10 * time.Second // TODO patch for base chain to verify the effect
	}
	return max(uint64(d/c.BlockSpeed()), 1)
}

func (c ChainId) PollingInterval() time.Duration {
	if conf, ok := config.Chain(c.Name()); ok {
		return time.Duration(conf.PollingInterval) * time.Second
	}
	return c.BlockSpeed()
}

func (c ChainId) PollingHeaders() bool {
	if conf, ok := config.Chain(c.Name()); ok {
		return conf.PollingHeaders
	}
	return false
}

func (c ChainId) LayerOneBlockNumber() bool {
	return c == Gravity || c == Ape
}
