package nadfun

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/nadfun"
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

type NadFunProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	router        common.Address
	lens          common.Address
	curve         common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, *nadFunProtocol]
}

func NewNadFunProtocolFactory(ctx protocol.Context, name name.ProtocolName, router, lens, curve common.Address) protocol.Factory {
	f := &NadFunProtocolFactory{
		router:        router,
		lens:          lens,
		curve:         curve,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{curve}, f.processLog)
	f.EnsureBaseFactory(ctx, curve, name)
	f.Abi = abis.Get(nadfun.NadFunCurveABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *NadFunProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (!from.Native() && !to.Native()) || from.Equals(to) {
		return nil
	}
	tokenAddress := to.Address()
	if to.Native() {
		tokenAddress = from.Address()
	}
	pair := tokenAddress.Hex()
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token", tokenAddress).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *NadFunProtocolFactory) getProtocol(pair string) (*nadFunProtocol, error) {
	tl := token.TokenLocatorOfChain(f.ChainId())
	token, _ := tl.Locate(common.HexToAddress(pair))
	if token == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddressHex
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}
	return f.createProtocol(common.HexToAddress(stored[0].Id), token, false), nil
}

func (f *NadFunProtocolFactory) createProtocol(address common.Address, token token.Token, persist bool) *nadFunProtocol {
	p := &nadFunProtocol{token: token}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.curve}, nil)
	p.EnsureBaseProtocol(f, token.Address())
	p.Flgs.Sendable = true
	p.Abi = abis.Get(nadfun.NadFunCurveABI)

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *NadFunProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["CurveSync"].ID:
		event := new(nadfun.NadFunCurveCurveSync)
		if err := state.Unpack(event, "CurveSync", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		p, err := f.protocols.Get(pair)
		if err != nil {
			return nil, nil
		}
		if s := p.StaleState(); s != nil {
			p.StatefulLogSubscriber.SetState(&nadFunState{
				IsLocked:           s.IsLocked,
				IsGraduated:        s.IsGraduated,
				RealNativeReserves: event.RealMonReserve,
				RealTokenReserves:  event.RealTokenReserve,
				VirtualNative:      event.VirtualMonReserve,
				VirtualToken:       event.VirtualTokenReserve,
				K:                  new(big.Int).Mul(event.VirtualMonReserve, event.VirtualTokenReserve),
				TargetToken:        s.TargetToken,
				ProtocolFee:        s.ProtocolFee,
			}, p.Factory().Context().LatestBlockNumber())
		}
		return nil, nil
	case f.Abi.Events["CurveGraduate"].ID:
		event := new(nadfun.NadFunCurveCurveGraduate)
		if err := state.Unpack(event, "CurveGraduate", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		p, err := f.protocols.Get(pair)
		if err != nil {
			return nil, nil
		}
		if s := p.StaleState(); s != nil {
			p.StatefulLogSubscriber.SetState(&nadFunState{
				IsLocked:           s.IsLocked,
				IsGraduated:        true,
				RealNativeReserves: s.RealNativeReserves,
				RealTokenReserves:  s.RealTokenReserves,
				VirtualNative:      s.VirtualNative,
				VirtualToken:       s.VirtualToken,
				K:                  s.K,
				TargetToken:        s.TargetToken,
				ProtocolFee:        s.ProtocolFee,
			}, p.Factory().Context().LatestBlockNumber())
		}
		return nil, nil
	case f.Abi.Events["CurveTokenLocked"].ID:
		event := new(nadfun.NadFunCurveCurveTokenLocked)
		if err := state.Unpack(event, "CurveTokenLocked", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		p, err := f.protocols.Get(pair)
		if err != nil {
			return nil, nil
		}
		if s := p.StaleState(); s != nil {
			p.StatefulLogSubscriber.SetState(&nadFunState{
				IsLocked:           true,
				IsGraduated:        s.IsGraduated,
				RealNativeReserves: s.RealNativeReserves,
				RealTokenReserves:  s.RealTokenReserves,
				VirtualNative:      s.VirtualNative,
				VirtualToken:       s.VirtualToken,
				K:                  s.K,
				TargetToken:        s.TargetToken,
				ProtocolFee:        s.ProtocolFee,
			}, p.Factory().Context().LatestBlockNumber())
		}
		return nil, nil
	case f.Abi.Events["CurveCreate"].ID:
		event := new(nadfun.NadFunCurveCurveCreate)
		if err := state.Unpack(event, "CurveCreate", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		go f.protocols.GetOrLoad(pair, func(_ string) (*nadFunProtocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token, err := tl.MustLocate(event.Token)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Token, token, true)
			return p, nil
		})
		return nil, nil
	default:
		return nil, nil
	}
}

func (f *NadFunProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if (!from.Native() && !to.Native()) || from.Equals(to) {
		return nil
	}
	tokenAddress := to.Address()
	if to.Native() {
		tokenAddress = from.Address()
	}
	pair := tokenAddress.Hex()
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.lens, abis.Get(nadfun.NadFunLensABI))
	return []*multicall.ContractCall{
		c.Call("isLocked", tokenAddress),
		c.Call("isGraduated", tokenAddress),
		c.Call("availableBuyTokens", tokenAddress),
	}
}

func (f *NadFunProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 3 && results[0] != nil {
		token := to
		if to.Native() {
			token = from
		}
		pair := token.Address().Hex()
		raws := results[2].([]any)
		isLocked := results[0].(bool)
		isGraduated := results[1].(bool)
		availableBuyToken := raws[0].(*big.Int)
		requiredMonAmount := raws[1].(*big.Int)

		if !isGraduated && !isLocked && (availableBuyToken.Sign() > 0 || requiredMonAmount.Sign() > 0) {
			defer f.nilsInStorage.Remove(pair)
			p, _ := f.protocols.GetOrLoad(pair, func(_ string) (*nadFunProtocol, error) {
				return f.createProtocol(token.Address(), token, true), nil
			})
			return []protocol.Protocol{p}
		} else {
			f.nils.Add(pair)
			return nil
		}
	}
	return nil
}

func (f *NadFunProtocolFactory) identifier(token token.Token) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token.Address().Bytes()).Hex()
}
