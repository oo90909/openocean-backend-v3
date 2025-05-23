package route

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math/big"
	goslices "slices"
	"strings"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type Builder interface {
	Build(from token.Token, to token.Token, partition uint8, pricesToNative map[common.Address]*big.Int, gasPrice *big.Int) *Route

	EnsureOrDispose(reg protocol.Registry, c Connectors, r *Route) *Route

	Protocols(predicate protocol.Predicate) []protocol.Protocol
}

type builder struct {
	disabled  set.Set[name.ProtocolName]
	predicate protocol.Predicate
	partition uint8
	exclusive bool
	protocols map[string][]protocol.Protocol
	subRoutes map[string]map[string]*subRoute
}

func NewBuilder(disabled set.Set[name.ProtocolName], predicate protocol.Predicate) Builder {
	return NewBuilderWith(disabled, predicate, DefaultSubRoutePartition, false)
}

func NewBuilderWith(disabled set.Set[name.ProtocolName], predicate protocol.Predicate, partition uint8, exclusive bool) Builder {
	if predicate == nil {
		predicate = func(p protocol.Protocol) bool { return true }
	}
	return &builder{
		disabled:  disabled,
		predicate: predicate,
		partition: partition,
		exclusive: exclusive,
		protocols: make(map[string][]protocol.Protocol),
		subRoutes: make(map[string]map[string]*subRoute),
	}
}

func (b *builder) Build(from token.Token, to token.Token, partition uint8, pricesToNative map[common.Address]*big.Int, gasPrice *big.Int) *Route {
	return &Route{
		from:           from,
		to:             to,
		partition:      partition,
		pricesToNative: pricesToNative,
		gasPrice:       gasPrice,
		exclusive:      b.exclusive,
		subRoutes:      make([]*subRoute, 0),
		involved:       make(map[string]set.Set[common.Address]),
	}
}

func (b *builder) EnsureOrDispose(reg protocol.Registry, c Connectors, r *Route) *Route {
	from := r.from
	for _, connector := range c {
		protocols := b.findProtocols(reg, from, connector, r.involved)
		if len(protocols) == 0 {
			return nil
		}
		r.subRoutes = append(r.subRoutes, b.buildSubRoute(from, connector, protocols, r))
		from = connector
	}
	protocols := b.findProtocols(reg, from, r.to, r.involved)
	if len(protocols) == 0 {
		return nil
	}
	r.subRoutes = append(r.subRoutes, b.buildSubRoute(from, r.to, protocols, r))

	if config.Master() {
		go func() {
			d := ConnectorsDiscovererOfChain(r.from.ChainId()).(*graphConnectorsDiscoverer)
			for _, sr := range r.subRoutes {
				d.ch <- [2]token.Token{sr.from, sr.to}
			}
		}()
	}
	return r
}

func (b *builder) Protocols(predicate protocol.Predicate) []protocol.Protocol {
	protocols := make([]protocol.Protocol, 0)
	for _, ps := range b.protocols {
		for _, p := range ps {
			for _, rp := range protocol.RealProtocols(p) {
				if predicate == nil || predicate(rp) {
					protocols = append(protocols, rp)
				}
			}
		}
	}
	return protocols
}

func (b *builder) findProtocols(
	reg protocol.Registry,
	from token.Token,
	to token.Token,
	involved map[string]set.Set[common.Address],
) []protocol.Protocol {
	predicate := b.predicate.And(func(p protocol.Protocol) bool {
		for _, rp := range protocol.RealProtocols(p) {
			tokens, ok := involved[rp.Id()]
			if !ok {
				tokens = set.NewMapSet[common.Address]()
				involved[rp.Id()] = tokens
			}
			f := rp.Factory().Flags()
			if f.Rfq {
				if tokens.Has(from.Address()) && tokens.Has(to.Address()) {
					return false
				}
			} else if tokens.Has(from.Address()) || tokens.Has(to.Address()) {
				return false
			}
			// if rp.Flags().Multiple {
			// 	return true
			// } else if tokens.Has(from.Address()) || tokens.Has(to.Address()) {
			// 	return false
			// }
			tokens.Add(from.Address())
			tokens.Add(to.Address())
		}
		return true
	})

	pair := fmt.Sprintf("%s%s%s", from.Address(), constants.PairSep, to.Address())
	protocols, ok := b.protocols[pair]
	if !ok {
		protocols = reg.FindProtocols(from, to, b.disabled, nil) // do not use predicate here!!
		goslices.SortStableFunc(protocols, func(a, b protocol.Protocol) int {
			return strings.Compare(a.Id(), b.Id())
		})
		b.protocols[pair] = protocols
	}

	if len(protocols) == 0 {
		return protocols
	}
	ps := make([]protocol.Protocol, 0, len(protocols))
	for _, p := range protocols {
		if predicate(p) {
			ps = append(ps, p)
		}
	}
	return ps
}

func (b *builder) buildSubRoute(from token.Token, to token.Token, protocols []protocol.Protocol, r *Route) *subRoute {
	sr := &subRoute{
		from:      from,
		to:        to,
		partition: b.partition,
		protocols: protocols,
		parent:    r,
		dists:     make([]distribution.Distribution, r.partition),
		values:    make([]map[string]any, r.partition),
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
	if curr, ok := b.subRoutes[prev]; ok {
		if exist, ok := curr[hash]; ok {
			return exist
		} else {
			curr[hash] = sr
		}
	} else {
		curr = make(map[string]*subRoute)
		curr[hash] = sr
		b.subRoutes[prev] = curr
	}

	return sr
}

type gmxV2Builder struct {
	*builder
	names set.Set[name.ProtocolName]
}

func NewGmxV2Builder(disabled set.Set[name.ProtocolName], predicate protocol.Predicate, names set.Set[name.ProtocolName]) Builder {
	d := set.NewMapSet[name.ProtocolName]()
	disabled.Range(func(n name.ProtocolName) bool {
		if !names.Has(n) {
			d.Add(n)
		}
		return true
	})
	b := NewBuilderWith(d, predicate, DefaultSubRoutePartition, true)
	return &gmxV2Builder{
		builder: b.(*builder),
		names:   names,
	}
}

func (b *gmxV2Builder) EnsureOrDispose(reg protocol.Registry, c Connectors, r *Route) *Route {
	r = b.builder.EnsureOrDispose(reg, c, r)
	if r != nil {
		valid := true
		for i := len(r.subRoutes) - 1; i >= 0; i-- { // reverse iteration
			if has := slices.Some(r.subRoutes[i].protocols, func(_ int, p protocol.Protocol) bool {
				return b.names.Has(name.ProtocolName(p.Name()))
			}); !has {
				if i == len(r.subRoutes)-1 {
					// the last subRoute must use gmxV2
					return nil
				} else {
					valid = false
				}
			} else if !valid {
				return nil
			}
		}
	}
	return r
}

type degenBuilder struct {
	*builder
	degenPool set.Set[string]
}

func NewDegenBuilder(disabled set.Set[name.ProtocolName], predicate protocol.Predicate, degenPool set.Set[string]) Builder {
	b := NewBuilder(disabled, predicate)
	return &degenBuilder{
		builder:   b.(*builder),
		degenPool: degenPool,
	}
}

func (b *degenBuilder) EnsureOrDispose(reg protocol.Registry, c Connectors, r *Route) *Route {
	var inclusive bool
	from := r.from
	for _, connector := range c {
		protocols, ok := b.findProtocols(reg, from, connector, r.involved)
		if len(protocols) == 0 {
			return nil
		}
		inclusive = inclusive || ok
		r.subRoutes = append(r.subRoutes, b.buildSubRoute(from, connector, protocols, r))
		from = connector
	}
	protocols, ok := b.findProtocols(reg, from, r.to, r.involved)
	inclusive = inclusive || ok
	if len(protocols) == 0 || !inclusive {
		return nil
	}
	r.subRoutes = append(r.subRoutes, b.buildSubRoute(from, r.to, protocols, r))
	return r
}

func (b *degenBuilder) findProtocols(
	reg protocol.Registry,
	from token.Token,
	to token.Token,
	involved map[string]set.Set[common.Address],
) ([]protocol.Protocol, bool) {
	ps := b.builder.findProtocols(reg, from, to, involved)
	for _, p := range ps {
		if b.degenPool.Has(p.Id()) {
			return []protocol.Protocol{p}, true
		}
	}
	return ps, false
}
