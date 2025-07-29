package euler

import (
	"fmt"
	goslices "slices"
	"strings"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/euler"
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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type EulerSwapProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	periphery      common.Address
	nils           set.Set[string]
	countInStorage sync.Map
	protocols      *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewEulerSwapProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, periphery common.Address) protocol.Factory {
	f := &EulerSwapProtocolFactory{
		periphery: periphery,
		nils:      set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(euler.EulerSwapFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *EulerSwapProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	} else if count, ok := f.countInStorage.Load(pair); ok && count.(int) == 0 {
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
	filtered := make([]protocol.Protocol, 0)
	for _, p := range ps {
		if p.(*eulerSwapProtocol).initialized.Load() {
			filtered = append(filtered, p)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return filtered
}

func (f *EulerSwapProtocolFactory) getProtocol(pair string) ([]protocol.Protocol, error) {
	tokens := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(tokens[0]))
	token1, _ := tl.Locate(common.HexToAddress(tokens[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.countInStorage.Store(pair, 0)
		return nil, cache.ErrCanNotLoadValue
	}

	addresses := make([]common.Address, 0, len(stored))
	for _, s := range stored {
		address := common.HexToAddress(s.Id)
		if address != constants.ZeroAddress {
			addresses = append(addresses, address)
		}
	}
	f.countInStorage.Store(pair, len(addresses))
	return f.createProtocols(addresses, token0, token1, false), nil
}

func (f *EulerSwapProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
	}
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *EulerSwapProtocolFactory) createProtocols(addresses []common.Address, token0 token.Token, token1 token.Token, persist bool) []protocol.Protocol {
	protocols := make([]protocol.Protocol, 0, len(addresses))
	ids := make([]string, 0, len(addresses))
	for _, address := range addresses {
		p := &eulerSwapProtocol{token0: token0, token1: token1}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
		p.EnsureBaseProtocol(f, address)
		p.Flgs.Sendable = true
		p.Abi = abis.Get(euler.EulerSwapPoolABI)
		go p.initialize()
		protocols = append(protocols, p)
		ids = append(ids, address.Hex())
	}

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: ids}); err != nil {
				addrs := make([]fmt.Stringer, len(addresses))
				for i, addr := range addresses {
					addrs[i] = addr
				}
				f.Logger.Error().Stringers("addrs", addrs).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return protocols
}

func (f *EulerSwapProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["PoolDeployed"].ID:
		event := new(euler.EulerSwapFactoryPoolDeployed)
		if err := state.Unpack(event, "PoolDeployed", f.Abi, log); err != nil {
			return nil, err
		}
		go f.add(event.Asset0, event.Asset1, event.Pool)
	default:
		break
	}
	return nil, nil
}

func (f *EulerSwapProtocolFactory) add(t0, t1, pool common.Address) error {
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, err := tl.MustLocate(t0)
	if err != nil {
		return err
	}
	token1, err := tl.MustLocate(t1)
	if err != nil {
		return err
	}

	pair := fmt.Sprintf("%s%s%s", t0, constants.PairSep, t1)
	f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
		ps := f.createProtocols([]common.Address{pool}, token0, token1, true)
		if !goslices.ContainsFunc(current, func(e protocol.Protocol) bool { return e.Id() == ps[0].Id() }) {
			current = append(current, ps...)
			go f.Scale().Notify(f, fmt.Sprintf("%s%s%s", pair, constants.PairSep, pool))
		}
		return current, nil
	})
	f.nils.Remove(pair)
	return nil
}

func (f *EulerSwapProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	} else if _, ok := f.countInStorage.Load(pair); !ok {
		return nil
	}

	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("poolsByPair", token0.Address(), token1.Address())}
}

func (f *EulerSwapProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())

		addresses, ok := results[0].([]common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.countInStorage.Delete(pair)
			if len(addresses) == 0 {
				f.nils.Add(pair)
				return nil
			} else if value, ok := f.countInStorage.Load(pair); !ok || value.(int) < len(addresses) {
				ps, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
					missed := make([]common.Address, 0, len(addresses)-value.(int))
					for _, address := range addresses {
						if !goslices.ContainsFunc(current, func(p protocol.Protocol) bool { return p.Address() == address }) {
							missed = append(missed, address)
						}
					}
					return append(current, f.createProtocols(missed, token0, token1, true)...), nil
				})
				return ps
			}
		}
	}
	return nil
}
