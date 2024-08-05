package bancor

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/bancor"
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
	stateAbi, _ = abi.JSON(strings.NewReader(`[
	{
		"inputs": [
			{
				"internalType": "address",
				"name": "",
				"type": "address"
			}
		],
		"name": "bancorV2ConverterBasic",
		"outputs": [
			{
				"internalType": "uint16",
				"name": "version",
				"type": "uint16"
			},
			{
				"internalType": "bool",
				"name": "enabled",
				"type": "bool"
			},
			{
				"internalType": "uint16",
				"name": "tokenCount",
				"type": "uint16"
			},
			{
				"internalType": "address",
				"name": "token0",
				"type": "address"
			},
			{
				"internalType": "address",
				"name": "token1",
				"type": "address"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},
	{
		"inputs": [
			{
				"internalType": "address",
				"name": "",
				"type": "address"
			}
		],
		"name": "sovrynConverterBasic",
		"outputs": [
			{
				"internalType": "uint16",
				"name": "version",
				"type": "uint16"
			},
			{
				"internalType": "bool",
				"name": "enabled",
				"type": "bool"
			},
			{
				"internalType": "uint16",
				"name": "tokenCount",
				"type": "uint16"
			},
			{
				"internalType": "address",
				"name": "token0",
				"type": "address"
			},
			{
				"internalType": "address",
				"name": "token1",
				"type": "address"
			},
			{
				"internalType": "uint16",
				"name": "converterType",
				"type": "uint16"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},
	{
		"inputs": [
			{
				"internalType": "address",
				"name": "",
				"type": "address"
			}
		],
		"name": "bancorV2ConverterFee",
		"outputs": [
			{
				"internalType": "uint32",
				"name": "",
				"type": "uint32"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},
	{
		"inputs": [
			{
				"internalType": "address",
				"name": "",
				"type": "address"
			},
			{
				"internalType": "address",
				"name": "",
				"type": "address"
			}
		],
		"name": "bancorV2ConverterConnector",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "balance",
				"type": "uint256"
			},
			{
				"internalType": "uint32",
				"name": "weight",
				"type": "uint32"
			},
			{
				"internalType": "bool",
				"name": "saleEnabled",
				"type": "bool"
			}
		],
		"stateMutability": "view",
		"type": "function"
	}
]`))
	networkAbi = abis.Get(bancor.BancorNetworkABI)
)

type bancorV2ProtocolBuilder func(f *BancorV2ProtocolFactory, anchor, converter common.Address, token0, token1 token.Token, version uint16) protocol.Protocol

type BancorV2ProtocolFactory struct {
	protocol.BaseFactory

	state     common.Address
	network   common.Address
	pivot     token.Token
	builder   bancorV2ProtocolBuilder
	backends  sync.Map
	delegates *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewBancorV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, registry, network, state common.Address, pivot token.Token) protocol.Factory {
	f := &BancorV2ProtocolFactory{
		state:   state,
		network: network,
		pivot:   pivot,
		builder: func(f *BancorV2ProtocolFactory, anchor, converter common.Address, token0, token1 token.Token, version uint16) protocol.Protocol {
			p := &bancorV2Protocol{
				token0:  token0,
				token1:  token1,
				version: version,
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{converter}, nil) // TODO current polling
			p.EnsureBaseProtocolWithId(f, converter, anchor.Hex())
			p.Flgs.Sendable = true
			p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
			return p
		},
	}
	f.delegates = cache.NewLoadableSimpleCache(f.getDelegate)
	f.EnsureBaseFactory(ctx, registry, name)

	return f
}

func NewSovrynProtocolFactory(ctx protocol.Context, name name.ProtocolName, registry, network, wrapper, state common.Address, pivot token.Token) protocol.Factory {
	f := &BancorV2ProtocolFactory{
		state:   state,
		network: network,
		pivot:   pivot,
		builder: func(f *BancorV2ProtocolFactory, anchor, converter common.Address, token0, token1 token.Token, version uint16) protocol.Protocol {
			ether := token.EtherOnChain(ctx.ChainId())
			if token0.Equals(ether.Wrapped()) {
				token0 = ether
			}
			if token1.Equals(ether.Wrapped()) {
				token1 = ether
			}
			p := &sovrynProtocol{
				network: wrapper,
				token0:  token0,
				token1:  token1,
				version: version,
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{converter}, nil) // TODO current polling
			p.EnsureBaseProtocolWithId(f, converter, anchor.Hex())
			p.Abi = abis.Get(bancor.SovrynConverterABI)
			p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
			return p
		},
	}
	f.delegates = cache.NewLoadableSimpleCache(f.getDelegate)
	f.EnsureBaseFactory(ctx, registry, name)

	return f
}

func (f *BancorV2ProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	go f.initialize()
}

func (f *BancorV2ProtocolFactory) initialize() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.initialize()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.initialize()
			}()
		}
	}()

	c, err := bancor.NewBancorConverterRegistryCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	anchors, err := c.GetAnchors(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	ctx, cancel = config.RpcContext()
	defer cancel()
	converters, err := c.GetConvertersByAnchors(&bind.CallOpts{Context: ctx}, anchors)
	if err != nil {
		return
	}

	state := multicall.NewContract(f.state, &stateAbi)
	calls := make([]*multicall.ContractCall, len(converters))
	for i, converter := range converters {
		if f.ProtocolName() == string(name.Sovryn) {
			calls[i] = state.Call("sovrynConverterBasic", converter)
		} else {
			calls[i] = state.Call("bancorV2ConverterBasic", converter)
		}
	}
	basics := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
	for i, basic := range basics {
		f.addBackend(anchors[i], converters[i], basic)
	}

	return
}

func (f *BancorV2ProtocolFactory) addBackend(anchor, converter common.Address, basic any) {
	pivot := f.pivot
	if pivot.Wrapped() != nil {
		// handle sovryn
		pivot = pivot.Wrapped()
	}

	tl := token.TokenLocatorOfChain(f.ChainId())
	raws := basic.([]any)
	token0, _ := tl.Locate(raws[3].(common.Address))
	token1, _ := tl.Locate(raws[4].(common.Address))
	if token0 == nil || token1 == nil || (!pivot.Equals(token0) && !pivot.Equals(token1)) {
		return
	}

	asset := token0.Address().Hex()
	if pivot.Equals(token0) {
		asset = token1.Address().Hex()
	}
	if _, ok := f.backends.Load(asset); !ok {
		if version := raws[0].(uint16); version > 0 && raws[1].(bool) && raws[2].(uint16) == 2 {
			p := f.builder(f, anchor, converter, token0, token1, version)
			if f.ProtocolName() == string(name.Sovryn) {
				p.(*sovrynProtocol).converterType = raws[5].(uint16)
			}
			f.backends.Store(asset, p)
		}
	}
}

func (f *BancorV2ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if f.pivot.Equals(from) || f.pivot.Equals(to) {
		asset := from.Address().Hex()
		if f.pivot.Equals(from) {
			asset = to.Address().Hex()
		}
		if p, ok := f.backends.Load(asset); ok {
			return []protocol.Protocol{p.(protocol.Protocol)}
		}
	} else {
		token0, token1 := from.Address().Hex(), to.Address().Hex()
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		_, has0 := f.backends.Load(token0)
		_, has1 := f.backends.Load(token1)
		if has0 && has1 {
			pair := fmt.Sprintf("%s%s%s", token0, constants.PairSep, token1)
			p, err := f.delegates.Get(pair)
			if err != nil {
				if err != cache.ErrCanNotLoadValue {
					f.Logger.Error().Str("token0", token0).Str("token1", token1).Err(err).Msg("failed to get protocol")
				}
				return nil
			}
			return []protocol.Protocol{p}
		}
	}
	return nil
}

func (f *BancorV2ProtocolFactory) getDelegate(pair string) (protocol.Protocol, error) {
	tokens := strings.Split(pair, constants.PairSep)
	p0, _ := f.backends.Load(tokens[0])
	p1, _ := f.backends.Load(tokens[1])

	p := &bancorV2DelegateProtocol{
		p0: p0.(protocol.Protocol),
		p1: p1.(protocol.Protocol),
	}
	p.EnsureBaseProtocolWithId(f, f.network, fmt.Sprintf("%s-%s-%s", f.ProtocolName(), p.p0.Id(), p.p1.Id()))
	p.Flgs.Sendable = true
	return p, nil
}
