package bebop

import (
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/bebop"
	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type BebopRfqProtocolFactory struct {
	protocol.BaseFactory

	client   *bebopClient
	protocol atomic.Pointer[bebopRfqProtocol]
}

func NewBebopRfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, wsUrl, apiAuth, wsAuth string) protocol.Factory {
	f := &BebopRfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	wu, _ := url.Parse(wsUrl)
	apiParts := strings.Split(apiAuth, ":")
	wsParts := strings.Split(wsAuth, ":")
	f.client = &bebopClient{
		c:         &http.Client{Timeout: 3 * time.Second},
		apiUrl:    u,
		apiSource: apiParts[0],
		apiKey:    apiParts[1],
		wsUrl:     wu,
		wsSource:  wsParts[0],
		wsKey:     wsParts[1],
	}

	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true

	p := &bebopRfqProtocol{
		chainName: bebopChainName(ctx.ChainId()),
		tokens:    set.NewSyncMapSet[common.Address](),
		pauser:    &rfq.RfqPauser{D: time.Hour},
	}
	p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
	p.EnsureBaseProtocol(f, f.Address)
	p.SkipSubscribe()
	p.Abi = abis.Get(bebop.BebopSettlementABI)
	p.Flgs.Sendable = true
	p.Flgs.RequireExactInput = true

	f.protocol.Store(p)
	return f
}

func (f *BebopRfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	if config.Master() {
		go f.startPricingStream()
	}
}

func (f *BebopRfqProtocolFactory) startPricingStream() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Pricing").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go func() {
				f.startPricingStream() // auto restart after paniking
			}()
		}
	}()

	if f.client.w == nil {
		f.reconnectWebSocket()
	}
	timeoutDuration := 60 * time.Second
	lastReceived := time.Now()

	ticker := time.NewTicker(timeoutDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if time.Since(lastReceived) > timeoutDuration {
				f.Logger.Warn().Str("refresh", "Pricing").Msg("No pricing updates received, reconnecting...")
				f.reconnectWebSocket()
			}
		default:
			if f.client.w == nil {
				f.reconnectWebSocket()
				continue
			}
			_, msg, err := f.client.w.ReadMessage()
			if err != nil {
				f.Logger.Warn().Str("refresh", "Pricing").Err(err).Send()
				f.reconnectWebSocket()
				continue
			}

			prices, _ := parseProtoMessage(msg)
			if p := f.protocol.Load(); p != nil {
				p.setPricing(prices)
				lastReceived = time.Now()
			}
		}
	}
}

func (f *BebopRfqProtocolFactory) reconnectWebSocket() {
	if f.client.w != nil {
		f.client.w.Close()
	}

	err := f.client.initWebSocket(bebopChainName(f.ChainId()))
	if err != nil {
		f.Logger.Warn().Str("refresh", "Pricing").Err(err).Msg("WebSocket reconnect failed")
		return
	}

	f.Logger.Info().Str("refresh", "Pricing").Msg("WebSocket reconnected")
}

func (f *BebopRfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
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

func bebopChainName(chainId chain.ChainId) string {
	if chainId == chain.Eth {
		return "ethereum"
	}
	// TODO further customization
	return chainId.Name()
}
