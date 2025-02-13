package uniswap

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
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

var xFaiCoreAbi = abis.Get(uniswap.XFaiCoreABI)

type XFaiProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	base          token.Token
	core          common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewXFaiProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, core common.Address) protocol.Factory {
	f := &XFaiProtocolFactory{
		base:          token.EtherOnChain(ctx.ChainId()).Wrapped(), // fixed for now
		core:          core,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(uniswap.XFaiFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *XFaiProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) || (!from.Equals(f.base) && !to.Equals(f.base)) {
		return nil
	}
	quote := from.Address().Hex()
	if from.Equals(f.base) {
		quote = to.Address().Hex()
	}
	if f.nils.Has(quote) || f.nilsInStorage.Has(quote) {
		return nil
	}
	p, err := f.protocols.Get(quote)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Str("token", quote).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *XFaiProtocolFactory) getProtocol(quote string) (protocol.Protocol, error) {
	tl := token.TokenLocatorOfChain(f.ChainId())
	q, _ := tl.Locate(common.HexToAddress(quote))
	if q == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(q))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(quote)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), q, false), nil
}

func (f *XFaiProtocolFactory) identifier(quote token.Token) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), quote.Address().Bytes()).Hex()
	}
	return crypto.Keccak256Hash(quote.Address().Bytes()).Hex()
}

func (f *XFaiProtocolFactory) createProtocol(address common.Address, quote token.Token, persist bool) protocol.Protocol {
	p := &xFaiProtocol{
		base:  f.base,
		quote: quote,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	p.Abi = abis.Get(uniswap.XFaiPoolABI)

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(quote)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}
	return p
}

func (f *XFaiProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Equals(to) || (!from.Equals(f.base) && !to.Equals(f.base)) {
		return nil
	}
	quote := to.Address().Hex()
	if to.Equals(f.base) {
		quote = from.Address().Hex()
	}
	if f.protocols.Has(quote) || f.nils.Has(quote) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("getPool", common.HexToAddress(quote))}
}

func (f *XFaiProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		q := to
		if to.Equals(f.base) {
			q = from
		}
		quote := q.Address().Hex()
		address, ok := results[0].(common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.nilsInStorage.Remove(quote)
			if address == constants.ZeroAddress {
				f.nils.Add(quote)
				return nil
			} else {
				p, _ := f.protocols.GetOrLoad(quote, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(address, q, true), nil
				})
				return []protocol.Protocol{p}
			}
		}
	}
	return nil
}

func (f *XFaiProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PoolCreated"].ID {
		event := new(uniswap.XFaiFactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", f.Abi, log); err != nil {
			return nil, err
		}
		go f.protocols.GetOrLoad(event.Token.Hex(), func(quote string) (protocol.Protocol, error) {
			defer f.nils.Remove(quote)
			tl := token.TokenLocatorOfChain(f.ChainId())
			q, err := tl.MustLocate(event.Token)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Pool, q, true)
			return p, nil
		})
	}

	return nil, nil
}
