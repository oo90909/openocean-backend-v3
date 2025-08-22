package dodo

import (
	"fmt"
	"slices"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/dodo"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	v2FactoryAbi       = abis.Get(dodo.DodoV2FactoryABI)
	v2PoolAbi          = abis.Get(dodo.DodoV2PoolABI)
	feeRateModelAbi, _ = abi.JSON(strings.NewReader(`[
        {
            "inputs": [
                {
                    "internalType": "address",
                    "name": "pool",
                    "type": "address"
                },
                {
                    "internalType": "address",
                    "name": "user",
                    "type": "address"
                }
            ],
            "name": "getFeeRate",
            "outputs": [
                {
                    "internalType": "uint256",
                    "name": "",
                    "type": "uint256"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        },
		{
			"inputs": [],
			"name": "maintainer",
			"outputs": [
				{
					"internalType": "address",
					"name": "",
					"type": "address"
				}
			],
			"stateMutability": "view",
			"type": "function"
		}
    ]`))
)

type DodoV2ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	excluded     set.Set[common.Address]
	feeRateModel common.Address
	nils         set.Set[string]
	protocols    *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewDodoV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, feeRateModel common.Address) *DodoV2ProtocolFactory {
	f := &DodoV2ProtocolFactory{
		excluded:     set.NewMapSet[common.Address](),
		feeRateModel: feeRateModel,
		nils:         set.NewSyncMapSet[string](),
		protocols:    cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = v2FactoryAbi
	f.Scale().OnNotification(f, func(value string) {
		parts := strings.Split(value, constants.PairSep)
		if len(parts) == 3 {
			go f.add(common.HexToAddress(parts[0]), common.HexToAddress(parts[1]), common.HexToAddress(parts[2]))
		}
	})
	return f
}

func (f *DodoV2ProtocolFactory) Exclude(pools ...common.Address) *DodoV2ProtocolFactory {
	for _, pool := range pools {
		f.excluded.Add(pool)
	}
	return f
}

func (f *DodoV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) || !f.protocols.Has(pair) {
		return nil
	}
	ps, err := f.protocols.Get(pair)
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
	return ps
}

func (f *DodoV2ProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) || f.protocols.Has(pair) {
		return nil
	}
	mc := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{mc.Call("getDODOPoolBidirection", from.Address(), to.Address())}
}

func (f *DodoV2ProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		raws := results[0].([]any)
		first := raws[0].([]common.Address)
		second := raws[1].([]common.Address)
		ps := make([]protocol.Protocol, 0, len(first)+len(second))
		for _, a := range first {
			if !f.excluded.Has(a) {
				ps = append(ps, f.create(a, from, to))
			}
		}
		for _, a := range second {
			if !f.excluded.Has(a) {
				ps = append(ps, f.create(a, to, from))
			}
		}

		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
		if len(ps) == 0 {
			f.nils.Add(pair)
		} else {
			ps, _ = f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					return ps, nil
				}
				ps = slices.DeleteFunc(ps, func(p protocol.Protocol) bool {
					return slices.ContainsFunc(current, func(e protocol.Protocol) bool { return e.Id() == p.Id() })
				})
				return append(current, ps...), nil
			})
		}
		return ps
	}
	return nil
}

func (f *DodoV2ProtocolFactory) create(address common.Address, base, quote token.Token) *dodoV2Protocol {
	p := &dodoV2Protocol{base: base, quote: quote}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.LogSubscriberConfig.Transfers = []token.Token{base, quote}
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Recievable = true
	p.Flgs.Sendable = true
	p.Abi = v2PoolAbi
	return p
}

func (f *DodoV2ProtocolFactory) add(address, baseToken, quoteToken common.Address) error {
	tl := token.TokenLocatorOfChain(f.ChainId())
	base, err := tl.Locate(baseToken)
	if err != nil {
		return err
	}
	quote, err := tl.Locate(quoteToken)
	if err != nil {
		return err
	}
	p := f.create(address, base, quote)
	token0, token1 := base, quote
	if quote.SortsBefore(base) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	_, err = f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
		if !slices.ContainsFunc(current, func(e protocol.Protocol) bool { return e.Id() == p.Id() }) {
			current = append(current, p)
			go f.Scale().Notify(f, fmt.Sprintf("%s%s%s%s%s", address, constants.PairSep, baseToken, constants.PairSep, quoteToken))
		}
		return current, nil
	})
	f.nils.Remove(pair)
	return err
}

func (f *DodoV2ProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["NewDVM"].ID:
		event := new(dodo.DodoV2FactoryNewDVM)
		if err := state.Unpack(event, "NewDVM", f.Abi, log); err != nil {
			return nil, err
		}
		go f.add(event.Dvm, event.BaseToken, event.QuoteToken)
	case f.Abi.Events["NewDSP"].ID:
		event := new(dodo.DodoV2FactoryNewDSP)
		if err := state.Unpack(event, "NewDSP", f.Abi, log); err != nil {
			return nil, err
		}
		go f.add(event.DSP, event.BaseToken, event.QuoteToken)
	case f.Abi.Events["NewDPP"].ID:
		event := new(dodo.DodoV2FactoryNewDPP)
		if err := state.Unpack(event, "NewDPP", f.Abi, log); err != nil {
			return nil, err
		}
		go f.add(event.Dpp, event.BaseToken, event.QuoteToken)
		// TODO Remove events may be unnecessary
	}
	return nil, nil
}
