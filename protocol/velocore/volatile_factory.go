package velocore

import (
	"bytes"
	"fmt"
	"strings"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/velocore"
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

var facetAbi = abis.Get(velocore.VelocoreFacetABI)

type VelocoreVolatileFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	facet         common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	protocolsById sync.Map
}

func NewVelocoreVolatileFactory(ctx protocol.Context, name name.ProtocolName, factory, facet common.Address) protocol.Factory {
	f := &VelocoreVolatileFactory{
		facet:         facet,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.LogSubscriberConfig.Collaterals = []common.Address{facet}
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(velocore.ConstantProductFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.BeforeInvalidate = func() bool {
		f.protocolsById.Range(func(_, value any) bool {
			p := value.(*volatileProtocol)
			p.Invalidate()
			return true
		})
		return false
	}
	return f
}

func (f *VelocoreVolatileFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if from.Native() || to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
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

func (f *VelocoreVolatileFactory) getProtocol(pair string) (protocol.Protocol, error) {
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
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, false), nil
}

func (f *VelocoreVolatileFactory) identifier(token0 token.Token, token1 token.Token) string {
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes()}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *VelocoreVolatileFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, persist bool) protocol.Protocol {
	// if a, b := velocoreToken(token1), velocoreToken(token0); bytes.Compare(a[:], b[:]) < 0 {
	// 	token0, token1 = token1, token0
	// }
	p := &volatileProtocol{tokens: []token.Token{token0, token1}}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(velocore.ConstantProductPoolABI)
	// p.LogSubscriberConfig.Collaterals = []common.Address{f.facet}
	f.protocolsById.LoadOrStore(address, p)

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}
	return p
}

func (f *VelocoreVolatileFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if from.Native() || to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("pools", velocoreToken(from), velocoreToken(to))}
}

func (f *VelocoreVolatileFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if from.Native() || to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
		address, ok := results[0].(common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.nilsInStorage.Remove(pair)
			if address == constants.ZeroAddress {
				f.nils.Add(pair)
				return nil
			} else {
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(address, token0, token1, true), nil
				})
				return []protocol.Protocol{p}
			}
		}
	}
	return nil
}

func (f *VelocoreVolatileFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Address == f.facet {
		switch log.Topics[0] {
		case facetAbi.Events["Swap"].ID, facetAbi.Events["Gauge"].ID:
			if v, ok := f.protocolsById.Load(common.BytesToAddress(log.Topics[1][:])); ok {
				dispatchLog(v.(*volatileProtocol), log, header)
			}
		}
		return s, nil
	}

	if log.Topics[0] == f.Abi.Events["PoolCreated"].ID {
		event := new(velocore.ConstantProductFactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", f.Abi, log); err != nil {
			return nil, err
		}
		t0 := common.BytesToAddress(event.T1[12:])
		t1 := common.BytesToAddress(event.T2[12:])
		if t0 == constants.EthAddress || t1.Cmp(t0) < 0 {
			t0, t1 = t1, t0
		}
		pair := fmt.Sprintf("%s%s%s", t0, constants.PairSep, t1)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.Locate(t0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.Locate(t1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Pool, token0, token1, true)
			return p, nil
		})
	}

	return s, nil
}

func dispatchLog(p *volatileProtocol, log *types.Log, header *types.Header) {
	if err := p.Update([]*types.Log{log}, map[uint64]*types.Header{log.BlockNumber: header}); err != nil {
		p.Invalidate()
	}
}

func velocoreToken(t token.Token) [32]byte {
	var b [32]byte
	if t.Native() {
		copy(b[:12], bytes.Repeat([]byte{0xee}, 12))
	}
	copy(b[12:], t.Address().Bytes())
	return b
}
