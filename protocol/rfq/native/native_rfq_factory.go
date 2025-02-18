package native

import (
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/native"
	"backend.v3/config"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type NativeRfqProtocolFactory struct {
	protocol.BaseFactory

	version  int
	client   *nativeClient
	protocol atomic.Pointer[nativeRfqProtocol]
}

func NewNativeRfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &NativeRfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	f.client = &nativeClient{
		c:      &http.Client{Timeout: 3 * time.Second},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true
	return f
}

func NewNativeV2RfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &NativeRfqProtocolFactory{version: 2}
	u, _ := url.Parse(apiUrl)
	f.client = &nativeClient{
		c:      &http.Client{Timeout: 3 * time.Second},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true
	return f
}

func (f *NativeRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.initializeProtocol()
	if config.Master() {
		go f.refreshOrderBooks()
	}
}

func (f *NativeRfqProtocolFactory) initializeProtocol() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Warn().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.initializeProtocol()
			}()
		}
	}()

	if f.protocol.Load() == nil {
		var chains []chains
		if chains, err = f.client.chains(); err == nil {
			for _, c := range chains {
				if c.ChainId == uint(f.ChainId()) {
					p := &nativeRfqProtocol{
						chainName: c.Chain,
						tokens:    set.NewSyncMapSet[common.Address](),
					}
					p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
					p.EnsureBaseProtocol(f, f.Address)
					p.SkipSubscribe()
					if f.version == 2 {
						p.Abi = abis.Get(native.NativeV2RouterABI)
					} else {
						p.Abi = abis.Get(native.NativeRouterABI)
					}
					p.Flgs.Sendable = true
					p.Flgs.RequireExactInput = true
					f.protocol.Store(p)
					return
				}
			}
		}
	}
	return
}

func (f *NativeRfqProtocolFactory) refreshOrderBooks() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "OrderBooks").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshOrderBooks() // auto restart after paniking
		}
	}()

	for {
		<-time.NewTimer(10 * time.Second).C // refersh every 10 seconds

		orderbooks, err := f.client.orderBook(f.ChainId())
		if err != nil {
			f.Logger.Warn().Str("refresh", "OrderBooks").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			continue
		}
		if p := f.protocol.Load(); p != nil {
			p.setOrderBooks(orderbooks)
		}
	}
}

func (f *NativeRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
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
