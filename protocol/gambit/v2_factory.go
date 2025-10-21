package gambit

import (
	"math/big"
	"net/http"
	"net/url"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/gambit"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type GmxV2ProtocolFactory struct {
	protocol.BaseFactory

	reader    common.Address
	store     common.Address
	vault     common.Address
	router    common.Address
	client    *gmxV2Client
	protocols sync.Map
}

func NewGmxV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, exchanger, reader, store, vault, router common.Address, baseUrl string) protocol.Factory {
	u, _ := url.Parse(baseUrl)
	f := &GmxV2ProtocolFactory{
		reader: reader,
		store:  store,
		vault:  vault,
		router: router,
		client: &gmxV2Client{
			c:      &http.Client{Timeout: 5 * time.Second},
			apiUrl: u,
		},
	}
	f.EnsureBaseFactory(ctx, exchanger, name)
	return f
}

func (f *GmxV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	ch := make(chan []gambit.MarketProps)
	go f.refreshMarkets(ch)
	go f.refreshTickers(ch, nil)
}

func (f *GmxV2ProtocolFactory) refreshMarkets(ch chan<- []gambit.MarketProps) (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.refreshMarkets(ch)
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(15 * time.Minute)) // auto refresh after an hour
				f.refreshMarkets(ch)
			}()
		}
	}()
	f.Logger.Info().Msg("refresh markets")

	c, err := gambit.NewReaderCaller(f.reader, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	markets, err := c.GetMarkets(&bind.CallOpts{Context: ctx}, f.store, constants.BigZero, big.NewInt(1000))
	ch <- markets

	return
}

func (f *GmxV2ProtocolFactory) refreshTickers(ch <-chan []gambit.MarketProps, markets []gambit.MarketProps) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Tickers").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshTickers(ch, markets) // auto restart after paniking
		}
	}()

	tl := token.TokenLocatorOfChain(f.ChainId())
	for {
		select {
		case value := <-ch:
			markets = value
		case <-time.NewTimer(time.Second).C: // refresh every 1 second
		}

		if len(markets) > 0 {
			var tickers []ticker
			var err error
			if config.Master() {
				tickers, err = f.client.tickers()
				if err != nil {
					f.Logger.Warn().Str("refresh", "Tickers").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
					continue
				}
			}

			for _, m := range markets {
				if m.LongToken == m.ShortToken {
					continue
				}
				var p *gmxV2Protocol
				market := m.MarketToken
				if v, ok := f.protocols.Load(market); ok {
					p = v.(*gmxV2Protocol)
				} else {
					long, _ := tl.Locate(m.LongToken)
					short, _ := tl.Locate(m.ShortToken)
					// ether := token.EtherOnChain(f.ChainId())
					// if ether.Wrapped().Equals(long) {
					// 	long = ether
					// }
					// if ether.Wrapped().Equals(short) {
					// 	short = ether
					// }
					p = &gmxV2Protocol{tokens: []token.Token{long, short}}
					p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{market}, nil) // TODO handling gmxV2 events
					p.EnsureBaseProtocol(f, market)
					p.Abi = abis.Get(gambit.ExchangeRouterV2ABI)
					p.Flgs.Exclusive = true
					p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(3 * time.Second)
					f.protocols.Store(market, p)
				}
				if config.Master() {
					p.setTickers(tickers)
				}
			}
		}
	}
}

func (f *GmxV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	ps := []protocol.Protocol{}
	f.protocols.Range(func(_, value any) bool {
		p := value.(*gmxV2Protocol)
		if p.Supports(from) && p.Supports(to) {
			ps = append(ps, p)
		}
		return true
	})
	return ps
}
