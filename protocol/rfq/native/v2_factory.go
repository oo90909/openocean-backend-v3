package native

import (
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/native"
	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type NativeV2RfqProtocolFactory struct {
	protocol.BaseFactory

	client   *nativeV2Client
	protocol atomic.Pointer[nativeV2RfqProtocol]
}

func NewNativeV2RfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &NativeV2RfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	f.EnsureBaseFactory(ctx, address, name)
	chainName := f.ChainId().Name()
	if f.ChainId() == chain.Eth {
		chainName = "ethereum"
	}
	f.client = &nativeV2Client{
		c:         &http.Client{Timeout: 3 * time.Second},
		apiUrl:    u,
		apiKey:    apiKey,
		chainName: chainName,
	}
	f.Flgs.Rfq = true
	return f
}

func (f *NativeV2RfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.initializeProtocol()
	if config.Master() {
		go f.refreshOrderBooks()
	}
}

func (f *NativeV2RfqProtocolFactory) initializeProtocol() (err error) {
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
		p := &nativeV2RfqProtocol{tokens: set.NewSyncMapSet[common.Address]()}
		p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
		p.EnsureBaseProtocol(f, f.Address)
		p.SkipSubscribe()
		p.Abi = abis.Get(native.NativeV2RouterABI)
		p.Flgs.Sendable = true
		p.Flgs.RequireExactInput = true
		f.protocol.Store(p)
	}
	return
}

func (f *NativeV2RfqProtocolFactory) refreshOrderBooks() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "OrderBooks").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshOrderBooks() // auto restart after paniking
		}
	}()

	for {
		<-time.NewTimer(10 * time.Second).C // refersh every 10 seconds

		orderbooks, err := f.client.orderBook()
		if err != nil {
			f.Logger.Warn().Str("refresh", "OrderBooks").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			continue
		}
		if p := f.protocol.Load(); p != nil {
			p.setOrderBooks(orderbooks)
		}
	}
}

func (f *NativeV2RfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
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
