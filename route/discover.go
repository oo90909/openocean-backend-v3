package route

import (
	"container/list"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"backend.v3/token"
	tg "backend.v3/token/graph"
	"github.com/ethereum/go-ethereum/common"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gonum.org/v1/gonum/graph"
	"gonum.org/v1/gonum/graph/encoding/graph6"
	"gonum.org/v1/gonum/graph/simple"
	"gonum.org/v1/gonum/graph/traverse"
)

type ConnectorsDiscoverer interface {
	DiscoverConnectors(from, to token.Token, exists Connectors, depth int) Connectors
}

type graphConnectorsDiscoverer struct {
	chainId chain.ChainId
	g       atomic.Value
	ch      chan [2]token.Token
	tl      token.TokenLocator
	tokens  sync.Map
	logger  zerolog.Logger
}

func (d *graphConnectorsDiscoverer) DiscoverConnectors(from, to token.Token, exists Connectors, depth int) Connectors {
	var g6 graph6.Graph
	v := d.g.Load()
	if v == nil {
		return exists
	}
	g6 = v.(graph6.Graph)
	return d.discoverConnectors(g6, from, to, exists, depth)
}

func (d *graphConnectorsDiscoverer) discover() {
	key := fmt.Sprintf("token:%d:graph", d.chainId)
	if config.Master() {
		var g graph.Graph
		ch := make(chan graph.Graph)
		buf := make([][2]token.Token, 0)
		ticker := time.NewTicker(time.Minute)

		go d.initialize(ch)
		for {
			select {
			case g = <-ch:
				for _, e := range buf {
					d.setEdge(g, e)
				}
				buf = nil

			case e := <-d.ch:
				if g == nil {
					buf = append(buf, e)
				} else {
					d.setEdge(g, e)
				}

			case <-ticker.C:
				now := time.Now()
				g6 := graph6.Encode(g)
				d.logger.Debug().Dur("duration", time.Since(now)).Msg("graph6 string encoded")
				d.g.Store(g6)
				go rdb.Set(key, string(g6))
			}
		}
	} else {
		for range time.NewTicker(30 * time.Second).C {
			if g6, _ := rdb.Get(key); g6 != "" {
				d.g.Store(graph6.Graph(g6))
			}
		}
	}
}

func (d *graphConnectorsDiscoverer) setEdge(g graph.Graph, e [2]token.Token) {
	var ids [2]int64
	for i, t := range e {
		id, ok := d.graphId(t)
		if !ok {
			return
		}
		ids[i] = id
		d.tokens.LoadOrStore(id, t.Address())
	}
	if !g.HasEdgeBetween(ids[0], ids[1]) {
		g.(*simple.UndirectedGraph).SetEdge(simple.Edge{F: simple.Node(ids[0]), T: simple.Node(ids[1])})
	}
}

func (d *graphConnectorsDiscoverer) discoverConnectors(g graph.Graph, from, to token.Token, exists Connectors, depth int) Connectors {
	now := time.Now()
	defer func() {
		d.logger.Debug().Dur("duration", time.Since(now)).Msg("connectors discovered")
	}()

	var ids [2]int64
	for i, t := range [2]token.Token{from, to} {
		id, ok := d.graphId(t)
		if !ok {
			return exists
		}
		ids[i] = id
	}
	f, t := g.Node(ids[0]), g.Node(ids[1])
	if f == nil || t == nil {
		return exists
	}

	var path []int64
	q := list.New()
	q.PushBack([]int64{f.ID()})
	s := set.NewMapSet[int64]()

	bf := &traverse.BreadthFirst{
		Traverse: func(e graph.Edge) bool {
			if e.From().ID() == t.ID() {
				return false
			} else if e.To().ID() == t.ID() {
				for _, id := range path {
					s.Add(id)
				}
				return false
			}
			q.PushBack(append(path, e.To().ID()))
			return true
		},
	}
	bf.Walk(g, f, func(n graph.Node, d int) bool {
		if d > depth+1 {
			return true
		}
		if n.ID() != t.ID() {
			path = q.Remove(q.Front()).([]int64)
		}
		return false
	})

	s.Range(func(id int64) bool {
		if v, ok := d.tokens.Load(id); ok {
			if t, err := d.tl.Locate(v.(common.Address)); err == nil && !from.Equals(t) && !to.Equals(t) {
				exists, _ = exists.AddLast(t)
			}
		}
		return true
	})
	return exists
}

func (d *graphConnectorsDiscoverer) graphId(t token.Token) (int64, bool) {
	if t.Native() {
		return 0, true
	}
	if gid, ok := t.(tg.GraphIder); !ok {
		d.logger.Warn().Stringer("token", t.Address()).Msg("GraphIder not implemented")
		return 0, false
	} else if id := gid.GraphId(); id == 0 {
		d.logger.Warn().Stringer("token", t.Address()).Msg("invalid graph id")
		return 0, false
	} else {
		return id, true
	}
}

func (d *graphConnectorsDiscoverer) initialize(ch chan<- graph.Graph) (err error) {
	defer func() {
		if err != nil {
			d.logger.Error().Err(err).Msg("failed to initialize tokens graph")
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				d.initialize(ch)
			}()
		}
	}()

	key := fmt.Sprintf("token:%d:graph", d.chainId)
	g, err := rdb.Get(key)
	if err != nil && err != redis.Nil {
		return
	} else if g != "" {
		d.g.Store(graph6.Graph(g))
	}

	key = tg.TokenIdsHashKey(d.chainId)
	var values []string
	var cursor uint64
	for {
		if values, cursor, err = rdb.ScanHash(key, cursor, 1000); err != nil {
			return
		}
		for i := range len(values) / 2 {
			id, _ := strconv.Atoi(values[i*2+1])
			d.tokens.Store(int64(id), common.HexToAddress(values[i*2]))
		}
		if cursor == 0 {
			break
		}
	}

	u := simple.NewUndirectedGraph()
	if g != "" {
		df := &traverse.DepthFirst{
			Traverse: func(e graph.Edge) bool {
				u.SetEdge(e)
				return true
			},
		}
		df.WalkAll(graph6.Graph(g), nil, nil, nil)
	}
	ch <- u
	return
}

var connectorsDiscovererInstances = chain.NewChainInstances(func(chainId chain.ChainId) (ConnectorsDiscoverer, error) {
	d := &graphConnectorsDiscoverer{
		chainId: chainId,
		ch:      make(chan [2]token.Token, 128),
		tl:      token.TokenLocatorOfChain(chainId),
		logger:  chainId.Logger().With().Str("scope", "connectors").Logger(),
	}
	go d.discover()
	return d, nil
})

func ConnectorsDiscovererOfChain(chainId chain.ChainId) ConnectorsDiscoverer {
	return connectorsDiscovererInstances.InstanceOf(chainId)
}
