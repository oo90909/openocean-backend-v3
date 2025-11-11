package pendle

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/pendle"
	"backend.v3/constants/chain"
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
	protocols sync.Map
}

func NewPendleProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl string) protocol.Factory {
	f := &PendleProtocolFactory{
		ctx:    ctx,
		name:   name,
		router: address,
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
			for _, m := range markets {
				var p *pendleProtocol

				base, _ := tl.Locate(common.HexToAddress(strings.Split(m.UnderlyingAsset, "-")[1]))
				if _, ok := f.protocols.Load(base.Address()); !ok {
					market := common.HexToAddress(m.Address)
					pt, _ := tl.Locate(common.HexToAddress(strings.Split(m.Pt, "-")[1]))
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
					f.protocols.Store(base.Address(), p)

					f.Wrappings.Store(pt.Address(), base)
					f.Wrappings.Store(yt.Address(), base)
				}
			}
		}
	}
}

func (f *PendleProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if p := f.loadSupported(from, to); p != nil {
		return []protocol.Protocol{p}
	}
	if p := f.loadSupported(to, from); p != nil {
		return []protocol.Protocol{p}
	}
	uf := f.UnderlyingOf(from)
	if to.Equals(uf) {
		if p := f.loadByToken(uf); p != nil {
			return []protocol.Protocol{p}
		}
	}
	return nil
}

func (f *PendleProtocolFactory) loadSupported(a, b token.Token) protocol.Protocol {
	if p := f.loadByToken(a); p != nil && p.Supports(b) {
		return p
	}
	return nil
}
func (f *PendleProtocolFactory) loadByToken(t token.Token) protocol.Protocol {
	if v, ok := f.protocols.Load(t.Address()); ok {
		return v.(*pendleProtocol)
	}
	return nil
}
