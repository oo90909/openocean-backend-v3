package kyber

import (
	"fmt"
	goslices "slices"
	"strings"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/kyber"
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

type KyberSwapProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	nils           set.Set[string]
	countInStorage sync.Map
	protocols      *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewKyberSwapProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address) protocol.Factory {
	f := &KyberSwapProtocolFactory{
		nils: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(kyber.KyberSwapFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache[string, []protocol.Protocol](f.getProtocol)
	return f
}

func (f *KyberSwapProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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
	return ps
}

func (f *KyberSwapProtocolFactory) getProtocol(pair string) ([]protocol.Protocol, error) {
	tokens := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(tokens[0]))
	token1, _ := tl.Locate(common.HexToAddress(tokens[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.ServiceStorageOfChain(f.ChainId())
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

func (f *KyberSwapProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *KyberSwapProtocolFactory) createProtocols(addresses []common.Address, token0 token.Token, token1 token.Token, persist bool) []protocol.Protocol {
	protocols := make([]protocol.Protocol, 0, len(addresses))
	ids := make([]string, 0, len(addresses))
	for _, address := range addresses {
		p := &kyberSwapProtocol{token0: token0, token1: token1}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
		p.EnsureBaseProtocol(f, address)
		p.Flgs.Sendable = true
		p.Flgs.Recievable = true
		p.Abi = abis.Get(kyber.KyberSwapPoolABI)
		protocols = append(protocols, p)
		ids = append(ids, address.Hex())
	}

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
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

func (f *KyberSwapProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PoolCreated"].ID {
		event := new(kyber.KyberSwapFactoryPoolCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}
		pair := fmt.Sprintf("%s%s%s", event.Token0, constants.PairSep, event.Token1)
		// TODO async or sync?
		go f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.Locate(event.Token0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.Locate(event.Token1)
			if err != nil {
				return nil, err
			}

			if current == nil {
				current = make([]protocol.Protocol, 0, 1)
			}
			ps := f.createProtocols([]common.Address{event.Pool}, token0, token1, true)
			return append(current, ps...), nil
		})
	}

	return s, nil
}

func (f *KyberSwapProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}

	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("getPools", from.Address(), to.Address())}
}

func (f *KyberSwapProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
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
			} else if value, ok := f.countInStorage.Load(pair); !ok || value.(int) == 0 {
				ps, _ := f.protocols.GetOrLoad(pair, func(_ string) ([]protocol.Protocol, error) {
					return f.createProtocols(addresses, token0, token1, true), nil
				})
				return ps
			} else if value.(int) < len(addresses) {
				ps, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
					missed := make([]common.Address, 0, len(addresses)-value.(int))
					for _, address := range addresses {
						if goslices.IndexFunc(current, func(p protocol.Protocol) bool { return p.Address() == address }) < 0 {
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
