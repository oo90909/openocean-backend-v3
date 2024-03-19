package dodo

import (
	"fmt"
	"strings"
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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	v1PoolAbi    = abis.Get(dodo.DodoV1PoolABI)
	oracleAbi, _ = abi.JSON(strings.NewReader(`[
        {
            "inputs": [],
            "name": "chainlink",
            "outputs": [
                {
                    "internalType": "address",
                    "name": "",
                    "type": "address"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        },
        {
            "inputs": [],
            "name": "aggregator",
            "outputs": [
                {
                    "internalType": "address",
                    "name": "",
                    "type": "address"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        },
        {
            "inputs": [],
            "name": "tokenPrice",
            "outputs": [
                {
                    "internalType": "uint256",
                    "name": "",
                    "type": "uint256"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        }
    ]`))
)

type DodoV1ProtocolFactory struct {
	protocol.BaseFactory

	protocols *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewDodoV1ProtocolFactory(ctx protocol.Context, name name.ProtocolName, zoo common.Address) *DodoV1ProtocolFactory {
	f := &DodoV1ProtocolFactory{protocols: cache.NewLoadableSimpleCache[string, protocol.Protocol](nil)} // using GetOrLoad or Reload, Get may panic
	f.EnsureBaseFactory(ctx, zoo, name)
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
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0.Address()).
				Stringer("token1", token1.Address()).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *DodoV1ProtocolFactory) Add(address common.Address, base, quote token.Token, oracle common.Address) *DodoV1ProtocolFactory {
	token0, token1 := base, quote
	if quote.SortsBefore(base) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	f.protocols.GetOrLoad(pair, func(s string) (protocol.Protocol, error) {
		return f.create(address, base, quote, oracle), nil
	})
	return f
}

func (f *DodoV1ProtocolFactory) create(address common.Address, base, quote token.Token, oracle common.Address) *dodoV1Protocol {
	p := &dodoV1Protocol{base: base, quote: quote, oracle: oracle}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.ProcessBlockLogsFunc = p.processBlockLogs
	p.LogSubscriberConfig.Transfers = []token.Token{base, quote}
	if p.oracle != constants.ZeroAddress && p.oracle != constants.DeadAddress {
		p.LogSubscriberConfig.Collaterals = []common.Address{p.oracle}
	} else if p.oracle == constants.DeadAddress {
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(5 * time.Minute)
	}
	p.EnsureBaseProtocol(f, address)
	p.Abi = v1PoolAbi
	return p
}

func (f *DodoV1ProtocolFactory) registerProtocols() (err error) {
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
	calls := make([]*multicall.ContractCall, 0, len(pools)*3)
	for _, pool := range pools {
		mc := multicall.NewContract(pool, v1PoolAbi)
		calls = append(calls, mc.Call("_BASE_TOKEN_"), mc.Call("_QUOTE_TOKEN_"), mc.Call("_ORACLE_"))
	}
	tokens := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)

	oracles := make([]common.Address, len(pools))
	for i := range pools {
		oracle := tokens[i*3+2]
		if oracle == nil {
			continue
		}
		oracles[i] = oracle.(common.Address)
	}
	oracles, err = f.realOracles(oracles)
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(f.ChainId())
	for i, pool := range pools {
		first := tokens[i*3]
		second := tokens[i*3+1]
		if first == nil || second == nil {
			continue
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
			return f.create(pool, base, quote, oracles[i]), nil
		})
	}
	return
}

func (f *DodoV1ProtocolFactory) realOracles(oracles []common.Address) ([]common.Address, error) {
	calls := make([]*multicall.ContractCall, len(oracles)*2)
	for i, o := range oracles {
		calls[i*2] = multicall.NewContract(o, &oracleAbi).Call("chainlink")    // chainlink oracles
		calls[i*2+1] = multicall.NewContract(o, &oracleAbi).Call("tokenPrice") // const oracle or offset oracles
	}

	m := multicall.MulticallOfChain(f.ChainId())
	ctx, cancel := config.RpcContext()
	defer cancel()
	results, err := m.TryAggregate(ctx, calls...)
	if err != nil {
		return nil, err
	}

	realOracles := make([]common.Address, len(oracles))
	calls = make([]*multicall.ContractCall, 0)
	for i := range oracles {
		if results[i*2].Success {
			realOracles[i] = results[i*2].ReturnData.([]any)[0].(common.Address)
			calls = append(calls, multicall.NewContract(realOracles[i], &oracleAbi).Call("aggregator")) // get the underlying oracle aggregator
		} else if results[i*2+1].Success {
			realOracles[i] = constants.ZeroAddress
		} else {
			realOracles[i] = constants.DeadAddress
		}
	}

	ctx, cancel = config.RpcContext()
	defer cancel()
	_, aggregators, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return nil, err
	}
	idx := 0
	for i, c := range realOracles {
		if c != constants.ZeroAddress && c != constants.DeadAddress {
			realOracles[i] = aggregators[idx].(common.Address)
			idx++
		}
	}
	return realOracles, nil
}
