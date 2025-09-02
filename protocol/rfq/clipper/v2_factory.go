package clipper

import (
	"net/http"
	"net/url"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/clipper"
	"backend.v3/config"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type ClipperRfqV2ProtocolFactory struct {
	protocol.BaseFactory

	client    *clipperClient
	protocols sync.Map
}

func NewClipperRfqV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, exchange common.Address, apiUrl string) protocol.Factory {
	u, _ := url.Parse(apiUrl)
	f := &ClipperRfqV2ProtocolFactory{
		client: &clipperClient{
			c:      &http.Client{Timeout: 1500 * time.Millisecond},
			apiUrl: u,
		},
	}
	f.EnsureBaseFactory(ctx, exchange, name)
	f.Flgs.Rfq = true
	return f
}

func (f *ClipperRfqV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.initializeProtocol()
}

func (f *ClipperRfqV2ProtocolFactory) initializeProtocol() (err error) {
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

	f.Logger.Info().Msg("refresh clipperv2 pools")
	pools, err := f.client.offchainStateV2(f.ChainId())
	if err != nil {
		return
	}
	current := set.NewMapSet[string]()
	f.protocols.Range(func(key, _ any) bool { return current.Add(key.(string)) })
	for _, poolInfo := range pools.Pools {
		var p *clipperRfqV2Protocol
		_, ok := f.protocols.Load(poolInfo.Pool.Address.Hex())
		if ok {
			current.Remove(poolInfo.Pool.Address.Hex())
		} else {
			c, errpool := clipper.NewClipperExchangeCaller(poolInfo.Pool.Address, f.ChainId().RpcClient())
			if errpool != nil {
				continue
			}
			ctx, cancel := config.RpcContext()
			defer cancel()
			_, ts, _, errpool := c.AllTokensBalance(&bind.CallOpts{Context: ctx})
			if errpool != nil {
				continue
			}

			tl := token.TokenLocatorOfChain(f.ChainId())
			tokens := make([]token.Token, len(ts))
			for i, t := range ts {
				tokens[i], err = tl.Locate(t)
				if err != nil {
					return
				}
			}
			p = &clipperRfqV2Protocol{
				clipperRfqProtocol: &clipperRfqProtocol{
					tokens: tokens,
				},
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{poolInfo.Pool.Address}, p.processLog)
			p.EnsureBaseProtocol(f, poolInfo.Pool.Address)
			p.Flgs.Sendable = true
			p.Flgs.Recievable = true
			p.Flgs.RequireExactInput = true
			p.Abi = abis.Get(clipper.ClipperExchangeABI)
			p.LogSubscriberConfig.Transfers = tokens
			if config.Master() {
				go p.refreshOffchainState()
			}
			f.protocols.Store(poolInfo.Pool.Address.Hex(), p)
		}
	}
	return
}

func (f *ClipperRfqV2ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	ps := make([]protocol.Protocol, 0, 2)
	f.protocols.Range(func(_, value any) bool {
		p := value.(*clipperRfqV2Protocol)
		if p.Supports(from) && p.Supports(to) {
			ps = append(ps, p)
		}
		return true
	})
	return ps
}
