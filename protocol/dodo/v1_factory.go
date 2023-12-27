package dodo

import (
	"fmt"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/dodo"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

var (
	v1PoolAbi = abis.Get(dodo.DodoV1PoolABI)
)

type DodoV1ProtocolFactory struct {
	protocol.BaseFactory

	protocols *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewDodoV1ProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address) *DodoV1ProtocolFactory {
	f := &DodoV1ProtocolFactory{protocols: cache.NewLoadableSimpleCache[string, protocol.Protocol](nil)} // using GetOrLoad or Reload, Get may panic
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *DodoV1ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.registerProtocols()
}

func (f *DodoV1ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if !f.protocols.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		// TODO logging error
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *DodoV1ProtocolFactory) Add(address common.Address, base, quote token.Token) *DodoV1ProtocolFactory {
	token0, token1 := base, quote
	if quote.SortsBefore(base) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	f.protocols.GetOrLoad(pair, func(s string) (protocol.Protocol, error) {
		return f.create(address, base, quote), nil
	})
	return f
}

func (f *DodoV1ProtocolFactory) create(address common.Address, base, quote token.Token) *dodoV1Protocol {
	p := &dodoV1Protocol{base: base, quote: quote}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.ProcessBlockLogsFunc = p.processBlockLogs
	p.LogSubscriberConfig.Transfers = []token.Token{base, quote}
	p.EnsureBaseProtocol(f, address)
	p.Abi = v1PoolAbi
	return p
}

func (f *DodoV1ProtocolFactory) registerProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			// TODO logging error
			go func() {
				time.Sleep(30 * time.Second) // TODO retry after 30 seconds
				f.registerProtocols()
			}()
		}
	}()

	c, err := dodo.NewDodoV1ZooCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	pools, err := c.GetDODOs(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	calls := make([]*multicall.ContractCall, 0, len(pools)*2)
	for _, pool := range pools {
		mc := multicall.NewContract(pool, v1PoolAbi)
		calls = append(calls, mc.Call("_BASE_TOKEN_"), mc.Call("_QUOTE_TOKEN_"))
	}
	tokens := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)

	tl := token.TokenLocatorOfChain(f.ChainId())
	for i, pool := range pools {
		first := tokens[i*2]
		second := tokens[i*2+1]
		if first == nil || second == nil {
			continue // TODO logging error
		}

		var base, quote token.Token
		base, err = tl.Locate(first.(common.Address))
		if err != nil {
			continue
		}
		quote, err = tl.Locate(second.(common.Address))
		if err != nil {
			continue
		}
		token0, token1 := base, quote
		if quote.SortsBefore(base) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
		f.protocols.GetOrLoad(pair, func(s string) (protocol.Protocol, error) {
			return f.create(pool, base, quote), nil
		})
	}
	return
}
