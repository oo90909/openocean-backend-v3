package route

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type Route struct {
	from           token.Token
	to             token.Token
	partition      uint8
	pricesToNative map[common.Address]*big.Int
	gasPrice       *big.Int
	exclusive      bool

	subRoutes []*subRoute
	involved  map[string]set.Set[common.Address]
	outputs   distribution.ComputationOutputs[*Route]
}

func (r *Route) Compute(amount *big.Int, blockNumber uint64) *Route {
	if r.outputs == nil {
		r.outputs = distribution.NewLazyComputationOutputs(
			r,
			amount,
			r.partition,
			func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
				output := new(big.Int).Set(input)
				gas := new(big.Int)
				var prev *subRoute
				for j, sr := range r.subRoutes {
					var next *subRoute
					if j < len(r.subRoutes)-1 {
						next = r.subRoutes[j+1]
					}
					sr = sr.compute(i, output, blockNumber, prev, next)
					output = sr.output(i)
					gas = gas.Add(gas, sr.estimatedGas(i))
					prev = sr
				}
				return output, gas, nil
			},
		)
	}
	return r
}

func (r *Route) Outputs() distribution.ComputationOutputs[*Route] {
	return r.outputs
}

func (r *Route) Partition() uint8 {
	return r.partition
}

func (r *Route) Exclusive() bool {
	return r.exclusive
}

func (r *Route) WithinProtocols(predicate protocol.Predicate, part uint8) bool {
	return slices.Every(r.subRoutes, func(_ int, e *subRoute) bool {
		return e.withinProtocols(predicate, part-1)
	})
}

func (r *Route) BuildCalls(b *trade.CallsBuilder, part uint8) {
	defer r.setConnectorEdges()

	for i, sr := range r.subRoutes {
		var prev, next *subRoute
		if i > 0 {
			prev = r.subRoutes[i-1]
		}
		if i < len(r.subRoutes)-1 {
			next = r.subRoutes[i+1]
		}
		sr.buildCalls(b, part-1, prev, next)
	}
}

func (r *Route) Description(parts uint8) trade.Route {
	defer r.setConnectorEdges()

	subRoutes := make([]trade.SubRoute, 0, len(r.subRoutes))
	idx := parts - 1

	for i := 0; i < len(r.subRoutes); i++ {
		sr := r.subRoutes[i]
		desc := sr.description(idx)
		if len(desc.Dexes) == 0 {
			continue
		}
		var prev, next *subRoute
		if i > 0 {
			prev = r.subRoutes[i-1]
		}
		if i < len(r.subRoutes)-1 {
			next = r.subRoutes[i+1]
		}

		if prev == nil && next == nil {
			subRoutes = append(subRoutes, desc)
		} else if len(desc.Dexes) == 1 && desc.Dexes[0].Native {
			if prev == nil {
				sibling := next.description(idx)
				sibling.From = desc.From
				subRoutes = append(subRoutes, sibling)
				i++
			} else {
				subRoutes[len(subRoutes)-1].To = desc.To
			}
		} else {
			subRoutes = append(subRoutes, desc)
		}
	}

	return trade.Route{
		Parts:      parts,
		Percentage: float32(parts) * 100 / float32(r.partition),
		SubRoutes:  subRoutes,
	}
}

func (r *Route) setConnectorEdges() {
	// if config.Master() {
	// 	go func() {
	// 		d := ConnectorsDiscovererOfChain(r.from.ChainId()).(*graphConnectorsDiscoverer)
	// 		for _, sr := range r.subRoutes {
	// 			d.ch <- [2]token.Token{sr.from, sr.to}
	// 		}
	// 	}()
	// }
}

func (r *Route) maxOutput() *big.Int {
	output, gas, _ := r.outputs.Output(r.partition - 1)
	priceToNative, ok := r.pricesToNative[r.to.Address()]
	if !ok {
		priceToNative = constants.BigZero
	}
	gasPrice := r.gasPrice
	if gasPrice == nil {
		gasPrice = constants.BigZero
	}
	gasFactor := new(big.Int).Mul(gas, priceToNative)
	gasFactor = gasFactor.Mul(gasFactor, gasPrice)
	gasFactor = gasFactor.Div(gasFactor, distribution.GasFactor)
	if output.Sign() == 0 {
		return new(big.Int).Set(distribution.MinValue)
	}
	return new(big.Int).Sub(output, gasFactor)
}

type noopProtocol struct {
	protocol.Protocol
}

func (*noopProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	return nil
}

// func (r *Route) reduce(ps set.Set[protocol.Protocol]) *Route {
// 	for _, sr := range r.subRoutes {
// 		for i, p := range sr.protocols {
// 			if ps.Has(p) {
// 				sr.protocols[i] = &noopProtocol{Protocol: p}
// 			}
// 		}
// 	}
// 	return r
// }

func overlap(reg protocol.Registry, first *Route, second *Route) (bool, set.Set[protocol.Protocol]) {
	for _, firstSubRoute := range first.subRoutes {
		for _, secondSubRoute := range second.subRoutes {
			if firstSubRoute.conflicts(secondSubRoute) {
				return true, nil
			}
		}
	}

	ps := set.NewMapSet[protocol.Protocol]()
	for id, firstInvolved := range first.involved {
		p, ok := reg.GetProtocol(id)
		if !ok {
			continue
		}
		f := p.Factory().Flags()
		if f.Wrapping || f.Rfq {
			// TODO check logic?
			continue
		}
		secondInvolved, ok := second.involved[id]
		if ok {
			intersection := firstInvolved.Intersect(secondInvolved)
			if intersection.Size() > 0 {
				ps.Add(p)
			}
		}
	}
	return false, ps
}

func Reduce(reg protocol.Registry, routes []*Route) []*Route {
	outputs := make([]*big.Int, len(routes))
	for i, r := range routes {
		outputs[i] = r.maxOutput()
	}

	removed := set.NewMapSet[*Route]()
	for i := range routes {
		first := routes[i]
		if !removed.Has(first) {
			for j := i + 1; j < len(routes); j++ {
				second := routes[j]
				if !removed.Has(second) {
					if ok, _ := overlap(reg, first, second); ok {
						if outputs[i].Cmp(outputs[j]) >= 0 {
							removed.Add(second)
						} else {
							removed.Add(first)
							break
						}
						// } else if ps.Size() > 0 {
						// 	if outputs[i].Cmp(outputs[j]) >= 0 {
						// 		second.reduce(ps)
						// 	} else {
						// 		first.reduce(ps)
						// 		break
						// 	} // TODO further tuning
					}
				}
			}
		}
	}
	reduced := make([]*Route, 0, len(routes)-removed.Size())
	for _, r := range routes {
		if !removed.Has(r) {
			r.involved = nil // help gc
			reduced = append(reduced, r)
		}
	}
	return reduced
}

func DirectRoutes(routes []*Route, from token.Token, to token.Token) []*Route {
	directs := make([]*Route, 0)
	for _, r := range routes {
		if len(r.subRoutes) <= 2 {
			if sr := r.subRoutes[0]; sr.from.Equals(from) && sr.to.Equals(to) || equivalent(sr.to, from) || equivalent(sr.to, to) {
				directs = append(directs, r)
			}
		}
	}
	return directs
}

func DirectOutputs(routes []*Route, from token.Token, to token.Token) []distribution.ComputationOutputs[protocol.Protocol] {
	outputs := make([]distribution.ComputationOutputs[protocol.Protocol], 0)
	subRoutes := set.NewMapSet[*subRoute]()
	for _, r := range routes {
		for _, sr := range r.subRoutes {
			if equivalent(sr.from, from) && equivalent(sr.to, to) && !subRoutes.Has(sr) {
				outputs = append(outputs, sr.maximums...)
				subRoutes.Add(sr)
			}
		}
	}
	return outputs
}

func equivalent(a, b token.Token) bool {
	return a.Equals(b) || a.Equals(b.Wrapped()) || b.Equals(a.Wrapped())
}
