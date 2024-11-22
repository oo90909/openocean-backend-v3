package pendle

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/pendle"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var routerAbi = abis.Get(pendle.PendleABI)

type PendleProtocolFactory struct {
	protocol.BaseFactory

	router    common.Address
	client    *pendleClient
	protocols sync.Map
}

func NewPendleProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl string) protocol.Factory {
	f := &PendleProtocolFactory{
		router: address,
	}
	u, _ := url.Parse(apiUrl)
	f.client = &pendleClient{
		c:      &http.Client{Timeout: 3000 * time.Millisecond},
		apiUrl: u,
	}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *PendleProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	ch := make(chan []markets)
	go f.refreshMarketMakers(ch)
	go f.refreshPhrotocols(ch, nil)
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

	f.Logger.Info().Msg("refresh market makers pendle")
	marketMakers, err := f.client.marketMakers(f.ChainId())
	if err != nil {
		return
	}
	ch <- marketMakers.Markets
	return
}

func (f *PendleProtocolFactory) refreshPhrotocols(ch <-chan []markets, markets []markets) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Phtotocols").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshPhrotocols(ch, markets) // auto restart after paniking  pendleProtocol
		}
	}()

	tl := token.TokenLocatorOfChain(f.ChainId())
	for {
		select {
		case value := <-ch:
			markets = value
		case <-time.NewTimer(time.Second).C:
		}

		if len(markets) > 0 {

			for _, m := range markets {
				var p *pendleProtocol
				market := common.HexToAddress(m.Address)
				if _, ok := f.protocols.Load(market); !ok {

					base, _ := tl.Locate(common.HexToAddress(strings.Split(m.UnderlyingAsset, "-")[1]))
					pt, _ := tl.Locate(common.HexToAddress(strings.Split(m.Pt, "-")[1]))
					yt, _ := tl.Locate(common.HexToAddress(strings.Split(m.Yt, "-")[1]))
					//sy, _ := tl.Locate(common.HexToAddress(strings.Split(m.Sy, "-")[1]))

					p = &pendleProtocol{base: base, pt: pt, yt: yt}
					p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{market}, nil) // TODO handling gmxV2 events
					p.EnsureBaseProtocol(f, market)
					p.Abi = abis.Get(pendle.PendleMarketABI)
					p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(3 * time.Second)
					f.protocols.Store(market, p)
				}
			}
		}
	}
}

func (f *PendleProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	ps := []protocol.Protocol{}
	f.protocols.Range(func(_, value any) bool {
		p := value.(*pendleProtocol)
		if p.Supports(from) && p.Supports(to) {
			ps = append(ps, p)
		}
		return true
	})

	return ps
}
