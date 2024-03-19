package clipper

import (
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/clipper"
	"backend.v3/config"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type ClipperRfqProtocolFactory struct {
	protocol.BaseFactory

	apiUrl   *url.URL
	protocol atomic.Pointer[clipperRfqProtocol]
}

func NewClipperRfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, exchange common.Address, apiUrl string) protocol.Factory {
	f := &ClipperRfqProtocolFactory{}
	f.apiUrl, _ = url.Parse(apiUrl)
	f.EnsureBaseFactory(ctx, exchange, name)
	f.Flgs.Rfq = true
	return f
}

func (f *ClipperRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.initializeProtocol()
}

func (f *ClipperRfqProtocolFactory) initializeProtocol() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.initializeProtocol()
			}()
		}
	}()

	c, err := clipper.NewClipperExchangeCaller(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, ts, _, err := c.AllTokensBalance(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(f.ChainId())
	tokens := make([]token.Token, len(ts))
	for i, t := range ts {
		tokens[i], err = tl.Locate(t)
		if err != nil {
			return
		}
	}

	p := &clipperRfqProtocol{
		tokens: tokens,
		client: &clipperClient{
			// c: &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: func(r *http.Request) (*url.URL, error) {
			// 	return url.Parse("http://localhost:8118")
			// }}},
			c:      &http.Client{Timeout: 1500 * time.Millisecond},
			apiUrl: f.apiUrl,
		},
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, p.processLog)
	p.EnsureBaseProtocol(f, f.Address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	p.Flgs.RequireExactInput = true
	p.Abi = abis.Get(clipper.ClipperExchangeABI)
	p.LogSubscriberConfig.Transfers = tokens
	if config.Master() {
		go p.refreshOffchainState()
	}

	f.protocol.Store(p)
	return
}

func (f *ClipperRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	p := f.protocol.Load()
	if p != nil && p.Supports(from) && p.Supports(to) {
		return []protocol.Protocol{p}
	}
	return nil
}
