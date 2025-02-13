package traderjoe

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/traderjoe"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	v2FactoryAbi  = abis.Get(traderjoe.TraderJoeV2FactoryABI)
	v21FactoryAbi = abis.Get(traderjoe.TraderJoeV21FactoryABI)
	v2PairAbi     = abis.Get(traderjoe.TraderJoeV2PairABI)
	v21PairAbi    = abis.Get(traderjoe.TraderJoeV21PairABI)
)

var (
	DefaultBinSteps = []uint64{1, 2, 5, 10, 15, 20, 25, 50, 100}
)

type TraderJoeProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	binLens       common.Address
	binSteps      []uint64
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewTraderJoeV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, binLens common.Address, binSteps []uint64) protocol.Factory {
	f := &TraderJoeProtocolFactory{
		binLens:       binLens,
		binSteps:      binSteps,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = v2FactoryAbi
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func NewTraderJoeV21ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, binLens common.Address, binSteps []uint64) protocol.Factory {
	f := &TraderJoeProtocolFactory{
		binLens:       binLens,
		binSteps:      binSteps,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = v21FactoryAbi
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *TraderJoeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	ps := make([]protocol.Protocol, 0, len(f.binSteps))
	for _, binStep := range f.binSteps {
		pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, binStep)
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			ps = append(ps, p)
		} else if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0.Address()).
				Stringer("token1", token1.Address()).
				Uint64("binStep", binStep).
				Err(err).
				Msg("failed to get protocol")
		}
	}

	return ps
}

func (f *TraderJoeProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	binStep, _ := strconv.Atoi(parts[2])

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1, uint64(binStep)))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, uint64(binStep), false), nil
}

func (f *TraderJoeProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, binStep uint64, persist bool) *traderJoeProtocol {
	p := &traderJoeProtocol{
		token0:  token0,
		token1:  token1,
		binStep: binStep,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Recievable = true
	p.Flgs.Sendable = true
	if f.Abi == v2FactoryAbi {
		p.Abi = v2PairAbi
	} else {
		p.Abi = v21PairAbi
	}

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1, binStep)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *TraderJoeProtocolFactory) identifier(token0 token.Token, token1 token.Token, binStep uint64) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(new(big.Int).SetUint64(binStep), 32)).Hex()
	}
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(new(big.Int).SetUint64(binStep), 32)).Hex()
}

func (f *TraderJoeProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	calls := make([]*multicall.ContractCall, 0, len(f.binSteps))
	c := multicall.NewContract(f.Address, f.Abi)
	for _, binStep := range f.binSteps {
		pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, binStep)
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			calls = append(calls, c.Call("getLBPairInformation", token0.Address(), token1.Address(), new(big.Int).SetUint64(binStep)))
		}
	}
	return calls
}

func (f *TraderJoeProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == len(calls) {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}

		ps := make([]protocol.Protocol, 0, len(calls))
		for _, result := range results {
			if result == nil {
				continue
			}

			var p struct {
				BinStep           uint16
				LBPair            common.Address
				CreatedByOwner    bool
				IgnoredForRouting bool
			}
			abi.ConvertType(result, &p)

			pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, p.BinStep)
			if p.LBPair == constants.ZeroAddress {
				f.nils.Add(pair)
			} else {
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(p.LBPair, token0, token1, uint64(p.BinStep), true), nil
				})
				ps = append(ps, p)
			}
			f.nilsInStorage.Remove(pair)
		}
		return ps
	}
	return nil
}

func (f *TraderJoeProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["LBPairCreated"].ID {
		// v2 and v21 factories have the same signature of this event
		event := new(traderjoe.TraderJoeV21FactoryLBPairCreated)
		if err := state.Unpack(event, "LBPairCreated", f.Abi, log); err != nil {
			return nil, err
		}
		t0, t1 := event.TokenX, event.TokenY
		if t0.Cmp(t1) > 0 {
			t0, t1 = t1, t0
		}
		pair := fmt.Sprintf("%s%s%s", t0, constants.PairSep, t1)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.MustLocate(t0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.MustLocate(t1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.LBPair, token0, token1, event.BinStep.Uint64(), true)
			return p, nil
		})
	}

	return nil, nil
}
