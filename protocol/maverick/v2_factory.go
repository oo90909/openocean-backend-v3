package maverick

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strings"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/maverick"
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

type MaverickV2ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	lens      common.Address
	counts    sync.Map
	nils      set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewMaverickV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, lens common.Address) protocol.Factory {
	f := &MaverickV2ProtocolFactory{
		lens: lens,
		nils: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocols)
	f.Abi = abis.Get(maverick.MaverickV2FactoryABI)
	return f
}

func (f *MaverickV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	}
	if v, ok := f.counts.Load(pair); ok && v.(int) == 0 {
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

func (f *MaverickV2ProtocolFactory) getProtocols(pair string) ([]protocol.Protocol, error) {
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
		f.counts.LoadOrStore(pair, 0)
		return nil, cache.ErrCanNotLoadValue
	}

	ps := make([]protocol.Protocol, len(stored))
	for i, v := range stored {
		ps[i] = f.createProtocol(common.HexToAddress(v.Id), token0, token1)
	}
	return ps, nil
}

func (f *MaverickV2ProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *MaverickV2ProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token) protocol.Protocol {
	p := &maverickV2Protocol{tokenA: token0, tokenB: token1}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(maverick.MaverickV2PoolABI)
	p.Flgs.Sendable = true
	p.Flgs.SupportExactOutput = true
	return p
}

func (f *MaverickV2ProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	}
	v, ok := f.counts.Load(pair)
	mc := multicall.NewContract(f.Address, f.Abi)
	if !ok {
		// phase 1/2 - get the onchain pools count
		return []*multicall.ContractCall{mc.Call("poolByTokenCount", token0.Address(), token1.Address(), constants.ZeroAddress)}
	} else if count := v.(int); count == 0 {
		// phase 1/2 - get the onchain pools count
		return []*multicall.ContractCall{mc.Call("poolByTokenCount", token0.Address(), token1.Address(), constants.ZeroAddress)}
	} else if count > 0 {
		if f.protocols.Has(pair) {
			current, _ := f.protocols.Get(pair)
			if len(current) == count {
				f.counts.Store(pair, -1)
				return nil
			}
		}
		// phase 2/2 - get pools
		return []*multicall.ContractCall{mc.Call("lookup1", token0.Address(), token1.Address(), constants.BigZero, big.NewInt(int64(count)))}
	}
	return nil
}

func (f *MaverickV2ProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	call := calls[0]
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if call.Method().RawName == "poolByTokenCount" {
		if count, ok := results[0].(*big.Int); ok {
			if count.Cmp(constants.BigZero) == 0 {
				f.nils.Add(pair)
			} else {
				f.counts.Store(pair, int(count.Int64()))
			}
		}
	} else if call.Method().RawName == "lookup" {
		if pools, ok := results[0].([]common.Address); ok {
			ids := make([]string, 0, len(pools))
			ps, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					current = make([]protocol.Protocol, 0, len(pools))
				}
				for _, pool := range pools {
					if !goslices.ContainsFunc(current, func(p protocol.Protocol) bool { return p.Address() == pool }) {
						current = append(current, f.createProtocol(pool, token0, token1))
					}
					ids = append(ids, pool.Hex())
				}
				return current, nil
			})
			go func() {
				s := storage.ServiceStorageOfChain(f.ChainId())
				identifier := f.identifier(token0, token1)
				if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: ids}); err != nil {
					f.Logger.Error().Strs("addrs", ids).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
				}
			}()
			f.counts.Store(pair, -1)
			return ps
		}
	}
	return nil
}

func (f *MaverickV2ProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PoolCreated"].ID {
		event := new(maverick.MaverickV2FactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", f.Abi, log); err != nil {
			return nil, err
		}
		pair := fmt.Sprintf("%s%s%s", event.TokenA, constants.PairSep, event.TokenB)
		go func() {
			defer f.nils.Remove(pair)
			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.Locate(event.TokenA)
			if err != nil {
				return
			}
			token1, err := tl.Locate(event.TokenB)
			if err != nil {
				return
			}
			f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					current = make([]protocol.Protocol, 0, 1)
				}
				p := f.createProtocol(event.PoolAddress, token0, token1)
				current = append(current, p)

				ids := make([]string, 0, len(current))
				for _, p := range current {
					ids = append(ids, p.Id())
				}
				go func() {
					s := storage.ServiceStorageOfChain(f.ChainId())
					identifier := f.identifier(token0, token1)
					if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: ids}); err != nil {
						f.Logger.Error().Strs("addrs", ids).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
					}
				}()

				return current, nil
			})
		}()
	}

	return nil, nil
}
