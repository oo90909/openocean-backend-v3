package swap

import (
	"math/big"
	"math/rand"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/route"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type pathFinder struct {
	ctx        protocol.Context
	from       token.Token
	to         token.Token
	connectors route.Connectors
	deepLevel  uint8
	partition  uint8
	gasPrice   *big.Int
	builders   []route.Builder

	fromConnector  token.Token
	toConnector    token.Token
	pricesToNative map[common.Address]*big.Int
	routes         []*route.Route
	directRoutes   []*route.Route

	distribution distribution.Distribution
}

func newPathFinder(
	ctx protocol.Context,
	from token.Token,
	to token.Token,
	connectors route.Connectors,
	deepLevel uint8,
	partition uint8,
	gasPrice *big.Int,
	builders ...route.Builder,
) *pathFinder {
	return &pathFinder{
		ctx:        ctx,
		from:       from,
		to:         to,
		connectors: connectors.Exclude(from, to),
		deepLevel:  deepLevel,
		partition:  partition,
		gasPrice:   gasPrice,
		builders:   builders,
	}
}

func (pf *pathFinder) output() *big.Int {
	if pf.distribution == nil {
		return constants.BigZero
	}
	return pf.distribution.Output()
}

func (pf *pathFinder) estimatedGas() *big.Int {
	if pf.distribution == nil {
		return constants.BigZero
	}
	return pf.distribution.EstimatedGas()
}

func (pf *pathFinder) protocolOutputs() []distribution.ComputationOutputs[protocol.Protocol] {
	return route.DirectOutputs(pf.directRoutes, pf.from, pf.to)
}

func (pf *pathFinder) ensure() *pathFinder {
	pf.ensureConnectors()
	pf.ensurePricesToNative()
	pf.ensureRoutes()
	pf.ensureStates()
	return pf
}

func (pf *pathFinder) ensureConnectors() {
	if pf.fromConnector == nil && pf.toConnector == nil {
		if pf.from.Native() {
			pf.fromConnector = pf.from.Wrapped()
		} else {
			pf.fromConnector = pf.ctx.UnderlyingOf(pf.from)
		}
		if pf.to.Native() {
			pf.toConnector = pf.to.Wrapped()
		} else {
			pf.toConnector = pf.ctx.UnderlyingOf(pf.to)
		}
	}
	// depth := pf.deepLevel
	// if pf.fromConnector != nil || pf.toConnector != nil {
	// 	depth++
	// }
	// d := route.ConnectorsDiscovererOfChain(pf.ctx.ChainId())
	// pf.connectors = d.DiscoverConnectors(pf.from, pf.to, pf.connectors, int(depth))
}

func (pf *pathFinder) ensurePricesToNative() {
	if pf.pricesToNative == nil {
		connectors, _ := pf.connectors.AddLast(pf.from, pf.to, pf.fromConnector, pf.toConnector)
		prices := pf.ctx.Oracle().PricesToNative(connectors...)
		pricesToNative := make(map[common.Address]*big.Int)
		for i, p := range prices {
			pricesToNative[connectors[i].Address()] = p
		}
		pf.pricesToNative = pricesToNative
	}
}

func (pf *pathFinder) ensureRoutes() {
	if pf.routes == nil {
		routes := make([]*route.Route, 0)
		excluded, _ := route.Connectors{pf.from, pf.to}.AddLast(pf.fromConnector, pf.toConnector)
		stables := excluded.StableCount()
		hashes := set.NewMapSet[string]()

		for level := uint8(0); level <= pf.deepLevel; level++ {
			cs := pf.connectors.Partition(level, stables)
			for _, c := range cs[:] {
				var both route.Connectors
				if !pf.to.Equals(pf.fromConnector) {
					if v, added := c.AddFirst(pf.fromConnector); added {
						cs = append(cs, v)
						both = v
					}
				}
				if !pf.from.Equals(pf.toConnector) {
					if v, added := c.AddLast(pf.toConnector); added {
						cs = append(cs, v)
						both, _ = both.AddLast(pf.toConnector)
					}
				}
				if len(both)-len(c) == 2 {
					cs = append(cs, both)
				}
			}

			for _, c := range cs {
				hash := c.Hash()
				if !hashes.Has(hash) {
					for _, b := range pf.builders {
						r := b.Build(pf.from, pf.to, pf.partition, pf.pricesToNative, pf.gasPrice)
						if r = b.EnsureOrDispose(pf.ctx, c, r); r != nil {
							routes = append(routes, r)
						}
					}
					hashes.Add(hash)
				}
			}
		}

		pf.routes = routes
		pf.directRoutes = route.DirectRoutes(routes, pf.from, pf.to)
	}
}

func (pf *pathFinder) ensureStates() {
	ids := set.NewMapSet[string]()
	var protocols []protocol.Protocol
	for _, b := range pf.builders {
		protocols = append(protocols, b.Protocols(func(p protocol.Protocol) bool {
			id := p.Id()
			if ids.Has(id) {
				return false
			}
			if aware, ok := p.(state.StateAware); ok && aware.Stale() {
				return ids.Add(id)
			}
			return false
		})...)
	}
	pf.ctx.UpdateStates(protocols...)
}

func (pf *pathFinder) compute(amount *big.Int, blockNumber uint64) *pathFinder {
	if len(pf.routes) > 0 {
		routes := pf.routes
		for _, r := range routes {
			r.Compute(amount, blockNumber)
		}
		routes = route.Reduce(pf.ctx, routes)
		outputs := make([]distribution.ComputationOutputs[*route.Route], len(routes))
		for i, r := range routes {
			outputs[i] = r.Outputs()
		}
		dist := distribution.NewSimpleDistribution(outputs, pf.partition)
		pf.distribution = dist.Compute(pf.pricesToNative[pf.to.Address()], pf.gasPrice)
		pf.routes = routes
	}
	return pf
}

func (pf *pathFinder) withinProtocols(predicate protocol.Predicate) bool {
	if pf.distribution != nil {
		return slices.Every(pf.distribution.Distribution(), func(i int, e uint8) bool {
			return e == 0 || pf.routes[i].WithinProtocols(predicate, e)
		})
	}
	return false
}

func (pf *pathFinder) buildCalls(b *trade.CallsBuilder) *trade.CallsBuilder {
	d := make(trade.Distributed[*route.Route], 0, 1)
	partition := pf.partition
	for i, part := range pf.distribution.Distribution() {
		if part > 0 {
			d = append(d, trade.DistributedValue[*route.Route]{Index: i, Partition: partition, Part: part, Value: pf.routes[i]})
			partition -= part
		}
	}

	// eagerly set flags unsupported chains
	chainId := pf.ctx.ChainId()
	if chainId.DisableUniswapV2Call() {
		b.Flags = b.Flags.Set(trade.DisableUniswapV2Caller)
	}
	if chainId.DisableUniswapV3Call() {
		b.Flags = b.Flags.Set(trade.DisableUniswapV3Caller)
	}

	d.Range(func(index int, part uint8, value *route.Route, cd trade.CallDistribution) {
		b.SetRouteDistribution(cd)
		value.BuildCalls(b, part)
	})
	return b
}

func (pf *pathFinder) description() trade.Path {
	routes := make([]trade.Route, 0, 1)
	if pf.distribution != nil {
		for i, parts := range pf.distribution.Distribution() {
			if parts > 0 {
				routes = append(routes, pf.routes[i].Description(parts))
			}
		}
	}
	return trade.Path{
		From:   pf.from.Hex(),
		To:     pf.to.Hex(),
		Parts:  pf.partition,
		Routes: routes,
	}
}

func (pf *pathFinder) tradingFeeChargeable() bool {
	if pf.distribution == nil || pf.withinProtocols(func(p protocol.Protocol) bool {
		return p.Flags().Slipless
	}) {
		return false
	}
	// TODO other conditions
	return true
}

func protocolPredicate(flags trade.SwapFlags) protocol.Predicate {
	if flags.IsSet(trade.DisableRfqProtocols) {
		return func(p protocol.Protocol) bool {
			return !p.Factory().Flags().Rfq
		}
	}
	return nil
}

func estimatedGas(pf *pathFinder) *big.Int {
	gas := pf.estimatedGas()
	if gas == nil {
		gas = constants.BigZero
	}
	if base, ok := gasstation.Base(pf.ctx.ChainId()); ok {
		gas = base.Add(base, gas)
	}
	return randomizeGas(gas)
}

func randomizeGas(gas *big.Int) *big.Int {
	return new(big.Int).Add(gas, big.NewInt(rand.Int63n(2000)+9000)) // gas + rand[9000, 11000)
}
