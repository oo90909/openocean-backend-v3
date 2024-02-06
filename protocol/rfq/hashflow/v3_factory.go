package hashflow

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/hashflow"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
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
		c:       &http.Client{Timeout: 1500 * time.Millisecond},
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
			// TODO logging error
			go func() {
				time.Sleep(30 * time.Second) // TODO retry after 30 seconds
				f.refreshMarketMakers(ch)
			}()
		}
	}()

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
			// TODO logging error
			go f.refreshPriceLevels(ch, marketMakers) // auto restart after paniking
		}
	}()

	for {
		select {
		case value := <-ch:
			marketMakers = value
		case <-time.NewTimer(5 * time.Second).C: // refersh every 5 seconds
		}

		if len(marketMakers) > 0 {
			priceLevels, err := f.client.priceLevels(f.ChainId(), marketMakers)
			if err != nil || priceLevels.Status != "success" {
				// TODO logging error
				fmt.Println("HashflowV3ProtocolFactory.refreshPriceLevels", err)
				continue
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
						pauser:      &rfq.RfqPauser{D: time.Hour}, // TODO default pause duration is one hour
					}
					p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
					p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s", f.Address, mm))
					p.SkipSubscribe()
					p.Abi = abis.Get(hashflow.HashflowV3RouterABI)
					f.protocols.Store(mm, p)
				}
				p.setPriceLevel(priceLevels.Levels[mm])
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
		if p.Supports(from) && p.Supports(to) {
			ps = append(ps, p)
		}
		return true
	})
	return ps
}
