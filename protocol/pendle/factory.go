package pendle

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/pendle"
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var routerAbi = abis.Get(pendle.PendleABI)

type PendleProtocolFactory struct {
	protocol.BaseWrappingFactory

	ctx       protocol.Context
	name      name.ProtocolName
	router    common.Address
	client    *pendleClient
	protocols *cache.LoadableSimpleCache[common.Address, []protocol.Protocol]
}

func NewPendleProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl string) protocol.Factory {
	f := &PendleProtocolFactory{
		ctx:       ctx,
		name:      name,
		router:    address,
		protocols: cache.NewLoadableSimpleCache[common.Address, []protocol.Protocol](nil),
	}
	u, _ := url.Parse(apiUrl)
	f.client = &pendleClient{
		c:      &http.Client{Timeout: 3000 * time.Millisecond},
		apiUrl: u,
	}
	f.Flgs.Wrapping = true
	return f
}

func (f *PendleProtocolFactory) Context() protocol.Context {
	return f.ctx
}

func (f *PendleProtocolFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *PendleProtocolFactory) Id() string {
	return f.router.Hex()
}

func (f *PendleProtocolFactory) ProtocolName() string {
	return string(f.name)
}

func (f *PendleProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	ch := make(chan []markets)
	go f.refreshMarketMakers(ch)
	go f.refreshProtocols(ch)
}

func (f *PendleProtocolFactory) refreshMarketMakers(ch chan<- []markets) (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "MarketMakers").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Warn().Str("refresh", "MarketMakers").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.refreshMarketMakers(ch)
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(15 * time.Minute)) // auto refresh after a quarter
				f.refreshMarketMakers(ch)
			}()
		}
	}()

	f.Logger.Info().Msg("refresh Pendle market makers")
	marketMakers, err := f.client.marketMakers(f.ChainId())
	if err != nil {
		return
	}
	ch <- marketMakers.Markets
	return
}

func (f *PendleProtocolFactory) refreshProtocols(ch <-chan []markets) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Protocols").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshProtocols(ch) // auto restart after paniking  pendleProtocol
		}
	}()

	tl := token.TokenLocatorOfChain(f.ChainId())
	for markets := range ch {
		if len(markets) > 0 {
			protocols := make(map[common.Address][]protocol.Protocol)
			for _, m := range markets {
				var p *pendleProtocol

				pt, _ := tl.Locate(common.HexToAddress(strings.Split(m.Pt, "-")[1]))
				if _, ok := f.Wrappings.Load(pt.Address()); !ok {
					market := common.HexToAddress(m.Address)
					base, _ := tl.Locate(common.HexToAddress(strings.Split(m.UnderlyingAsset, "-")[1]))
					yt, _ := tl.Locate(common.HexToAddress(strings.Split(m.Yt, "-")[1]))
					sy, _ := tl.Locate(common.HexToAddress(strings.Split(m.Sy, "-")[1]))
					if base == nil || pt == nil || yt == nil || sy == nil {
						continue
					}
					p = &pendleProtocol{base: base, pt: pt, yt: yt, sy: sy}
					p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{market}, nil)
					p.EnsureBaseProtocol(f, market)
					p.Abi = abis.Get(pendle.PendleMarketABI)
					p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(3 * time.Second)
					p.Flgs.Sendable = true
					//f.protocols.Store(base.Address(), p)
					ps, ok := protocols[base.Address()]
					if !ok {
						ps = make([]protocol.Protocol, 0, 1)
					}
					protocols[base.Address()] = append(ps, p)

					f.Wrappings.Store(pt.Address(), base)
					f.Wrappings.Store(yt.Address(), base)
				}
			}
			for pair, ps := range protocols {
				f.protocols.Reload(pair, func(key common.Address, current []protocol.Protocol) ([]protocol.Protocol, error) {
					if len(current) == 0 {
						current = make([]protocol.Protocol, 0, len(ps))
					}
					return append(current, ps...), nil
				})
			}
			return
		}
	}
}

func (f *PendleProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if p := f.loadByToken(from, to); p != nil {
		return []protocol.Protocol{p}
	}
	if p := f.loadByToken(to, from); p != nil {
		return []protocol.Protocol{p}
	}
	uf := f.UnderlyingOf(from)
	if to.Equals(uf) {
		if p := f.loadByToken(uf, from); p != nil {
			return []protocol.Protocol{p}
		}
	}
	return nil
}

func (f *PendleProtocolFactory) loadByToken(t, wrapper token.Token) protocol.Protocol {
	if vs, err := f.protocols.Get(t.Address()); err == nil {
		for _, p := range vs {
			if p.Supports(wrapper) {
				return p.(*pendleProtocol)
			}
		}
	}
	return nil
}
