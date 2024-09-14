package swap

import (
	"math/big"

	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/state"
)

type compositePathFinder struct {
	ctx     protocol.Context
	finders []*pathFinder
}

func (pf *compositePathFinder) ensure() *compositePathFinder {
	for _, f := range pf.finders {
		f.ensureConnectors()
		f.ensurePricesToNative()
		f.ensureRoutes()
	}
	pf.ensureStates()
	return pf
}

func (pf *compositePathFinder) ensureStates() {
	ids := set.NewMapSet[string]()
	var protocols []protocol.Protocol
	for _, f := range pf.finders {
		for _, b := range f.builders {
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
	}
	pf.ctx.UpdateStates(protocols...)
}

func (pf *compositePathFinder) compute(amounts []*big.Int, blockNumber uint64) *compositePathFinder {
	for i, f := range pf.finders {
		f.compute(amounts[i], blockNumber)
	}
	return pf
}
