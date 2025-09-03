package native

import (
	"net/http"
	"net/url"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/native"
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

type NativeV2RfqProtocolFactory struct {
	protocol.BaseFactory

	client   *nativeV2Client
	protocol *nativeV2RfqProtocol
}

func NewNativeV2RfqProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl, apiKey string) protocol.Factory {
	f := &NativeV2RfqProtocolFactory{}
	u, _ := url.Parse(apiUrl)
	f.client = &nativeV2Client{
		c:      &http.Client{Timeout: 3 * time.Second},
		apiUrl: u,
		apiKey: apiKey,
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Rfq = true

	p := &nativeV2RfqProtocol{
		nativeRfqProtocol: nativeRfqProtocol{
			chainName: nativeChainName(ctx.ChainId()),
			tokens:    set.NewSyncMapSet[common.Address](),
			pauser:    &rfq.RfqPauser{D: time.Hour},
		},
	}
	p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
	p.EnsureBaseProtocol(f, f.Address)
	p.SkipSubscribe()
	p.Abi = abis.Get(native.NativeV2RouterABI)
	p.Flgs.Sendable = true
	p.Flgs.RequireExactInput = true
	f.protocol = p

	return f
}

func (f *NativeV2RfqProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	if config.Master() {
		go f.refreshOrderBooks()
	}
}

func (f *NativeV2RfqProtocolFactory) refreshOrderBooks() {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "OrderBooks").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshOrderBooks() // auto restart after paniking
		}
	}()

	for {
		<-time.NewTimer(3 * time.Second).C // refersh every 3 seconds

		orderbooks, err := f.client.orderBook(f.protocol.chainName)
		if err != nil {
			f.Logger.Warn().Str("refresh", "OrderBooks").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			continue
		}
		f.protocol.setOrderBooks(orderbooks)
	}
}

func (f *NativeV2RfqProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if p := f.protocol; p.tokens.Size() == 0 || p.Supports(from) && p.Supports(to) {
		// in slave nodes, tokens will be initialized from cached state
		return []protocol.Protocol{p}
	}
	return nil
}

func nativeChainName(chainId chain.ChainId) string {
	if chainId == chain.Eth {
		return "ethereum"
	}
	// TODO further customization
	return chainId.Name()
}
