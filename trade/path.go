package trade

import (
	"math/big"

	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/route"
	"backend.v3/token"
)

type pathFinder struct {
	ctx        protocol.Context
	from       token.Token
	to         token.Token
	connectors route.Connectors
	deepLevel  uint8
	gasPrice   *big.Int
	builder    *route.Builder

	fromConnector  token.Token
	toConnector    token.Token
	pricesToNative map[string]*big.Int
	routes         []*route.Route

	distribution distribution.Distribution
}

func newPathFinder(
	ctx protocol.Context,
	from token.Token,
	to token.Token,
	amount *big.Int,
	connectors route.Connectors,
	deepLevel uint8,
	gasPrice *big.Int,
	disabled set.Set[name.ProtocolName],
	predicate protocol.Predicate,
) *pathFinder {
	return &pathFinder{
		ctx:        ctx,
		from:       from,
		to:         to,
		connectors: connectors,
		deepLevel:  deepLevel,
		gasPrice:   gasPrice,
		builder:    route.NewBuilder(disabled, predicate),
	}
}

func (pf *pathFinder) ensure() *pathFinder {
	pf.ensureConnectors()
	pf.ensurePricesToNative()
	pf.ensureRoutes()
	return pf
}

func (pf *pathFinder) ensureConnectors() {
	if pf.fromConnector == nil && pf.toConnector == nil {
		pf.fromConnector = pf.ctx.UnderlyingOf(pf.from)
		pf.toConnector = pf.ctx.UnderlyingOf(pf.to)
	}
}

func (pf *pathFinder) ensurePricesToNative() {
	if pf.pricesToNative == nil {
		connectors, _ := pf.connectors.AddLast(pf.to, pf.fromConnector, pf.toConnector)
		prices := pf.ctx.Oracle().PricesToNative(connectors...)
		pricesToNative := make(map[string]*big.Int, 0)
		for i, p := range prices {
			pricesToNative[connectors[i].Address().Hex()] = p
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
				firstAdded := false
				lastAdded := false
				if !pf.to.Equals(pf.fromConnector) {
					c, firstAdded = c.AddFirst(pf.fromConnector)
				}
				if !pf.from.Equals(pf.toConnector) {
					c, lastAdded = c.AddLast(pf.toConnector)
				}
				if firstAdded || lastAdded {
					cs = append(cs, c)
				}
			}

			for _, c := range cs {
				hash := c.Hash()
				if !hashes.Has(hash) {
					r := route.NewRoute(pf.from, pf.to, 10, pf.pricesToNative, pf.gasPrice).EnsureOrDispose(pf.ctx, c, 20, pf.builder)
					if r != nil {
						routes = append(routes, r)
					}
					hashes.Add(hash)
				}
			}
		}

		pf.routes = routes
	}
}
