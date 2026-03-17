package mento

import (
	"fmt"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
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

type MentoV3ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	router        common.Address // TODO tune calling router gas
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewMentoV3ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, router common.Address) protocol.Factory {
	f := &MentoV3ProtocolFactory{
		router:        router,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(uniswap.MentoFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *MentoV3ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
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

func (f *MentoV3ProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("getPool", from.Address(), to.Address())}
}

func (f *MentoV3ProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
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

func (f *MentoV3ProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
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
		return e.Id == constants.ZeroAddressHex
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, false), nil
}

func (f *MentoV3ProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, persist bool) *mentoV3Protocol {
	p := &mentoV3Protocol{router: f.router, token0: token0, token1: token1}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(uniswap.MentoPoolABI)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(20 * time.Second)

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *MentoV3ProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *MentoV3ProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["FPMMDeployed"].ID {
		event := new(uniswap.MentoFactoryFPMMDeployed)
		if err := state.Unpack(event, "FPMMDeployed", f.Abi, log); err != nil {
			return nil, err
		}
		pair := fmt.Sprintf("%s%s%s", event.Token0, constants.PairSep, event.Token1)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.MustLocate(event.Token0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.MustLocate(event.Token1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.FpmmProxy, token0, token1, true)
			return p, nil
		})
	}
	return nil, nil
}
