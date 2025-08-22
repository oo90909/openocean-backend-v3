package dodo

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strings"
	"sync"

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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type AbracadabraMIMProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	feeRateModel common.Address
	counts       sync.Map
	nils         set.Set[string]
	protocols    *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewAbracadabraMIMProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, feeRateModel common.Address) *AbracadabraMIMProtocolFactory {
	f := &AbracadabraMIMProtocolFactory{
		feeRateModel: feeRateModel,
		nils:         set.NewSyncMapSet[string](),
		protocols:    cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(dodo.AbracadabraMIMSwapFactoryABI)
	f.Scale().OnNotification(f, func(value string) {
		parts := strings.Split(value, constants.PairSep)
		if len(parts) == 3 {
			go f.add(common.HexToAddress(parts[0]), common.HexToAddress(parts[1]), common.HexToAddress(parts[2]))
		}
	})
	return f
}

func (f *AbracadabraMIMProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) {
		return nil
	}
	if v, ok := f.counts.Load(pair); ok {
		if vs, ok := v.([2]int); ok && vs[0]+vs[1] == 0 {
			return nil
		}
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

func (f *AbracadabraMIMProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) {
		return nil
	}
	mc := multicall.NewContract(f.Address, f.Abi)

	v, ok := f.counts.Load(pair)
	if !ok {
		// phase 1/2 - get the onchain pools count
		return []*multicall.ContractCall{
			mc.Call("getPoolCount", token0.Address(), token1.Address()),
			mc.Call("getPoolCount", token1.Address(), token0.Address()),
		}
	} else if vs, ok := v.([2]int); ok && vs[0]+vs[1] == 0 {
		// phase 1/2 - get the onchain pools count
		return []*multicall.ContractCall{
			mc.Call("getPoolCount", token0.Address(), token1.Address()),
			mc.Call("getPoolCount", token1.Address(), token0.Address()),
		}
	} else if vs[0]+vs[1] > 0 {
		if f.protocols.Has(pair) {
			current, _ := f.protocols.Get(pair)
			if len(current) == vs[0]+vs[1] {
				f.counts.Store(pair, [2]int{-1, -1})
				return nil
			}
		}

		// phase 2/2 - get pools
		calls := []*multicall.ContractCall{}
		for i := 0; i < vs[0]; i++ {
			calls = append(calls, mc.Call("pools", token0.Address(), token1.Address(), big.NewInt(int64(i))))
		}
		for i := 0; i < vs[1]; i++ {
			calls = append(calls, mc.Call("pools", token1.Address(), token0.Address(), big.NewInt(int64(i))))
		}
		return calls
	}
	return nil
}

func (f *AbracadabraMIMProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	call := calls[0]
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)

	if call.Method().RawName == "getPoolCount" {
		if count0, ok := results[0].(*big.Int); ok {
			if count1, ok := results[1].(*big.Int); ok {
				if int(count0.Int64())+int(count1.Int64()) == 0 {
					f.nils.Add(pair)
				} else {
					f.counts.Store(pair, [2]int{int(count0.Int64()), int(count1.Int64())})
				}
			}
		}
	} else if call.Method().RawName == "pools" {
		v, ok := f.counts.Load(pair)
		if !ok {
			return nil
		} else if vs, ok := v.([2]int); ok && vs[0]+vs[1] == 0 {
			return nil
		} else {
			ids := make([]string, 0, len(results))
			ps, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					current = make([]protocol.Protocol, 0, len(results))
				}

				for i := 0; i < vs[0]+vs[1]; i++ {
					if pool, ok := results[i].(common.Address); ok {
						if !goslices.ContainsFunc(current, func(p protocol.Protocol) bool { return p.Address() == pool }) {
							if i < vs[0] {
								current = append(current, f.create(pool, token0, token1))
							} else {
								current = append(current, f.create(pool, token1, token0))
							}
						}
						ids = append(ids, pool.Hex())
					}
				}
				return current, nil
			})
			f.counts.Store(pair, [2]int{-1, -1})
			return ps
		}
	}
	return nil
}

func (f *AbracadabraMIMProtocolFactory) create(address common.Address, base, quote token.Token) *dodoV2Protocol {
	p := &dodoV2Protocol{base: base, quote: quote}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.LogSubscriberConfig.Transfers = []token.Token{base, quote}
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Recievable = true
	p.Flgs.Sendable = true
	p.Abi = abis.Get(dodo.AbracadabraMIMSwapPoolABI)
	return p
}

func (f *AbracadabraMIMProtocolFactory) add(address, baseToken, quoteToken common.Address) error {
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
		if !goslices.ContainsFunc(current, func(e protocol.Protocol) bool { return e.Id() == p.Id() }) {
			current = append(current, p)
			go f.Scale().Notify(f, fmt.Sprintf("%s%s%s%s%s", address, constants.PairSep, baseToken, constants.PairSep, quoteToken))
		}
		return current, nil
	})
	f.nils.Remove(pair)
	return err
}

func (f *AbracadabraMIMProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["LogPoolAdded"].ID:
		event := new(dodo.AbracadabraMIMSwapFactoryLogPoolAdded)
		if err := state.Unpack(event, "LogPoolAdded", f.Abi, log); err != nil {
			return nil, err
		}
		go f.add(event.Pool, event.BaseToken, event.QuoteToken)
		// TODO Remove events may be unnecessary
	}
	return nil, nil
}
