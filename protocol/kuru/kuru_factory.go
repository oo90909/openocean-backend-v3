package kuru

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/kuru"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var checkTime = time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)

var router, _ = abi.JSON(strings.NewReader(`[
     {
            "inputs": [
                {
                    "internalType": "address[]",
                    "name": "_marketAddresses",
                    "type": "address[]"
                },
                {
                    "internalType": "bool[]",
                    "name": "_isBuy",
                    "type": "bool[]"
                },
                {
                    "internalType": "bool[]",
                    "name": "_nativeSend",
                    "type": "bool[]"
                },
                {
                    "internalType": "address",
                    "name": "_debitToken",
                    "type": "address"
                },
                {
                    "internalType": "address",
                    "name": "_creditToken",
                    "type": "address"
                },
                {
                    "internalType": "uint256",
                    "name": "_amount",
                    "type": "uint256"
                },
                {
                    "internalType": "uint256",
                    "name": "_minAmountOut",
                    "type": "uint256"
                }
            ],
            "name": "anyToAnySwap",
            "outputs": [
                {
                    "internalType": "uint256",
                    "name": "_amountOut",
                    "type": "uint256"
                }
            ],
            "stateMutability": "payable",
            "type": "function"
        }
]`))

type KuruProtocolFactory struct {
	protocol.BaseFactory

	client    *kuruClient
	nils      set.Set[string]
	markets   set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewKuruProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, apiUrl string) protocol.Factory {
	u, _ := url.Parse(apiUrl)
	f := &KuruProtocolFactory{
		client: &kuruClient{
			c:      &http.Client{Timeout: 3 * time.Second},
			apiUrl: u,
		},
		nils:      set.NewSyncMapSet[string](),
		markets:   set.NewSyncMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureBaseFactory(ctx, address, name)

	return f
}

func (f *KuruProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	go f.registerProtocols()
}

func (f *KuruProtocolFactory) registerProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Prices").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go func() {
				time.Sleep(30 * time.Second)
				f.registerProtocols() // auto restart after paniking
			}()
		}
	}()

	for {
		<-time.NewTimer(10 * time.Second).C // refersh every 10 seconds
		if f.markets.Size() == 0 {
			continue
		}

		var pairs []string
		f.markets.Range(func(p string) bool {
			pairs = append(pairs, p)
			f.nils.Add(p)
			return true
		})

		marketResp, err := f.client.markets(pairs)
		if err != nil {
			f.Logger.Warn().Str("register", "Protocol").Stringer("err", f.client.c.Timeout).Err(err).Send()
			continue
		}

		protocols := make(map[string][]protocol.Protocol)
		tl := token.TokenLocatorOfChain(f.ChainId())
		for _, m := range marketResp.PairData {
			if m.TriggerTime.Before(checkTime) {
				continue
			}
			base, _ := tl.Locate(m.BaseAsset)
			quote, _ := tl.Locate(m.QuoteAsset)
			if base == nil || quote == nil {
				continue
			}
			token0, token1 := base, quote
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			ps, ok := protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0, 1)
			}
			protocols[pair] = append(ps, f.createProtocol(m.Market, base, quote))
			f.nils.Remove(pair)
		}
		for _, pair := range pairs {
			f.markets.Remove(pair)
		}

		for pair, ps := range protocols {
			f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					current = make([]protocol.Protocol, 0, len(ps))
				}
				return append(current, ps...), nil
			})
		}
	}
}

func (f *KuruProtocolFactory) createProtocol(market common.Address, base, quote token.Token) protocol.Protocol {
	p := &kuruProtocol{router: f.Address, base: base, quote: quote}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{market}, nil)
	p.EnsureBaseProtocol(f, market)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(10 * time.Second)
	p.Abi = abis.Get(kuru.KuruExchangePoolABI)
	return p
}

func (f *KuruProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if !f.protocols.Has(pair) {
		if !f.nils.Has(pair) {
			f.markets.Add(pair)
		}
		return nil
	}
	ps, _ := f.protocols.Get(pair)
	return ps
}
