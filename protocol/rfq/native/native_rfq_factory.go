package native

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/native"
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

	chainName string
	client    *nativeClient
	protocol  atomic.Pointer[nativeRfqProtocol]
}

func NewNativeRfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &NativeRfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	f.client = &nativeClient{
		c:      &http.Client{Timeout: 15000 * time.Millisecond},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true
	return f
}

func (f *NativeRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.refershChainName()
	go f.refreshOrderBooks()
}

func (f *NativeRfqProtocolFactory) refershChainName() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "ChainName").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Warn().Str("refresh", "ChainName").Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // TODO retry after 30 seconds
				f.refershChainName()
			}()
		}
	}()

	chains, err := f.client.chains()
	if err != nil {
		return
	}
	for _, c := range *chains {
		if strconv.Itoa(int(c.ChainId)) == f.ChainId().String() {
			f.chainName = c.Chain
			break
		}
	}
	return
}

func (f *NativeRfqProtocolFactory) refreshOrderBooks() {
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
		if err != nil {
			f.Logger.Warn().Str("refresh", "OrderBooks").Err(err)
			continue
		}
		p := f.protocol.Load()
		if p == nil {
			p = &nativeRfqProtocol{
				tokens: set.NewSyncMapSet[common.Address](),
				pairs:  set.NewSyncMapSet[string](),
			}
		}
		p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
		p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("native-%s-%s", f.Address, f.ChainId().String()))
		p.SkipSubscribe()
		p.Abi = abis.Get(native.NativeRouterABI)
		p.setOrderBooks(orderbooks)
		f.protocol.Store(p)
	}
}

func (f *NativeRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) || f.chainName == "" {
		return nil
	}
	p := f.protocol.Load()
	if p != nil && p.Supports(from) && p.Supports(to) && p.InvolvesPair(from, to) {
		return []protocol.Protocol{p}
	}
	return nil
}
