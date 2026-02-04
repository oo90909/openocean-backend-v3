package clober

import (
	"context"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/clober"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

var (
	v2ControllerAbi  = abis.Get(clober.CloberV2ControllerABI)
	v2BookViewerAbi  = abis.Get(clober.CloberV2BookViewerABI)
	v2BookManagerAbi = abis.Get(clober.CloberV2BookManagerABI)
)

type CloberV2ProtocolFactory struct {
	protocol.BaseFactory

	feePolicy   *FeePolicy
	bookManager common.Address
	bookViewer  common.Address
	client      *graphql.Client
	bookIds     set.Set[string]
	protocols   *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewCloberV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, address, bookManager, bookViewer common.Address, graphUrl string, usesQuote bool, rate int64) protocol.Factory {
	feePolicy, _ := NewFeePolicy(usesQuote, big.NewInt(rate))
	f := &CloberV2ProtocolFactory{
		feePolicy:   feePolicy,
		bookManager: bookManager,
		bookViewer:  bookViewer,
		client:      graphql.NewClient(graphUrl, nil),
		bookIds:     set.NewMapSet[string](),
		protocols:   cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureBaseFactory(ctx, address, name)

	return f
}

func (f *CloberV2ProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	go f.registerProtocols()
}

func (f *CloberV2ProtocolFactory) registerProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerProtocols()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	f.Logger.Info().Msg("register all protocols")
	protocols := make(map[string][]protocol.Protocol)
	for skip := 0; ; skip += 100 {
		q, err := f.query(skip)
		if err != nil {
			return err
		}
		f.addProtocols(q, protocols)
		if len(q.Books) < 100 {
			break
		}
		time.Sleep(500 * time.Millisecond) // reduce rate limit errors
	}
	for pair, ps := range protocols {
		f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
			if len(current) == 0 {
				current = make([]protocol.Protocol, 0, len(ps))
			}
			return append(current, ps...), nil
		})
	}
	return
}

func (f *CloberV2ProtocolFactory) addProtocols(q *query, protocols map[string][]protocol.Protocol) {
	for _, book := range q.Books {
		if !f.bookIds.Has(string(book.Id)) && len(book.Depths) > 0 {
			base := token.NewPartialToken(f.ChainId(), common.HexToAddress(string(book.Base.Id)), StrToUint8(string(book.Base.Decimals)))
			quote := token.NewPartialToken(f.ChainId(), common.HexToAddress(string(book.Quote.Id)), StrToUint8(string(book.Quote.Decimals)))

			p := f.createProtocol(toBig(string(book.Id)), toBig(string(book.UnitSize)), base, quote)
			pair := strings.Join([]string{base.Hex(), quote.Hex()}, constants.PairSep)
			ps, ok := protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0, 1)
			}
			protocols[pair] = append(ps, p)
			f.bookIds.Add(string(book.Id))
		}
	}
}

func (f *CloberV2ProtocolFactory) createProtocol(bookId *big.Int, unitSize *big.Int, base, quote token.Token) protocol.Protocol {
	p := &cloberV2Protocol{
		bookId:   bookId,
		unitSize: unitSize,
		base:     base,
		quote:    quote,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{common.HexToAddress(bookId.String())}, nil)
	p.EnsureBaseProtocolWithId(f, f.Address, cloberV2Id(f.ProtocolName(), bookId))
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(30 * time.Second)
	p.Abi = v2ControllerAbi
	p.Flgs.Sendable = false

	return p
}

func (f *CloberV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := cloberV2Token(from), cloberV2Token(to)
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if !f.protocols.Has(pair) {
		return nil
	}
	ps, _ := f.protocols.Get(pair)
	return ps
}

type query struct {
	Books []struct {
		Id       graphql.String
		UnitSize graphql.String
		Base     struct {
			Id       graphql.String
			Decimals graphql.String
		}
		Quote struct {
			Id       graphql.String
			Decimals graphql.String
		}
		Depths []struct {
			Tick       graphql.String
			UnitAmount graphql.String
		}
	} `graphql:"books(first: 100, skip: $skip)"`
}

func (f *CloberV2ProtocolFactory) query(skip int) (*query, error) {
	var q query
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := f.client.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip)})
	if err != nil {
		return nil, err
	}
	return &q, nil
}
