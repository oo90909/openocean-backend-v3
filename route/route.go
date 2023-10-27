package route

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"golang.org/x/exp/slices"
)

type Builder struct {
	disabled  set.Set[name.ProtocolName]
	predicate protocol.Predicate
	protocols map[string][]protocol.Protocol
	subRoutes map[string]map[string]*SubRoute
}

func NewBuilder(disabled set.Set[name.ProtocolName], predicate protocol.Predicate) *Builder {
	if predicate == nil {
		predicate = func(p protocol.Protocol) bool { return true }
	}
	return &Builder{
		disabled:  disabled,
		predicate: predicate,
		protocols: make(map[string][]protocol.Protocol),
		subRoutes: make(map[string]map[string]*SubRoute),
	}
}

func (b *Builder) findProtocols(
	reg protocol.Registry,
	from token.Token,
	to token.Token,
	involved map[string]set.Set[token.Token],
) []protocol.Protocol {
	pair := fmt.Sprintf("%s_%s", from.Address(), to.Address())
	protocols, ok := b.protocols[pair]
	if ok {
		return protocols
	}

	predicate := b.predicate.And(func(p protocol.Protocol) bool {
		for _, rp := range protocol.RealProtocols(p) {
			tokens, ok := involved[rp.Id()]
			if !ok {
				tokens = set.NewMapSet[token.Token]()
			}
			// if tokens.Has(from) && tokens.Has(to) {
			// 	return false
			// }
			// if !rp.Flags().Multiple && (tokens.Has(from) || tokens.Has(to)) {
			// 	return false
			// }
			if rp.Flags().Multiple {
				return true
			} else if tokens.Has(from) || tokens.Has(to) {
				return false
			}
			tokens.Add(from)
			tokens.Add(to)
			if !ok {
				involved[rp.Id()] = tokens
			}
		}
		return true
	})

	protocols = reg.FindProtocols(from, to, b.disabled, predicate)
	slices.SortFunc(protocols, func(a, b protocol.Protocol) int {
		return strings.Compare(a.Id(), b.Id())
	})

	b.protocols[pair] = protocols
	return protocols
}

func (re *Builder) buildSubRoute(from token.Token, to token.Token, partition uint8, protocols []protocol.Protocol, r *Route) *SubRoute {
	sr := &SubRoute{
		from:      from,
		to:        to,
		partition: partition,
		protocols: protocols,
		parent:    r,
		dists:     make([]distribution.Distribution, r.partition),
	}

	prev := ""
	if len(r.subRoutes) > 0 {
		h := sha1.New()
		for _, sr := range r.subRoutes {
			h.Write([]byte(sr.hash()))
		}
		prev = hex.EncodeToString(h.Sum(nil))
	}
	hash := sr.hash()
	if curr, ok := re.subRoutes[prev]; ok {
		if exist, ok := curr[hash]; ok {
			return exist
		} else {
			curr[hash] = sr
		}
	} else {
		curr = make(map[string]*SubRoute)
		curr[hash] = sr
		re.subRoutes[prev] = curr
	}

	return sr
}

type Route struct {
	from           token.Token
	to             token.Token
	partition      uint8
	pricesToNative map[string]*big.Int
	gasPrice       *big.Int

	subRoutes []*SubRoute
	involved  map[string]set.Set[token.Token]
	outputs   distribution.ComputationOutputs[*Route]
	// h         string
}

func NewRoute(from token.Token, to token.Token, partition uint8, pricesToNative map[string]*big.Int, gasPrice *big.Int) *Route {
	return &Route{
		from:           from,
		to:             to,
		partition:      partition,
		pricesToNative: pricesToNative,
		gasPrice:       gasPrice,
		subRoutes:      make([]*SubRoute, 0),
		involved:       make(map[string]set.Set[token.Token]),
	}
}

func (r *Route) EnsureOrDispose(reg protocol.Registry, c Connectors, partition uint8, disabled set.Set[name.ProtocolName], predicate protocol.Predicate, re *Builder) *Route {
	from := r.from
	for _, connector := range c {
		protocols := re.findProtocols(reg, from, connector, r.involved)
		if len(protocols) == 0 {
			return nil
		}
		r.subRoutes = append(r.subRoutes, re.buildSubRoute(from, connector, partition, protocols, r))
		from = connector
	}
	protocols := re.findProtocols(reg, from, r.to, r.involved)
	if len(protocols) == 0 {
		return nil
	}
	r.subRoutes = append(r.subRoutes, re.buildSubRoute(from, r.to, partition, protocols, r))
	return r
}

func (r *Route) Compute(amount *big.Int, blockNumber uint64) *Route {
	if r.outputs == nil {
		r.outputs = distribution.NewLazyComputationOutputs(
			r,
			amount,
			r.partition,
			false,
			func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
				output := new(big.Int).Set(input)
				gas := new(big.Int)
				for _, sr := range r.subRoutes {
					sr = sr.compute(i, output, blockNumber)
					output = sr.output(i)
					gas = gas.Add(gas, sr.estimateGas(i))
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

func (r *Route) maxOutput() *big.Int {
	output, gas, _ := r.outputs.Output(r.partition - 1)
	priceToNative, ok := r.pricesToNative[r.to.Address().Hex()]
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
	return output.Sub(output, gasFactor)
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
			return intersection.Size() > 0 && !p.Flags().Multiple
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
