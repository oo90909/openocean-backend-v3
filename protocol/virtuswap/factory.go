package virtuswap

import (
	"fmt"

	"backend.v3/abis"
	"backend.v3/abis/generated/virtuswap"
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

type VirtuSwapProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	router    common.Address // TODO tune calling router gas
	nils      set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewVirtuSwapProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, router common.Address) protocol.Factory {
	f := &VirtuSwapProtocolFactory{
		router:    router,
		nils:      set.NewSyncMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil),
	}

	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(virtuswap.VirtuSwapFactoryABI)
	return f
}

func (f *VirtuSwapProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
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

func (f *VirtuSwapProtocolFactory) GetProtocolCalls(from, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) || f.protocols.Has(pair) {
		return nil
	}
	mc := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{mc.Call("pairs", from.Address(), to.Address())}
}

func (f *VirtuSwapProtocolFactory) AfterCalled(from, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		poolId := results[0].(common.Address)
		if poolId == constants.ZeroAddress {
			return nil
		}

		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		p := f.create(poolId, token0, token1)
		ps := []protocol.Protocol{p}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
		ps, _ = f.protocols.GetOrLoad(pair, func(_ string) ([]protocol.Protocol, error) {
			return ps, nil
		})
		return ps
	}
	return nil
}

func (f *VirtuSwapProtocolFactory) create(poolId common.Address, token0, token1 token.Token) *virtuSwapProtocol {
	p := &virtuSwapProtocol{Token0: token0, Token1: token1, poolId: poolId}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{poolId}, p.processLog)
	p.EnsureBaseProtocol(f, poolId)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(virtuswap.VirtuSwapPairABI)
	return p
}

func (f *VirtuSwapProtocolFactory) add(poolId, baseToken, quoteToken common.Address) error {
	tl := token.TokenLocatorOfChain(f.ChainId())
	base, err := tl.Locate(baseToken)
	if err != nil {
		return err
	}
	quote, err := tl.Locate(quoteToken)
	if err != nil {
		return err
	}
	p := f.create(poolId, base, quote)
	token0, token1 := base, quote
	if quote.SortsBefore(base) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	_, err = f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
		if len(current) == 0 {
			current = make([]protocol.Protocol, 0, 1)
		}
		return append(current, p), nil
	})
	return err
}

func (f *VirtuSwapProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["PairCreated"].ID:
		event := new(virtuswap.VirtuSwapFactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}
		return s, f.add(event.PoolAddress, event.Token0, event.Token1)
	default:
		return s, nil
	}
}
