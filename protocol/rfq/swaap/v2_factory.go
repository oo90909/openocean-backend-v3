package swaap

import (
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/swaap"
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

type SwaapRfqProtocolFactory struct {
	protocol.BaseFactory

	client   *swaapClient
	protocol atomic.Pointer[swaapRfqProtocol]
}

func NewSwaapRfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &SwaapRfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	f.client = &swaapClient{
		c:      &http.Client{Timeout: 3 * time.Second},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true

	p := &swaapRfqProtocol{
		tokens: set.NewSyncMapSet[common.Address](),
		pauser: &rfq.RfqPauser{D: time.Hour},
	}
	p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
	p.EnsureBaseProtocol(f, f.Address)
	p.SkipSubscribe()
	p.Abi = abis.Get(swaap.SwaapVaultABI)
	p.Flgs.Sendable = true
	p.Flgs.RequireExactInput = true

	f.protocol.Store(p)
	return f
}

func (f *SwaapRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	if config.Master() {
		go f.refreshPrices()
	}
}

func (f *SwaapRfqProtocolFactory) refreshPrices() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Prices").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go func() {
				f.refreshPrices() // auto restart after paniking
			}()
		}
	}()

	for {
		<-time.NewTimer(10 * time.Second).C // refersh every 10 seconds

		prices, err := f.client.prices(f.ChainId())
		if err != nil || !prices.Success {
			f.Logger.Warn().Str("refresh", "Prices").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			continue
		}
		if p := f.protocol.Load(); p != nil {
			p.setPrices(prices)
		}
	}
}

func (f *SwaapRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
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
