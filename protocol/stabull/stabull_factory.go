package stabull

import (
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/stabull"
	"backend.v3/config"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type StabullProtocolFactory struct {
	protocol.BaseFactory

	initialized atomic.Bool

	assimilatorFactory common.Address
	quote              token.Token
	bases              []token.Token
	protocols          *cache.LoadableSimpleCache[common.Address, protocol.Protocol]
}

func NewStabullProtocolFactory(ctx protocol.Context, name name.ProtocolName, curveFactory, assimilatorFactory common.Address, quote token.Token, bases []token.Token) protocol.Factory {
	f := &StabullProtocolFactory{
		assimilatorFactory: assimilatorFactory,
		quote:              quote,
		bases:              bases,
		protocols:          cache.NewLoadableSimpleCache[common.Address, protocol.Protocol](nil),
	}
	f.EnsureBaseFactory(ctx, curveFactory, name)
	return f
}

func (f *StabullProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.initializeProtocols()
}

func (f *StabullProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) || !f.initialized.Load() || (!from.Equals(f.quote) && !to.Equals(f.quote)) {
		return nil
	}
	var baseAddress common.Address
	if from.Equals(f.quote) {
		baseAddress = to.Address()
	} else if to.Equals(f.quote) {
		baseAddress = from.Address()
	}
	p, err := f.protocols.Get(baseAddress)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("from", from.Address()).
				Stringer("to", to.Address()).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	if p == nil {
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *StabullProtocolFactory) initializeProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.initializeProtocols()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(5 * time.Hour)) // auto refresh after  hour
				f.initializeProtocols()
			}()
		}
	}()

	f.Logger.Info().Msg("initialize pools assimilators")
	m := multicall.MulticallOfChain(f.ChainId())
	curveFactory := multicall.NewContract(f.Address, abis.Get(stabull.StabullCurveFactoryABI))
	assimilatorFactory := multicall.NewContract(f.assimilatorFactory, abis.Get(stabull.StabullAssimilatorFactoryABI))
	var calls []*multicall.ContractCall
	tokens := append([]token.Token{f.quote}, f.bases...)
	for i, t := range tokens {
		calls = append(calls,
			assimilatorFactory.Call("getAssimilator", t.Address()),
		)
		if i > 0 {
			calls = append(calls,
				curveFactory.Call("getCurve", t.Address(), tokens[0].Address()),
			)
		}
	}
	calls = append(calls,
		curveFactory.Call("getGlobalFrozenState"),
	)
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	if raws[len(raws)-1].(bool) {
		f.Logger.Warn().Msg("global frozen state detected, stabull Finance")
		return
	}

	var quoteAssimilator common.Address
	for i := range tokens {
		var assimilator, pool common.Address
		if i > 0 {
			assimilator = raws[i*2-1].(common.Address)
			pool = raws[i*2].(common.Address)
			f.protocols.GetOrLoad(tokens[i].Address(), func(addr common.Address) (protocol.Protocol, error) {
				p := &stabullProtocol{
					base:         tokens[i],
					quote:        f.quote,
					assimilators: []common.Address{assimilator, quoteAssimilator},
				}
				p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{pool}, nil)
				p.EnsureBaseProtocol(f, pool)
				p.Abi = abis.Get(stabull.StabullCurveABI)
				p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(15 * time.Second)
				return p, nil
			})
		} else {
			quoteAssimilator = raws[i].(common.Address)
		}

	}
	f.initialized.Store(true)
	return
}
