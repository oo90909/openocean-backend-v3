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
	amount     *big.Int
	connectors route.Connectors
	deepLevel  uint8
	gasPrice   *big.Int
	disabled   set.Set[name.ProtocolName]
	predicate  protocol.Predicate

	fromConnector token.Token // TODO underlying
	toConnector   token.Token
	routes        []*route.Route
	distribution  distribution.Distribution
}

func (pf *pathFinder) findRoutes(pricesToNative map[string]*big.Int) {
	excluded, _ := route.Connectors{pf.from, pf.to}.Append(pf.fromConnector, pf.toConnector)
	stables := excluded.StableCount()

	for level := uint8(0); level <= pf.deepLevel; level++ {
		cs := pf.connectors.Partition(level, stables)

		for _, c := range cs {
			// check connectors hash
			if r := pf.buildRoute(pricesToNative, c); r != nil {
				pf.routes = append(pf.routes, r)
			}
			if !pf.to.Equals(pf.fromConnector) {

			}
		}
	}
}

func (pf *pathFinder) buildRoute(pricesToNative map[string]*big.Int, c route.Connectors) *route.Route {
	r := route.NewRoute(pf.from, pf.to, 10, pricesToNative, pf.gasPrice)
	return r.EnsureOrDispose(pf.ctx, c, 20, pf.disabled, pf.predicate, nil) // TODO
}

func (pf *pathFinder) pricesToNative() map[string]*big.Int {
	connectors, _ := pf.connectors.Append(pf.to, pf.fromConnector, pf.toConnector)
	prices := pf.ctx.Oracle().PricesToNative(connectors...)
	result := make(map[string]*big.Int, 0)
	for i, p := range prices {
		result[connectors[i].Address().Hex()] = p
	}
	return result
}
