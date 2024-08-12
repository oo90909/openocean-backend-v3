package hashflow

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/hashflow"
	"backend.v3/config"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type HashflowV3ProtocolFactory struct {
	protocol.BaseFactory

	client    *hashflowV3Client
	protocols sync.Map
}

func NewHashflowV3ProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, authKey string) protocol.Factory {
	f := new(HashflowV3ProtocolFactory)
	u, _ := url.Parse(apiUrl)
	f.client = &hashflowV3Client{
		c:       &http.Client{Timeout: 3000 * time.Millisecond},
		apiUrl:  u,
		authKey: authKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true
	return f
}

func (f *HashflowV3ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	ch := make(chan []string)
	go f.refreshMarketMakers(ch)
	go f.refreshPriceLevels(ch, nil)
}

func (f *HashflowV3ProtocolFactory) refreshMarketMakers(ch chan<- []string) (err error) {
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

	f.Logger.Info().Msg("refresh market makers")
	marketMakersV3, err := f.client.marketMakers(f.ChainId())
	if err != nil {
		return
	}
	ch <- marketMakersV3.MarketMakers
	return
}

func (f *HashflowV3ProtocolFactory) refreshPriceLevels(ch <-chan []string, marketMakers []string) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "PriceLevels").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshPriceLevels(ch, marketMakers) // auto restart after paniking
		}
	}()

	for {
		select {
		case value := <-ch:
			marketMakers = value
		case <-time.NewTimer(5 * time.Second).C: // refresh every 5 seconds
		}

		if len(marketMakers) > 0 {
			var priceLevels *priceLevelsV3
			var err error
			if config.Master() {
				priceLevels, err = f.client.priceLevels(f.ChainId(), marketMakers)
				if err != nil || priceLevels.Status != "success" {
					f.Logger.Warn().Str("refresh", "PriceLevels").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
					continue
				}
			}

			current := set.NewMapSet[string]()
			f.protocols.Range(func(key, _ any) bool { return current.Add(key.(string)) })
			for _, mm := range marketMakers {
				var p *hashflowV3Protocol
				v, ok := f.protocols.Load(mm)
				if ok {
					p = v.(*hashflowV3Protocol)
					current.Remove(mm)
				} else {
					p = &hashflowV3Protocol{
						marketMaker: mm,
						tokens:      set.NewSyncMapSet[common.Address](),
						pauser:      &rfq.RfqPauser{D: time.Hour}, // default pause duration is one hour
					}
					p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
					p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s", f.Address, mm))
					p.SkipSubscribe()
					p.Abi = abis.Get(hashflow.HashflowV3RouterABI)
					p.Flgs.RequireExactInput = true
					f.protocols.Store(mm, p)
				}
				if config.Master() {
					p.setPriceLevel(priceLevels.Levels[mm])
				}
			}

			current.Range(func(v string) bool {
				if p, loaded := f.protocols.LoadAndDelete(v); loaded {
					p.(*hashflowV3Protocol).destroy()
				}
				return true
			})
		}
	}
}

func (f *HashflowV3ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	ps := make([]protocol.Protocol, 0, 2)
	f.protocols.Range(func(_, value any) bool {
		p := value.(*hashflowV3Protocol)
		if p.tokens.Size() == 0 || p.Supports(from) && p.Supports(to) {
			// in slave nodes, tokens will be initialized from cached state
			ps = append(ps, p)
		}
		return true
	})
	return ps
}
