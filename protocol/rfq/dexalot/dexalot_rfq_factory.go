package dexalot

import (
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/dexalot"
	"backend.v3/config"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type DexalotRfqProtocolFactory struct {
	protocol.BaseFactory

	client   *dexalotClient
	protocol atomic.Pointer[dexalotRfqProtocol]
}

func NewDexalotRfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, user, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &DexalotRfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	f.client = &dexalotClient{
		c:      &http.Client{Timeout: 3 * time.Second},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true

	p := &dexalotRfqProtocol{
		tokens: set.NewSyncMapSet[common.Address](),
		user:   user,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
	p.EnsureBaseProtocol(f, f.Address)
	p.SkipSubscribe()
	p.Abi = abis.Get(dexalot.MainnetRFQABI)
	p.Flgs.RequireExactInput = true

	f.protocol.Store(p)
	return f
}

func (f *DexalotRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	if config.Master() {
		go f.refreshPairs()
		go f.refreshPrices()
	}
}

func (f *DexalotRfqProtocolFactory) refreshPairs() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Pairs").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Warn().Str("refresh", "Pairs").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.refreshPairs()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(15 * time.Minute)) // auto refresh after a quarter
				f.refreshPairs()
			}()
		}
	}()

	f.Logger.Info().Msg("refresh pairs")
	pairs, err := f.client.pairs(f.ChainId())
	if err != nil || len(*pairs) == 0 {
		return
	}
	if p := f.protocol.Load(); p != nil {
		p.setPairs(*pairs)
	}
	return
}

func (f *DexalotRfqProtocolFactory) refreshPrices() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Prices").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go func() {
				f.refreshPrices() // auto restart after paniking
			}()
		}
	}()

	for {
		<-time.NewTimer(5 * time.Second).C // refersh every 5 seconds

		pr, err := f.client.prices(f.ChainId())
		if err != nil || len(pr.Prices) == 0 {
			f.Logger.Warn().Str("refresh", "Prices").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			continue
		}
		if p := f.protocol.Load(); p != nil {
			p.setPrices(pr.Prices)
		}
	}
}

func (f *DexalotRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if p := f.protocol.Load(); p != nil {
		if p.tokens.Size() == 0 || p.Supports(from) && p.Supports(to) {
			// in slave nodes, tokens will be initialized from cached state
			return []protocol.Protocol{p}
		}
	}
	return nil
}
