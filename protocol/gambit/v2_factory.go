package gambit

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/gambit"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	DataStoreABI = abis.Get(gambit.DataSoreABI)
)

type GmxV2ProtocolFactory struct {
	protocol.BaseFactory

	initialized atomic.Bool

	vault        common.Address
	readerHelper common.Address
	dataStore    common.Address
	router       common.Address

	client *gmxV2Client

	protocols sync.Map
}

func NewGmxV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName,
	address, dataStore, vault, router, reader common.Address, baseUrl string) protocol.Factory {
	f := &GmxV2ProtocolFactory{
		vault:        vault,
		readerHelper: reader,
		dataStore:    dataStore,
		router:       router,
	}

	u, _ := url.Parse(baseUrl)
	f.client = &gmxV2Client{
		c:      &http.Client{Timeout: 3 * time.Second},
		apiUrl: u,
	}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *GmxV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	ch := make(chan []Markets)
	go f.registerProtocols(ch)
	go f.registerProtocolsPrice(ch, nil)
}

func (f *GmxV2ProtocolFactory) registerProtocols(ch chan<- []Markets) (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerProtocols(ch)
			}()
		} else {
			go func() {
				time.Sleep(time.Hour) // auto refresh after an hour
				f.registerProtocols(ch)
			}()
		}
	}()
	f.Logger.Info().Msg("initialize pool")

	m := multicall.MulticallOfChain(f.ChainId())
	helper := multicall.NewContract(f.readerHelper, abis.Get(gambit.ReaderABI))
	calls := []*multicall.ContractCall{
		helper.Call("getMarkets", f.dataStore, constants.BigZero, toBig("50")),
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}

	if !f.initialized.Load() {

		for _, item := range raws {
			byteSlice, err := json.Marshal(item)
			if err != nil {
				log.Fatalf("Error marshalling data: %v", err)
			}
			var data []Markets
			err11 := json.Unmarshal([]byte(byteSlice), &data)
			if err11 != nil {
				log.Fatal(err)
			}
			ch <- data

		}
	}

	f.initialized.Store(true)
	return
}

func (f *GmxV2ProtocolFactory) registerProtocolsPrice(ch <-chan []Markets, marketMakers []Markets) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "PriceTickerts").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.registerProtocolsPrice(ch, marketMakers) // auto restart after paniking
		}
	}()

	tl := token.TokenLocatorOfChain(f.ChainId())
	for {
		select {
		case value := <-ch:
			marketMakers = value
		case <-time.NewTimer(5 * time.Second).C: // refresh every 5 seconds
		}

		if len(marketMakers) > 0 {
			prices := make([]TickertsApi, 0)
			var err1 error
			if config.Master() {
				prices, err1 = f.client.tickers()
				if err1 != nil {
					f.Logger.Warn().Str("refresh", "PriceTickerts").Stringer("timeout", f.client.c.Timeout).Err(err1).Send()
					continue
				}
			}

			for _, tokens := range marketMakers {
				var p *GmxV2Protocol
				marketToken := tokens.MarketToken
				v, ok := f.protocols.Load(marketToken)
				if ok {
					p = v.(*GmxV2Protocol)
				} else {

					longToken, _ := tl.Locate(tokens.LongToken)   //.(common.Address))
					shortToken, _ := tl.Locate(tokens.ShortToken) //.(common.Address))
					tokens := []token.Token{longToken, shortToken}

					if longToken.Equals(token.EtherOnChain(f.ChainId()).Wrapped()) || shortToken.Equals(token.EtherOnChain(f.ChainId()).Wrapped()) {
						tokens = append(tokens, token.EtherOnChain(f.ChainId()))
					}

					p = &GmxV2Protocol{
						dataStore:             f.dataStore,
						readerHelper:          f.readerHelper,
						vault:                 f.vault,
						router:                f.router,
						tokens:                tokens,
						virtualMarketIdByte32: hashData([]string{"bytes32", "address"}, []interface{}{VIRTUAL_MARKET_ID_KEY, marketToken}),
					}
					p.EnsureStatefulLogSubscriber(f.Context(), nil, nil) // no subscription is required
					p.EnsureBaseProtocol(f, marketToken)
					p.Abi = abis.Get(gambit.RouterABI)
					f.protocols.Store(marketToken, p)

				}
				if config.Master() {
					p.setTokenPrice(prices)
				}
			}

		}
	}
}

func (f *GmxV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	ps := []protocol.Protocol{}
	f.protocols.Range(func(_, value any) bool {
		p := value.(*GmxV2Protocol)
		if p.Supports(from) && p.Supports(to) {
			ps = append(ps, p)
		}
		return true
	})
	return ps
}
