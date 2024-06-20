package route

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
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

	subRoutes []*subRoute
	involved  map[string]set.Set[common.Address]
	outputs   distribution.ComputationOutputs[*Route]
	// h         string
}

func NewRoute(from token.Token, to token.Token, partition uint8, pricesToNative map[common.Address]*big.Int, gasPrice *big.Int) *Route {
	return &Route{
		from:           from,
		to:             to,
		partition:      partition,
		pricesToNative: pricesToNative,
		gasPrice:       gasPrice,
		subRoutes:      make([]*subRoute, 0),
		involved:       make(map[string]set.Set[common.Address]),
	}
}

func (r *Route) EnsureOrDispose(reg protocol.Registry, c Connectors, partition uint8, b *Builder) *Route {
	from := r.from
	for _, connector := range c {
		protocols := b.findProtocols(reg, from, connector, r.involved)
		if len(protocols) == 0 {
			return nil
		}
		r.subRoutes = append(r.subRoutes, b.buildSubRoute(from, connector, partition, protocols, r))
		from = connector
	}
	protocols := b.findProtocols(reg, from, r.to, r.involved)
	if len(protocols) == 0 {
		return nil
	}
	r.subRoutes = append(r.subRoutes, b.buildSubRoute(from, r.to, partition, protocols, r))
	return r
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

// func (r *Route) hash() string {
// 	if r.h == "" {
// 		h := sha1.New()
// 		h.Write(r.from.Address().Bytes())
// 		for _, sr := range r.subRoutes {
// 			h.Write([]byte(sr.hash()))
// 		}
// 		h.Write(r.to.Address().Bytes())
// 		r.h = hex.EncodeToString(h.Sum(nil))
// 	}
// 	return r.h
// }

func (r *Route) Exclusive() bool {
	return false // TODO changeable
}

func (r *Route) WithinProtocols(names set.Set[name.ProtocolName], part uint8) bool {
	return slices.Every(r.subRoutes, func(_ int, e *subRoute) bool {
		return e.withinProtocols(names, part-1)
	})
}

func (r *Route) BuildCalls(b *trade.CallsBuilder, part uint8) {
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
	subRoutes := make([]trade.SubRoute, 0, len(r.subRoutes))
	idx := parts - 1

	for i := 0; i < len(r.subRoutes); i++ {
		sr := r.subRoutes[i]
		desc := sr.description(idx)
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
	if output.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Set(distribution.MinValue)
	}
	return new(big.Int).Sub(output, gasFactor)
}

func overlap(reg protocol.Registry, first *Route, second *Route) bool {
	for _, firstSubRoute := range first.subRoutes {
		for _, secondSubRoute := range second.subRoutes {
			if firstSubRoute.conflicts(secondSubRoute) {
				return true
			}
		}
	}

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
			// if intersection.Size() == 0 {
			// 	continue
			// } else if p.Flags().Multiple && intersection.Size() <= 2 {
			// 	continue
			// } else {
			// 	return true
			// }
			return intersection.Size() > 0
		}
	}
	return false
}

func Reduce(reg protocol.Registry, routes []*Route) []*Route {
	outputs := make([]*big.Int, len(routes))
	for i, r := range routes {
		outputs[i] = r.maxOutput()
	}

	removed := set.NewMapSet[*Route]()
	for i := 0; i < len(routes); i++ {
		first := routes[i]
		if !removed.Has(first) {
			for j := i + 1; j < len(routes); j++ {
				second := routes[j]
				if !removed.Has(second) && overlap(reg, first, second) {
					if outputs[i].Cmp(outputs[j]) >= 0 {
						removed.Add(second)
					} else {
						removed.Add(first)
						break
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
