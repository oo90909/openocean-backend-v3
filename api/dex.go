package api

import (
	"math/big"
	"slices"

	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol/name"
	"backend.v3/trade"
)

type Dex struct {
	code     name.ProtocolName
	showable bool
	fixed    bool
}

type IndexedDex struct {
	Index int               `json:"index"`
	Code  name.ProtocolName `json:"code"`
	Name  string            `json:"name"`
}

var dexesOfChain map[chain.ChainId][]Dex = map[chain.ChainId][]Dex{
	chain.Eth: {
		{code: name.UniswapV2, showable: true},
		{code: name.SushiSwap, showable: true},
		{code: name.Weth, showable: false, fixed: true},
		{}, // Aave
		{code: name.AaveV2, showable: true},
		{code: name.UniswapV3, showable: true},
		{code: name.Curve, showable: true},
		{code: name.BalancerV2, showable: true},
		{code: name.KyberSwap, showable: true},
		{code: name.ShibaSwap, showable: true},
		{code: name.DodoV2, showable: true},
		{}, // deprecated 1inch
		{code: name.DeFiSwap, showable: true},
		{}, // deprecated clipper(legacy) placeholder
		{code: name.SynapseEth, showable: true},
		{code: name.Swapr, showable: true},
		{code: name.InnoswapEth, showable: false},
		{code: name.CurveV2, showable: true},
		{code: name.ClipperRfq, showable: true},
		{},
		{}, // deprecated hashflow
		{},
		{code: name.BancorV2, showable: false},
		{},
		{}, // deprecated altonomy
		{},
		{code: name.Psm, showable: true},
		{code: name.Frax, showable: true},
		{code: name.Verse, showable: true},
		{code: name.PancakeV2Eth, showable: true},
		{}, // deprecated saddle placeholder
		{code: name.KyberElastic, showable: false},
		{},
		{code: name.Lido, showable: true},
		{code: name.RocketPool, showable: true},
		{code: name.StakeWise, showable: false},
		{code: name.DodoV1, showable: true},
		{},
		{code: name.AaveV3, showable: true},
		{code: name.Solidly, showable: true},
		{code: name.PancakeV3Eth, showable: true},
		{code: name.BalancerV1, showable: false},
		{code: name.ApeswapEth, showable: true},
		{code: name.MaverickV1, showable: true},
		{code: name.BancorCarbon, showable: true},
		{code: name.Wombat, showable: false},
		{}, // deprecated smarDex(legacy) placeholder
		{code: name.TraderJoeV21, showable: true},
		{code: name.SolidlyV3, showable: true},
		{code: name.PolMigrator, showable: true},
		{code: name.HashflowV3, showable: true},
		{},
		{code: name.Native, showable: true},
		{code: name.SmarDexV2, showable: true},
		{code: name.SwaapV2, showable: true},
		{code: name.MaverickV2, showable: true},
		{code: name.Gsm, showable: true},
		{code: name.Woeth, showable: true},
		{code: name.Wusdm, showable: true},
		{code: name.LitePsm, showable: true},
		{code: name.ScrvUSD, showable: true},
		{code: name.Pendle, showable: true},
		{code: name.Venus, showable: true},
		{code: name.ElkEth, showable: true},
		{code: name.Treehouse, showable: true},
		{code: name.Usd0, showable: true},
		{code: name.Usdx, showable: true},
		{code: name.NativeV2, showable: false},
		{code: name.Wousd, showable: true},
	},
	chain.Bsc: {
		{code: name.Pancake, showable: true},
		{code: name.PancakeV2, showable: true},
		{code: name.Wbnb, showable: false, fixed: true},
		{code: name.Bakery, showable: true},
		{code: name.HyperJump, showable: true},
		{code: name.Impossible, showable: true},
		{code: name.Julswap, showable: true},
		{code: name.Acryptos, showable: true},
		{code: name.Apeswap, showable: true},
		{code: name.DodoV2Bsc, showable: true},
		{code: name.Ellipsis, showable: true},
		{code: name.MDexBsc, showable: true},
		{code: name.Nerve, showable: true},
		{code: name.Cafeswap, showable: true},
		{code: name.PantherSwap, showable: true},
		{code: name.Innoswap, showable: false},
		{code: name.Waultswap, showable: true},
		{code: name.Babyswap, showable: true},
		{code: name.Biswap, showable: true},
		{},
		{code: name.Acsi, showable: true},
		{code: name.Synapse, showable: true},
		{code: name.KyberSwapBsc, showable: true},
		{code: name.JetSwap, showable: true},
		{}, // deprecated 1inch placeholder
		{}, // deprecated wooV1 placeholder
		{code: name.DodoV1Bsc, showable: true},
		{}, // deprecated internal innoswap
		{code: name.KnightSwap, showable: true},
		{code: name.AutoShark, showable: true},
		{}, // FraxBsc few tvl
		{}, // deprecated altonomy
		{},
		{}, // deprecated hashflow
		{code: name.AnkrBsc, showable: true},
		{code: name.AnnexBsc, showable: true},
		{}, // deprecated KyberElastic
		{code: name.IzumiBsc, showable: true},
		{code: name.Nomiswap, showable: true},
		{}, // deprecated nomiswapStable placeholder
		{code: name.BabyDoge, showable: true},
		{code: name.WooV2Bsc, showable: true},
		{code: name.EllipsisV2, showable: true},
		{code: name.Thena, showable: true},
		{}, // deprecated Level placeholder
		{code: name.UniswapV3Bsc, showable: true},
		{code: name.PancakeV3, showable: true},
		{code: name.ThenaFusion, showable: true},
		{code: name.Lif3Bsc, showable: true},
		{code: name.Lif3V2Bsc, showable: true},
		{code: name.PancakeStableSwap, showable: true},
		{code: name.TraderJoeV21Bsc, showable: true},
		{code: name.OvernightBsc, showable: true},
		{code: name.Usdfi, showable: true},
		{code: name.MaverickV1Bsc, showable: true},
		{code: name.IzumiNewBsc, showable: true},
		{code: name.SmarDexBsc, showable: true},
		{code: name.ApeswapV3, showable: true},
		{code: name.HashflowV3Bsc, showable: true},
		{code: name.NativeBsc, showable: true},
		{code: name.Fraxswap, showable: true},
		{code: name.VenusBsc, showable: true},
		{code: name.ElkBsc, showable: true},
		{code: name.UsdxBsc, showable: true},
	},
	chain.Polygon: {
		{code: name.Wmatic, showable: false, fixed: true},
		{code: name.QuickSwap, showable: true},
		{code: name.SushiSwapPolygon, showable: true},
		{code: name.Cometh, showable: true},
		{code: name.Dfyn, showable: true},
		{code: name.PolyZap, showable: true},
		{code: name.CurvePolygon, showable: true},
		{code: name.ApeswapPolygon, showable: true},
		{code: name.WaultswapPolygon, showable: true},
		{code: name.KyberSwapPolygon, showable: true},
		{code: name.JetSwapPolygon, showable: true},
		{code: name.BalancerV2Polygon, showable: true},
		{code: name.SynapsePolygon, showable: true},
		{code: name.PolyCat, showable: true},
		{code: name.PolyDex, showable: true},
		{code: name.UniswapV3Polygon, showable: true},
		{code: name.ClipperRfqPolygon, showable: true},
		{code: name.AaveV2Polygon, showable: true},
		{code: name.DinoSwap, showable: false},
		{code: name.DodoV2Polygon, showable: true},
		{code: name.Gravity, showable: true},
		{}, // TODO Dfx few tvls
		{}, // deprecated hashflow
		{}, // deprecated altonomy
		{code: name.MeshSwap, showable: true},
		{code: name.Dystopia, showable: true},
		{}, // deprecated wooV1 placeholder
		{}, // deprecated clipperCove
		{code: name.FraxPolygon, showable: true},
		{code: name.QuickSwapV3, showable: true},
		{code: name.KyberElasticPolygon, showable: false},
		{code: name.Metavault, showable: true},
		{code: name.MmfPolygon, showable: true},
		{code: name.WooV2Polygon, showable: true},
		{code: name.DodoV1Polygon, showable: true},
		{code: name.AaveV3Polygon, showable: true},
		{code: name.SushiTridentPolygon, showable: true},
		{code: name.CurveV2Polygon, showable: true},
		{code: name.SushiStablePolygon, showable: true},
		{code: name.Lif3V2Polygon, showable: true},
		{code: name.OvernightPolygon, showable: true},
		{code: name.MantisSwap, showable: true},
		{code: name.Retro, showable: true},
		{code: name.CrowdSwap, showable: true},
		{code: name.SmarDexPolygon, showable: true},
		{code: name.ApeswapV3Polygon, showable: true},
		{code: name.Pearl, showable: true},
		{code: name.HashflowV3Polygon, showable: true},
		{code: name.NativePolygon, showable: true},
		{code: name.SwaapV2Polygon, showable: true},
		{code: name.VirtuSwapPolygon, showable: true},
		{code: name.WusdmPolygon, showable: true},
		{code: name.ElkPolygon, showable: true},
	},
	chain.Arbitrum: {
		{code: name.WethArb, showable: false, fixed: true},
		{code: name.SushiSwapArb, showable: true},
		{code: name.BalancerV2Arb, showable: true},
		{code: name.UniswapV3Arb, showable: true},
		{code: name.CurveArb, showable: true},
		{code: name.DodoV1Arb, showable: true},
		{code: name.SynapseArb, showable: true},
		{code: name.SwaprArb, showable: true},
		{code: name.GmxArb, showable: true},
		{}, // TODO legacy hashflow
		{code: name.KyberSwapArb, showable: true},
		{code: name.CurveV2Arb, showable: true},
		{code: name.FraxArb, showable: true},
		{}, // deprecated saddle placeholder
		{code: name.WooV2Arb, showable: true},
		{}, // deprecated kyberElastic placeholder
		{}, // deprecated shellV2
		{}, // deprecated clipperCove
		{code: name.ClipperRfqArb, showable: true},
		{code: name.SwapFish, showable: true},
		{code: name.Mycelium, showable: true},
		{code: name.TraderJoeV2Arb, showable: true},
		{code: name.DodoV2Arb, showable: true},
		{}, // deprecated izumi(legacy) placeholder
		{code: name.AaveV3Arb, showable: true},
		{code: name.ZyberSwap, showable: true},
		{code: name.ZyberSwapV2, showable: true},
		{code: name.Sterling, showable: true},
		{code: name.SolidLizard, showable: true},
		{code: name.ZyberSwapV3, showable: true},
		{code: name.MmfV2Arb, showable: true},
		{code: name.MmfV3Arb, showable: true},
		{code: name.ArbiDex, showable: true},
		{},
		{code: name.TraderJoeV21Arb, showable: true},
		{code: name.ArbiDexV3, showable: true},
		{code: name.Chronos, showable: true},
		{code: name.ApeswapArb, showable: true},
		{code: name.Ramses, showable: true},
		{code: name.OvernightArb, showable: true},
		{code: name.SushiTridentArb, showable: true},
		{code: name.SushiStableArb, showable: true},
		{code: name.CamelotV3Arb, showable: true},
		{code: name.MummyArb, showable: true},
		{code: name.CrowdSwapArb, showable: true},
		{code: name.SpartaDex, showable: true},
		{code: name.SmarDexArb, showable: true},
		{code: name.PancakeV2Arb, showable: true},
		{code: name.PancakeV3Arb, showable: true},
		{code: name.ChronosV3, showable: true},
		{}, // deprecated lighter
		{code: name.RamsesCL, showable: true},
		{}, // deprecated LevelV2 placeholder
		{code: name.Magic, showable: true},
		{code: name.GmxV2Arb, showable: true},
		{code: name.HashflowV3Arb, showable: true},
		{code: name.Arbswap, showable: true},
		{code: name.ArbswapStable, showable: true},
		{code: name.NativeArb, showable: true},
		{},
		{code: name.IzumiNewArb, showable: true},
		{code: name.SwaapV2Arb, showable: true},
		{},
		{code: name.InnoswapArb, showable: false},
		{code: name.Horiza, showable: true},
		{code: name.CamelotArb, showable: true},
		{code: name.TraderJoeV22Arb, showable: true},
		{code: name.MaverickV2Arb, showable: true},
		{code: name.SolidlyV3Arb, showable: true},
		{code: name.WusdmArb, showable: true},
		{code: name.ElkArb, showable: true},
		{code: name.UsdxArb, showable: true},
		{code: name.SparkPSMArb, showable: true},
	},
	chain.Base: {
		{code: name.WethBase, showable: false, fixed: true},
		{code: name.BaseSwap, showable: true},
		{code: name.SushiSwapV3Base, showable: true},
		{code: name.UniswapV3Base, showable: true},
		{code: name.BalancerV2Base, showable: true},
		{code: name.MaverickV1Base, showable: true},
		{code: name.AlienBase, showable: true},
		{code: name.SwapBased, showable: true},
		{code: name.SwapBasedV3, showable: true},
		{code: name.SynthSwap, showable: true},
		{code: name.SynthSwapV3, showable: true},
		{code: name.SynthSwapPerp, showable: true},
		{code: name.Aerodrome, showable: true},
		{code: name.SmarDexBase, showable: true},
		{code: name.CurveBase, showable: true},
		{code: name.CurveV2Base, showable: true},
		{code: name.Velocimeter, showable: true},
		{},
		{code: name.PancakeV2Base, showable: true},
		{code: name.PancakeV3Base, showable: true},
		{code: name.DackieV2, showable: true},
		{code: name.DackieV3, showable: true},
		{code: name.RocketSwap, showable: true},
		{code: name.WooV2Base, showable: true},
		{code: name.EqualizerBase, showable: true},
		{code: name.MoonBase, showable: true},
		{code: name.Area, showable: true},
		{code: name.MorphexBase, showable: true},
		{code: name.Voodoo, showable: true},
		{code: name.BaseSwapV3, showable: true},
		{code: name.CitadelSwap, showable: true},
		{},
		{code: name.VelocimeterGraphene, showable: true},
		{code: name.ClipperRfqBase, showable: true},
		{code: name.E3, showable: true},
		{code: name.UniswapV2Base, showable: true},
		{code: name.SolidlyV3Base, showable: true},
		{code: name.MaverickV2Base, showable: true},
		{code: name.WusdmBase, showable: true},
		{code: name.AlienBaseCarbon, showable: true},
		{code: name.AerodromeV3, showable: true},
		{code: name.ElkBase, showable: true},
		{code: name.OvernightBase, showable: true},
		{code: name.MemeBox, showable: true},
		{code: name.VirtualFun, showable: true},
		{code: name.SparkPSM, showable: true},
		{code: name.Wsoeth, showable: true},
		{code: name.SushiSwapBase, showable: true},
		{code: name.SwaapV2Base, showable: true},
	},
	chain.Telos: {
		{code: name.Wtlos, showable: false, fixed: true},
		{},
		{},
		{code: name.SushiSwapTelos, showable: false},
		{code: name.WagyuSwap, showable: true},
		{code: name.VelocoreStableTelos, showable: true},
		{code: name.VelocoreVolatileTelos, showable: true},
		{code: name.Symmetric, showable: true},
		{code: name.SwapSicleV3Telos, showable: true},
		{code: name.VelocimeterCarbon, showable: false},
		{code: name.Meridian, showable: true},
		{code: name.ElkTelos, showable: true},
	},
	chain.Linea: {
		{code: name.WethLinea, showable: false, fixed: true},
		{code: name.IzumiLinea, showable: true},
		{code: name.Horizon, showable: false},
		{code: name.SyncSwapClassicLinea, showable: true},
		{code: name.SyncSwapStableLinea, showable: true},
		{code: name.Echo, showable: true},
		{}, // deprecated wooV2
		{code: name.Vooi, showable: true},
		{code: name.VelocoreStable, showable: true},
		{code: name.VelocoreVolatile, showable: true},
		{}, // deprecated
		{code: name.SushiSwapV3Linea, showable: true},
		{code: name.KyberSwapLinea, showable: true},
		{code: name.PancakeV2Linea, showable: true},
		{code: name.PancakeV3Linea, showable: true},
		{code: name.MetavaultLinea, showable: true},
		{code: name.XFai, showable: true},
		{}, // deprecated
		{code: name.LynexV2, showable: true},
		{code: name.LynexFusion, showable: true},
		{code: name.Nile, showable: true},
		{code: name.NileCL, showable: true},
		{code: name.WooV2Linea, showable: true},
		{code: name.SyncSwapAquaV21Linea, showable: true},
		{code: name.OkuLinea, showable: true},
		{code: name.ElkLinea, showable: true},
		{code: name.OvernightLinea, showable: true},
	},
	chain.Optimism: {
		{code: name.WethOp, showable: false, fixed: true},
		{code: name.UniswapV3Op, showable: true},
		{code: name.CurveOp, showable: true},
		{code: name.SynapseOp, showable: true},
		{code: name.ZipSwap, showable: true},
		{code: name.ClipperRfqOp, showable: true},
		{}, // deprecated hashflow
		{code: name.Velodrome, showable: true},
		{code: name.BeethovenXOp, showable: true},
		{},
		{}, // deprecated clipperCove
		{}, // deprecated saddle
		{}, // deprecated kyberElastic
		{code: name.WooV2Op, showable: true},
		{code: name.Opx, showable: true},
		{code: name.AaveV3Op, showable: true},
		{code: name.MummyOp, showable: true},
		{code: name.OvernightOp, showable: true},
		{code: name.SushiTridentOp, showable: true},
		{code: name.SushiStableOp, showable: true},
		{code: name.VelodromeV2, showable: true},
		{code: name.HashflowV3Op, showable: true},
		{code: name.WombatOp, showable: true},
		{code: name.VelodromeV3, showable: true},
		{code: name.VelodromeV3New, showable: true},
		{code: name.SolidlyV3Op, showable: true},
		{code: name.WusdmOp, showable: true},
		{code: name.Synthetix, showable: true},
	},
	chain.Avalanche: {
		{code: name.Wavax, showable: false, fixed: true},
		{code: name.SushiSwapAvax, showable: true},
		{code: name.Pangolin, showable: true},
		{code: name.TraderJoe, showable: true},
		{code: name.Lydia, showable: true},
		{code: name.Baguette, showable: true},
		{code: name.InnoswapAvax, showable: false},
		{code: name.KyberSwapAvax, showable: true},
		{code: name.SynapseAvax, showable: true},
		{},
		{code: name.Axial, showable: true},
		{code: name.CurveAvax, showable: true},
		{code: name.AaveV2Avax, showable: true},
		{code: name.Canary, showable: true},
		{code: name.Elk, showable: true},
		{code: name.Olive, showable: true},
		{code: name.YetiSwap, showable: true},
		{},
		{code: name.Gmx, showable: true},
		{}, // disable EMBR
		{}, // deprecated wooV1 placeholder
		{code: name.AaveV3Avax, showable: true},
		{}, // deprecated hashflow
		{code: name.FraxAvax, showable: true},
		{code: name.TraderJoeV2Avax, showable: true},
		{code: name.WooV2Avax, showable: true},
		{}, // deprecated kyberElastic placeholder
		{}, // no tvl baymax
		{code: name.CurveV2Avax, showable: true},
		{code: name.SoliSnek, showable: true},
		{code: name.TraderJoeV21Avax, showable: true},
		{code: name.Glacier, showable: true},
		{code: name.BalancerV2Avax, showable: true},
		{},
		{},
		{code: name.HashflowV3Avax, showable: true},
		{},
		{code: name.NativeAvax, showable: true},
		{code: name.PharaohV3, showable: true},
		{code: name.TraderJoeV22Avax, showable: true},
		{code: name.UniswapV2Avax, showable: true},
		{code: name.UniswapV3Avax, showable: true},
	},
	chain.Fantom: {
		{code: name.Wftm, showable: false, fixed: true},
		{code: name.SpiritSwap, showable: true},
		{code: name.SpookySwap, showable: true},
		{code: name.SushiSwapFtm, showable: true},
		{code: name.CurveFtm, showable: true},
		{}, // deprecated waka
		{}, // deprecated synapse
		{code: name.JetSwapFtm, showable: true},
		{code: name.BeethovenX, showable: true},
		{code: name.HyperJumpFtm, showable: true},
		{code: name.PaintSwap, showable: true},
		{}, // low tvl iron
		{code: name.SolidlyFtm, showable: true},
		{}, // deprecated protoFi
		{code: name.WigoSwap, showable: true},
		{}, // deprecated saddle
		{code: name.Yoshi, showable: true},
		{}, // deprecated morpheusSwap
		{code: name.DarkKnight, showable: true},
		{code: name.Geist, showable: false},
		{code: name.SoulSwap, showable: true},
		{code: name.Excalibur, showable: true},
		{}, // deprecated wooV1
		{code: name.Tomb, showable: true},
		{code: name.KyberSwapFtm, showable: true},
		{code: name.SpiritSwapV2, showable: true},
		{code: name.FraxFtm, showable: true},
		{}, // deprecated kyberElastic
		{code: name.Equalizer, showable: true},
		{code: name.Mummy, showable: true},
		{}, // deprecated wooV2
		{}, // deprecated fusd
		{code: name.AaveV3Ftm, showable: true},
		{code: name.CurveV2Ftm, showable: true},
		{code: name.Morphex, showable: true},
		{code: name.Lif3Ftm, showable: true},
		{code: name.MummyV2, showable: true},
		{code: name.Equity, showable: true},
		{code: name.Skeleton, showable: true},
		{code: name.Fvm, showable: true},
		{code: name.SolidlyV3Ftm, showable: true},
		{code: name.Thick, showable: true},
		{code: name.E3Ftm, showable: true},
		{code: name.SpiritSwapV3, showable: true},
		{code: name.SpookyV3, showable: true},
		{code: name.MemeBoxFtm, showable: true},
	},
	chain.Kava: {
		{code: name.Wkava, showable: false, fixed: true},
		{code: name.CurveKava, showable: true},
		{code: name.Equilibre, showable: true},
		{code: name.SushiTridentKava, showable: true},
		{code: name.SushiStableKava, showable: true},
		{code: name.Kinetix, showable: true},
		{code: name.KinetixV3, showable: true},
		{code: name.KinetixPerp, showable: true},
	},
	chain.Sei: {
		{code: name.Wsei, showable: false, fixed: true},
		{code: name.DragonSwap, showable: true},
		{code: name.Jellyverse, showable: true},
		{code: name.Yaka, showable: true},
		{code: name.OkuSei, showable: true},
		{code: name.BancorCarbonSei, showable: true},
		{code: name.DragonSwapV2, showable: true},
	},
	chain.Zksync: {
		{code: name.WethZk, showable: false, fixed: true},
		{code: name.Koi, showable: true},
		{code: name.SyncSwapClassic, showable: true},
		{code: name.SyncSwapStable, showable: true},
		{code: name.SpaceFi, showable: true},
		{code: name.Velocore, showable: true},
		{}, // deprecated gemswap
		{code: name.IzumiZk, showable: true},
		{code: name.MaverickV1Zk, showable: true},
		{code: name.OvernightZk, showable: true},
		{code: name.WooV2Zk, showable: true},
		{code: name.EZKalibur, showable: true},
		{code: name.IzumiNewZk, showable: true},
		{code: name.PancakeV2Zk, showable: true},
		{code: name.PancakeV3Zk, showable: true},
		{code: name.VeSync, showable: true},
		{code: name.ZkSwap, showable: true},
		{code: name.VelocoreStableZk, showable: true},
		{code: name.VelocoreVolatileZk, showable: true},
		{code: name.Zkera, showable: true},
		{code: name.SyncSwapClassicV2, showable: true},
		{code: name.SyncSwapStableV2, showable: true},
		{code: name.SyncSwapAquaV2, showable: true},
		{code: name.SyncSwapAquaV21, showable: true},
		{code: name.UniswapV3ZK, showable: true},
	},
	chain.Scroll: {
		{code: name.WethScroll, showable: false, fixed: true},
		{code: name.SyncSwapClassicScroll, showable: true},
		{code: name.SyncSwapStableScroll, showable: true},
		{code: name.IzumiScroll, showable: true},
		{},
		{},
		{code: name.MetavaultScroll, showable: true},
		{code: name.Zebra, showable: true},
		{code: name.ZebraV2, showable: true},
		{code: name.Keller, showable: true},
		{code: name.KellerV3, showable: false},
		{code: name.SyncSwapAquaV21Scroll, showable: true},
		{code: name.Nuri, showable: true},
		{code: name.MaverickV2Scroll, showable: true},
		{code: name.Tokan, showable: true},
		{code: name.SushiSwapV3Scroll, showable: true},
		{code: name.UniswapV3Scroll, showable: true},
	},
	chain.Celo: {
		{code: name.Ubeswap, showable: true},
		{code: name.UniswapV3Celo, showable: true},
		{code: name.CurveCelo, showable: true},
		{code: name.Mobius, showable: false},
		{code: name.Mento, showable: true},
		{code: name.BancorCarbonCelo, showable: true},
	},
	chain.Aurora: {
		{code: name.WethAurora, showable: false, fixed: true},
		{code: name.WannaSwap, showable: true},
		{code: name.Trisolaris, showable: true},
		{code: name.TrisolarisStable, showable: true},
		{code: name.Amaterasu, showable: false},
		{code: name.Rose, showable: false},
		{code: name.SynapseAurora, showable: false},
		{code: name.DodoV1Aurora, showable: true},
		{code: name.DodoV2Aurora, showable: true},
		{code: name.AuroraSwap, showable: true},
		{code: name.Nearpad, showable: true},
		{code: name.FraxAurora, showable: false},
		{code: name.Bastion, showable: false},
		{code: name.CurveAurora, showable: true},
		{},
		{code: name.Arctic, showable: false},
	},
	chain.Cronos: {
		{code: name.Wcro, showable: false, fixed: true},
		{code: name.Vvs, showable: true},
		{code: name.MmfCronos, showable: true},
		{code: name.CronaSwap, showable: true},
		{code: name.Crodex, showable: true},
		{code: name.AnnexCronos, showable: true},
		{code: name.Ferro, showable: true},
	},
	chain.Harmony: {
		{code: name.Wone, showable: false, fixed: true},
		{code: name.SynapaseHarmony, showable: true},
		{code: name.CurveHarmony, showable: true},
		{code: name.CurveV2Harmony, showable: true},
		{code: name.SushiSwapHarmony, showable: true},
		{code: name.FoxSwap, showable: true},
		{code: name.ViperSwap, showable: true},
		{code: name.DeFiKingdoms, showable: true},
		{code: name.Defira, showable: true},
	},
	chain.Metis: {
		{code: name.Metis, showable: false, fixed: true},
		{code: name.Wmetis, showable: false, fixed: true},
		{code: name.Netswap, showable: true},
		{},
		{code: name.Hummus, showable: false},
		{code: name.Tethys, showable: true},
		{code: name.WmetisHercules, showable: false, fixed: true},
		{code: name.Hercules, showable: true},
		{code: name.Wagmi, showable: true},
		{code: name.HerculesV2, showable: true},
		{code: name.ElkMetis, showable: true},
	},
	chain.PolygonZk: {
		{code: name.WethPolygonZk, showable: false, fixed: true},
		{code: name.QuickSwapV3PolygonZk, showable: true},
		{code: name.DoveSwapV3, showable: true},
		{}, // mantis out of service
		{code: name.BalancerV2PolygonZk, showable: true},
		{code: name.Kokonut, showable: false}, // TODO kokonut
		{},                                    // wooV2 no tvl
		{code: name.PancakeV2PolygonZk, showable: true},
		{code: name.PancakeV3PolygonZk, showable: true},
		{code: name.QuickSwapPerp, showable: true},
		{code: name.SushiSwapV3PolygonZk, showable: true},
		{code: name.UniswapV3PolygonZk, showable: true},
	},
	chain.Gnosis: {
		{code: name.Wxdai, showable: false, fixed: true},
		{code: name.SushiSwapGnosis, showable: true},
		{code: name.Honeyswap, showable: true},
		{code: name.SwaprGnosis, showable: true},
		{code: name.CurveGnosis, showable: true},
		{code: name.CurveV2Gnosis, showable: true},
		{code: name.BalancerV2Gnosis, showable: true},
		{code: name.UniswapV3Gnosis, showable: true},
		{code: name.AaveV3Gnosis, showable: true},
		{code: name.Protocolink, showable: true},
		{code: name.USDCTransmuter, showable: true},
	},
	chain.OpBnb: {
		{code: name.WbnbOp, showable: false, fixed: true},
		{code: name.BinarySwap, showable: true},
		{code: name.LuigiSwap, showable: false},
		{code: name.CubiSwap, showable: true},
		{code: name.PancakeV2OpBnb, showable: true},
		{code: name.PancakeV3OpBnb, showable: true},
	},
	chain.Mantle: {
		{code: name.Wmnt, showable: false, fixed: true},
		{code: name.IzumiMantle, showable: true},
		{code: name.AgniFinance, showable: true},
		{code: name.FusionX, showable: true},
		{code: name.SwapSicleMantle, showable: true},
		{},
		{code: name.Ondo, showable: false},
		{code: name.MerchantMoe, showable: true},
		{code: name.VelocimeterMantle, showable: true},
		{code: name.Cleo, showable: true},
		{},
		{code: name.CleoV2, showable: true},
		{code: name.MethLab, showable: true},
		{code: name.MerchantMoeV22, showable: true},
		{code: name.WooV2Mantle, showable: true},
		{code: name.NativeMantle, showable: true},
		{code: name.FusionXV2, showable: true},
		{code: name.UniswapV3Mantle, showable: true},
	},
	chain.Manta: {
		{code: name.WethManta, showable: false, fixed: true},
		{code: name.Aperture, showable: true},
		{code: name.IzumiManta, showable: true},
		{code: name.QuickSwapManta, showable: true},
		{code: name.OkuManta, showable: true},
	},
	chain.Blast: {
		{code: name.WethBlast, showable: false, fixed: true},
		{},
		{code: name.Thruster, showable: true},
		{code: name.ThrusterV2, showable: true},
		{code: name.ThrusterV3, showable: true},
		{code: name.IzumiBlast, showable: true},
		{code: name.BlasterSwap, showable: true},
		{},
		{},
		{code: name.FenixV3, showable: true},
		{code: name.UniswapV3Blast, showable: true},
		{code: name.Fenix, showable: true},
		{code: name.BladeSwapV3, showable: true},
		{code: name.Ring, showable: false},
		{code: name.OvernightBlast, showable: true},
	},
	chain.Mode: {
		{code: name.WethMode, showable: false, fixed: true},
		{code: name.SupSwapV2, showable: true},
		{code: name.SupSwapV3, showable: true},
		{code: name.SwapModeV2, showable: true},
		{code: name.SwapModeV3, showable: true},
		{code: name.KimV2, showable: true},
		{code: name.KimV4, showable: true},
		{code: name.VelodromeV2Mode, showable: true},
		{code: name.MorphexMode, showable: true},
		{code: name.VelodromeV3Mode, showable: true},
	},
	chain.Rootstock: {
		{code: name.Wrbtc, showable: false, fixed: true},
		{code: name.OkuRsk, showable: true},
		{code: name.Sovryn, showable: true},
		{code: name.SushiSwapRsk, showable: true},
		{code: name.SushiSwapV3Rsk, showable: true},
		{code: name.ElkRsk, showable: true},
	},
	chain.OntEvm: {
		{code: name.Wone, showable: false, fixed: true},
		{code: name.IzumiOnt, showable: true},
	},
	chain.Moonriver: {
		{code: name.Wmovr, showable: false, fixed: true},
		{code: name.WmovrSushi, showable: false, fixed: true},
		{code: name.DodoV1Movr, showable: true},
		{code: name.DodoV2Movr, showable: true},
		{code: name.SushiSwapMovr, showable: true},
		{code: name.Zenlink, showable: true},
		{code: name.Huckleberry, showable: true},
		{code: name.Solarbeam, showable: true},
		{code: name.OneBeam, showable: true},
		{code: name.FraxMovr, showable: true},
	},
	chain.Gravity: {
		{code: name.Wg, showable: false, fixed: true},
		{code: name.IzumiGravity, showable: true},
		{code: name.CamelotGravity, showable: true},
		{code: name.CamelotV3Gravity, showable: true},
	},
	chain.Ape: {
		{code: name.Wape, showable: false, fixed: true},
		{code: name.Saru, showable: true},
		{code: name.CamelotApe, showable: true},
		{code: name.CamelotV3Ape, showable: true},
	},
	chain.Sonic: {
		{code: name.Ws, showable: false, fixed: true},
		{code: name.EqualizerSonic, showable: true},
		{code: name.SilverSwap, showable: true},
		{code: name.MetropolisV1, showable: true},
		{code: name.Metropolis, showable: true},
		{code: name.SpookySwapSonic, showable: true},
		{code: name.SpookyV3Sonic, showable: true},
		{code: name.WagmiSonic, showable: true},
		{code: name.UniswapV3Sonic, showable: true},
		{code: name.SolidlyV3Sonic, showable: true},
		{code: name.Dyorswap, showable: true},
		{code: name.BeethovenXSonic, showable: true},
		{code: name.SonicMarket, showable: true},
		{code: name.MemeBoxSonic, showable: true},
		{code: name.WooV2Sonic, showable: true},
		{code: name.Shadow, showable: true},
		{code: name.ThickV2, showable: true},
		{code: name.SwapX, showable: true},
		{code: name.SwapXCL, showable: true},
		{code: name.Wos, showable: true},
		{code: name.ShadowV2, showable: true},
		{code: name.DeFive, showable: true},
		{code: name.Navigator, showable: true},
	},
	chain.Bera: {
		{code: name.Wbera, showable: false, fixed: true},
		{code: name.KodiakV2, showable: true},
		{code: name.KodiakV3, showable: true},
		{code: name.Bulla, showable: true},
		{code: name.HoneySwap, showable: true},
		{code: name.BeraSwap, showable: true},
		{code: name.Burrbear, showable: true},
		{code: name.MemeSwap, showable: true},
	},
	chain.Uni: {
		{code: name.WethUni, showable: false, fixed: true},
		{code: name.UniswapV2Uni, showable: true},
		{code: name.UniswapV3Uni, showable: true},
		{code: name.Dyor, showable: true},
	},
	chain.Flare: {
		{code: name.Wflr, showable: false, fixed: true},
		{code: name.SparkDexV2, showable: true},
		{code: name.SparkDexV3, showable: true},
		{code: name.Blazeswap, showable: true},
		{code: name.EnosysDexV2, showable: true},
		{code: name.EnosysDexV3, showable: true},
	},
	chain.MonadTest: {
		{code: name.Wmon, showable: false, fixed: true},
		{code: name.UniswapV2MonadTest, showable: true},
		{code: name.UniswapV3MonadTest, showable: true},
		{code: name.PancakeV2MonadTest, showable: true},
		{code: name.BeanV2MonadTest, showable: true},
		{code: name.LfjV22MonadTest, showable: true},
	},
}

var disabledOfChain map[chain.ChainId][]name.ProtocolName = map[chain.ChainId][]name.ProtocolName{
	chain.Eth: {},
}

func ShowableDexes(chainId chain.ChainId) []IndexedDex {
	dexes, ok := dexesOfChain[chainId]
	if !ok {
		panic(chain.UnsupportedChainError(chainId))
	}
	disabled := disabledOfChain[chainId]
	result := make([]IndexedDex, 0, len(dexes)-len(disabled))
	for i, dex := range dexes {
		if dex.showable && !slices.Contains(disabled, dex.code) {
			result = append(result, IndexedDex{
				Index: i,
				Code:  dex.code,
				Name:  string(dex.code),
			})
		}
	}
	return result
}

func DisabledDexes(chainId chain.ChainId, indices []int) set.Set[name.ProtocolName] {
	return findDexes(chainId, func(i int, dex Dex) bool {
		return !dex.fixed && slices.Contains(indices, i)
	})
}

func DisabledDexesWithEnabled(chainId chain.ChainId, indices []int) set.Set[name.ProtocolName] {
	return findDexes(chainId, func(i int, dex Dex) bool {
		return !dex.fixed && !slices.Contains(indices, i)
	})
}

var PriorityDexes = DisabledDexes // same logic

func findDexes(chainId chain.ChainId, predicate func(i int, dex Dex) bool) set.Set[name.ProtocolName] {
	dexes, ok := dexesOfChain[chainId]
	if !ok {
		panic(chain.UnsupportedChainError(chainId))
	}
	names := set.NewMapSet[name.ProtocolName]()
	for i, dex := range dexes {
		if predicate(i, dex) {
			names.Add(dex.code)
		}
	}
	return names
}

func DexOutputs(chainId chain.ChainId, outputs map[string]*big.Int) []trade.DexOutput {
	dexes := ShowableDexes(chainId)
	result := make([]trade.DexOutput, 0, len(dexes))
	for _, dex := range dexes {
		if output, ok := outputs[dex.Name]; ok {
			result = append(result, trade.DexOutput{
				Index:  dex.Index,
				Code:   dex.Name,
				Amount: output.String(),
			})
		}
	}
	return result
}
