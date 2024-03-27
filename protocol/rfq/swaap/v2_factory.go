package swaap

import (
	"fmt"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/swaap"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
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
		c:      &http.Client{Timeout: 15000 * time.Millisecond},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true
	return f
}

func (f *SwaapRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.refreshOrderBooks()
}

func (f *SwaapRfqProtocolFactory) refreshOrderBooks() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "OrderBooks").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go func() {
				f.refreshOrderBooks() // auto restart after paniking
			}()
		}
	}()

	for {
		<-time.NewTimer(5 * time.Second).C // refersh every 5 seconds

		orderbooks, err := f.client.orderbook(f.ChainId())
		if err != nil || !orderbooks.Success {
			f.Logger.Warn().Str("refresh", "OrderBooks").Err(err)
			continue
		}
		p := f.protocol.Load()
		if p == nil {
			p = &swaapRfqProtocol{
				tokens: set.NewSyncMapSet[common.Address](),
				pairs:  set.NewSyncMapSet[string](),
			}
		}
		p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
		p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("swaap-%s-%s", f.Address, f.ChainId().String()))
		p.SkipSubscribe()
		p.Abi = abis.Get(swaap.SwaapVaultABI)
		p.setOrderBooks(orderbooks)
		f.protocol.Store(p)
	}
}

func (f *SwaapRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol.Load()
	if p != nil && p.Supports(from) && p.Supports(to) && p.InvolvesPair(from, to) {
		return []protocol.Protocol{p}
	}
	return nil
}
