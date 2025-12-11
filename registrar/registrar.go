package registrar

import (
	"sync"
	"sync/atomic"

	"backend.v3/constants/chain"
	"backend.v3/protocol"
)

type register struct {
	f    func(protocol.Context)
	once sync.Once
	done atomic.Bool
}

var registers = map[chain.ChainId]*register{
	chain.Eth:       {f: registerEthFactories},
	chain.Bsc:       {f: registerBscFactories},
	chain.Polygon:   {f: registerPolygonFactories},
	chain.Arbitrum:  {f: registerArbitrumFactories},
	chain.Base:      {f: registerBaseFactories},
	chain.Telos:     {f: registerTelosFactories},
	chain.Linea:     {f: registerLineaFactories},
	chain.Avalanche: {f: registerAvaxFactories},
	chain.Fantom:    {f: registerFantomFactories},
	chain.Kava:      {f: registerKavaFactories},
	chain.Sei:       {f: registerSeiFactories},
	chain.Optimism:  {f: registerOptimismFactories},
	chain.Zksync:    {f: registerZksyncFactories},
	chain.Scroll:    {f: registerScrollFactories},
	chain.Celo:      {f: registerCeloFactories},
	chain.Aurora:    {f: registerAuroraFactories},
	chain.Cronos:    {f: registerCronosFactories},
	chain.Harmony:   {f: registerHarmonyFactories},
	chain.Metis:     {f: registerMetisFactories},
	chain.PolygonZk: {f: registerPolygonZkFactories},
	chain.Gnosis:    {f: registerGnosisFactories},
	chain.OpBnb:     {f: registerOpBnbFactories},
	chain.Mantle:    {f: registerMantleFactories},
	chain.Manta:     {f: registerMantaFactories},
	chain.Blast:     {f: registerBlastFactories},
	chain.Mode:      {f: registerModeFactories},
	chain.Rootstock: {f: registerRootstockFactories},
	chain.OntEvm:    {f: registerOntEvmFactories},
	chain.Moonriver: {f: registerMoonriverFactories},
	chain.Gravity:   {f: registerGravityFactories},
	chain.Ape:       {f: registerApeFactories},
	chain.Sonic:     {f: registerSonicFactories},
	chain.Bera:      {f: registerBeraFactories},
	chain.Uni:       {f: registerUniFactories},
	chain.Flare:     {f: registerFlareFactories},
	chain.MonadTest: {f: registerMonadTestFactories},
	chain.Swell:     {f: registerSwellFactories},
	chain.Hyper:     {f: registerHyperFactories},
	chain.Plume:     {f: registerPlumeFactories},
	chain.Tac:       {f: registerTacFactories},
	chain.Plasma:    {f: registerPlasmaFactories},
	chain.Monad:     {f: registerMonadFactories},
	chain.Injective: {f: registerInjectiveFactories},
}

func RegisterFactories(chainId chain.ChainId) {
	if register, ok := registers[chainId]; ok {
		ctx := protocol.ContextOfChain(chainId)
		if !register.done.Load() {
			register.once.Do(func() {
				register.f(ctx)
				register.done.Store(true)
			})
		}
	} else {
		panic(chain.UnsupportedChainError(chainId))
	}
}
